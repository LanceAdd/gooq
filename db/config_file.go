package db

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/gogf/gf/v2/container/gmap"
	"github.com/gogf/gf/v2/container/gtype"
	"github.com/gogf/gf/v2/container/gvar"
	"github.com/gogf/gf/v2/errors/gcode"
	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/os/gcfg"
	"github.com/gogf/gf/v2/os/glog"
	"github.com/gogf/gf/v2/util/gconv"
)

const runtimeConfigFileName = "gooq"

var (
	configLoaded       = gtype.NewBool(false)
	loggerSQLFormat    = gtype.NewString(string(SQLFormatArgs))
	groupLoggerConfigs = gmap.NewKVMap[string, map[string]any](true)
)

// fileConfig 是配置文件里 gooq 节点的形状。
// gcfg 先用 gjson 把 yaml、toml、json 等解析成同一棵树，Scan 再填进这个结构体。
type fileConfig struct {
	Logger       loggerConfig    `json:"logger"`
	DefaultGroup string          `json:"defaultGroup"`
	Database     []databaseGroup `json:"database"`
}

// loggerConfig 解析 sqlFormat。其余 logger 字段原样交给 glog.SetConfigWithMap。
type loggerConfig struct {
	SQLFormat string `json:"sqlFormat"`
}

// databaseGroup 是一个配置组。Name 是 Instance 使用的组名。
type databaseGroup struct {
	Name      string           `json:"name"`
	Endpoints []endpointConfig `json:"endpoints"`
}

// endpointConfig 是一个连接节点。字段名与配置文件一致，并兼容 GoFrame 的连接池字段名。
type endpointConfig struct {
	Link             string        `json:"link"`
	Role             string        `json:"role"`
	Weight           int           `json:"weight"`
	Debug            bool          `json:"debug"`
	DryRun           bool          `json:"dryRun"`
	Charset          string        `json:"charset"`
	Timezone         string        `json:"timezone"`
	MaxOpen          int           `json:"maxOpen"`
	MaxIdle          int           `json:"maxIdle"`
	MaxLifetime      time.Duration `json:"maxLifetime"`
	MaxIdleTime      time.Duration `json:"maxIdleTime"`
	MaxOpenConnCount int           `json:"maxOpenConnCount"`
	MaxIdleConnCount int           `json:"maxIdleConnCount"`
	MaxConnLifeTime  time.Duration `json:"maxConnLifeTime"`
	MaxIdleConnTime  time.Duration `json:"maxIdleConnTime"`
}

func (e endpointConfig) toConfig() Config {
	cfg := Config{
		Link:            e.Link,
		Role:            Role(strings.ToLower(e.Role)),
		Weight:          e.Weight,
		Debug:           e.Debug,
		DryRun:          e.DryRun,
		Charset:         e.Charset,
		Timezone:        e.Timezone,
		MaxOpenConns:    e.MaxOpen,
		MaxIdleConns:    e.MaxIdle,
		ConnMaxLifetime: e.MaxLifetime,
		MaxIdleTime:     e.MaxIdleTime,
	}
	if cfg.MaxOpenConns == 0 {
		cfg.MaxOpenConns = e.MaxOpenConnCount
	}
	if cfg.MaxIdleConns == 0 {
		cfg.MaxIdleConns = e.MaxIdleConnCount
	}
	if cfg.ConnMaxLifetime == 0 {
		cfg.ConnMaxLifetime = e.MaxConnLifeTime
	}
	if cfg.MaxIdleTime == 0 {
		cfg.MaxIdleTime = e.MaxIdleConnTime
	}
	return cfg
}

// LoadConfig 通过 gcfg 读取 gooq.database、gooq.defaultGroup 和 gooq.logger。
// database 是配置组列表。每组有 name 和 endpoints。name 是 Instance 使用的组名。
// 只有一组且没写 name 时记成 default。多于一组时每组都要写 name。
// defaultGroup 选择不写组名时使用的组，必须是本次文件里的组名；不写时改回 default。
// 这次加载会盖过更早的 SetDefaultGroup。
// 不传配置时只读取名为 gooq 的配置文件，不读取应用的 config 文件。
// 已经注册的组保持不变，只补写 logger。
// gooq.logger 配置本次从文件载入的每一组的 SQL 日志器和 debug SQL 展示方式。
// 节点上的 debug 会在该组打开后打开 SQL 日志。
func LoadConfig(ctx context.Context, source ...*gcfg.Config) error {
	if ctx == nil {
		ctx = context.Background()
	}
	config := runtimeConfig()
	if len(source) > 0 && source[0] != nil {
		config = source[0]
	}
	if config == nil {
		return fmt.Errorf("gooq: configuration is unavailable")
	}
	value, err := config.Get(ctx, "gooq")
	if err != nil {
		return err
	}
	if value == nil || value.IsEmpty() {
		return nil
	}
	if err = rejectMapDatabase(value); err != nil {
		return err
	}
	var file fileConfig
	if err = value.Scan(&file); err != nil {
		return err
	}
	for i := range file.Database {
		file.Database[i].Name = strings.TrimSpace(file.Database[i].Name)
	}
	if err = normalizeDatabaseGroups(file.Database); err != nil {
		return err
	}
	seen := make(map[string]bool, len(file.Database))
	groupNodes := make([][]Config, len(file.Database))
	for gi, group := range file.Database {
		if seen[group.Name] {
			return fmt.Errorf("gooq: database group %q is duplicated", group.Name)
		}
		seen[group.Name] = true
		if len(group.Endpoints) == 0 {
			return fmt.Errorf("gooq: database group %q has no endpoints", group.Name)
		}
		nodes := make([]Config, len(group.Endpoints))
		for i, endpoint := range group.Endpoints {
			nodes[i] = endpoint.toConfig()
			if err = validateConfig(nodes[i]); err != nil {
				return fmt.Errorf("gooq: database group %q endpoint %d: %w", group.Name, i, err)
			}
		}
		groupNodes[gi] = nodes
	}
	chosen := strings.TrimSpace(file.DefaultGroup)
	if chosen != "" && !seen[chosen] {
		return fmt.Errorf("gooq: default group %q is not configured", chosen)
	}
	loggerCfg := loggerMap(value)
	loggerPresent := loggerCfg != nil
	if loggerPresent {
		format, formatErr := parseSQLFormat(file.Logger.SQLFormat)
		if formatErr != nil {
			return formatErr
		}
		loggerSQLFormat.Set(string(format))
		removeLoggerSQLFormat(loggerCfg)
	}
	if len(loggerCfg) > 0 {
		if err = glog.New().SetConfigWithMap(loggerCfg); err != nil {
			return err
		}
	}
	for gi, group := range file.Database {
		if groupConfigs.Contains(group.Name) {
			if !loggerPresent {
				continue
			}
			groupMu.Lock()
			if len(loggerCfg) > 0 {
				groupLoggerConfigs.Set(group.Name, loggerCfg)
			}
			database := groupInstances.Get(group.Name)
			groupMu.Unlock()
			if database == nil {
				continue
			}
			if len(loggerCfg) > 0 {
				if err = applyGroupLogger(database); err != nil {
					return err
				}
			}
			database.SetSQLFormat(SQLFormat(loggerSQLFormat.Val()))
			continue
		}
		if err = SetConfig(group.Name, groupNodes[gi]...); err != nil {
			return err
		}
		if len(loggerCfg) > 0 {
			groupLoggerConfigs.Set(group.Name, loggerCfg)
		}
	}
	if chosen == "" {
		chosen = DefaultGroupName
	}
	SetDefaultGroup(chosen)
	return nil
}

func normalizeDatabaseGroups(groups []databaseGroup) error {
	if len(groups) > 1 {
		for _, group := range groups {
			if group.Name == "" {
				return fmt.Errorf("gooq: database group name is required when more than one group is configured")
			}
		}
		return nil
	}
	if len(groups) == 1 && groups[0].Name == "" {
		groups[0].Name = DefaultGroupName
	}
	return nil
}

func rejectMapDatabase(value *gvar.Var) error {
	raw, ok := value.Map()["database"]
	if !ok {
		for key, item := range value.Map() {
			if strings.EqualFold(key, "database") {
				raw = item
				break
			}
		}
	}
	switch raw.(type) {
	case map[string]any, map[string]string, map[any]any:
		return fmt.Errorf("gooq: gooq.database must be a list of groups with name and endpoints")
	default:
		return nil
	}
}

func clearGroupLogger(group string) {
	groupLoggerConfigs.Remove(group)
}

func applyGroupLogger(database *DB) error {
	logger := database.Logger()
	if database == nil || logger == nil {
		return nil
	}
	cfg := groupLoggerConfigs.Get(database.group)
	if len(cfg) == 0 {
		return nil
	}
	return logger.SetConfigWithMap(cfg)
}

func loggerMap(value *gvar.Var) map[string]any {
	raw, ok := value.Map()["logger"]
	if !ok {
		for key, item := range value.Map() {
			if strings.EqualFold(key, "logger") {
				raw = item
				ok = true
				break
			}
		}
	}
	if !ok || raw == nil {
		return nil
	}
	return gconv.Map(raw)
}

func parseSQLFormat(value string) (SQLFormat, error) {
	switch format := SQLFormat(strings.ToLower(strings.TrimSpace(value))); format {
	case "", SQLFormatArgs:
		return SQLFormatArgs, nil
	case SQLFormatInline:
		return SQLFormatInline, nil
	default:
		return "", fmt.Errorf("gooq: logger.sqlFormat %q is not args or inline", value)
	}
}

// removeLoggerSQLFormat 防止 sqlFormat 进入 glog 配置。
func removeLoggerSQLFormat(cfg map[string]any) {
	for key := range cfg {
		if strings.EqualFold(key, "sqlFormat") {
			delete(cfg, key)
		}
	}
}

// runtimeConfig 是运行时配置。文件名固定为 gooq，由 gcfg 按扩展名搜索。
func runtimeConfig() *gcfg.Config {
	return gcfg.Instance(runtimeConfigFileName)
}

func loadConfigOnce(ctx context.Context) error {
	if configLoaded.Val() {
		return nil
	}
	if ctx == nil {
		ctx = context.Background()
	}
	config := runtimeConfig()
	if config != nil && config.Available(ctx) {
		if err := LoadConfig(ctx, config); err != nil && gerror.Code(err) != gcode.CodeNotFound {
			return err
		}
	}
	configLoaded.Set(true)
	return nil
}
