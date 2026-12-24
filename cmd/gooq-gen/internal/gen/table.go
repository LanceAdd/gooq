// 本文件实现 gooq 类型化表对象的生成：连库取表结构 → 模板渲染 → 写盘。
package gen

import (
	"context"
	"embed"
	"fmt"
	"path/filepath"
	"slices"
	"strings"

	"github.com/gogf/gf/v2/os/gfile"

	"github.com/lanceadd/gooq"
	"github.com/lanceadd/gooq/cmd/gooq-gen/internal/mlog"
	"github.com/lanceadd/gooq/db"
	"github.com/lanceadd/gooq/dialect/pgsql"
)

//go:embed template/*
var gooqTemplateFS embed.FS

func generateTable(ctx context.Context, database *db.DB, specs []tableSpec, dirPathTable string, tenant TenantConfig) {
	tenantCfg, err := tenantSettingsFrom(tenant)
	if err != nil {
		mlog.Fatalf("%+v", err)
	}
	for _, spec := range specs {
		generateTableSingle(ctx, database, spec, dirPathTable, tenantCfg)
	}
	generateShardingRegister(specs, dirPathTable)
}

func generateTableSingle(ctx context.Context, database *db.DB, spec tableSpec, dirPathTable string, tenantCfg tenantSettings) {
	columns, err := database.TableFields(ctx, spec.Physical)
	if err != nil {
		mlog.Fatalf(`fetching tables fields failed for table "%s": %+v`, spec.Physical, err)
	}
	fileName := formatFileName(spec.Logical, "")
	tableContent, metaContent, shardingContent, err := generateTableContents(ctx, database, spec, dirPathTable, columns, tenantCfg)
	if err != nil {
		mlog.Fatalf(`generating gooq table content failed for table "%s": %+v`, spec.Logical, err)
	}
	writeGenerated(gfile.Join(dirPathTable, fileName+".table"+generatedFileSuffix), tableContent)
	writeGenerated(gfile.Join(dirPathTable, fileName+".meta"+generatedFileSuffix), metaContent)
	shardingPath := gfile.Join(dirPathTable, fileName+".sharding"+generatedFileSuffix)
	if spec.Sharding {
		writeGenerated(shardingPath, shardingContent)
	} else if gfile.Exists(shardingPath) {
		_ = gfile.Remove(shardingPath)
	}
}

func generateShardingRegister(specs []tableSpec, dirPathTable string) {
	path := gfile.Join(dirPathTable, "gooq_sharding"+generatedFileSuffix)
	var tables []ShardingTable
	for _, spec := range specs {
		if spec.Sharding {
			tables = append(tables, ShardingTable{
				Logical: spec.Logical,
				GoName:  formatFieldName(spec.Logical, FieldNameCaseCamel),
			})
		}
	}
	if len(tables) == 0 {
		if gfile.Exists(path) {
			_ = gfile.Remove(path)
		}
		return
	}
	slices.SortFunc(tables, func(a, b ShardingTable) int {
		return strings.Compare(a.GoName, b.GoName)
	})
	gooqRef, gooqImport := gooqPackageRef(filepath.Base(dirPathTable))
	content, err := renderTemplate(tplFileRegister, ShardingRegisterData{
		Package:    filepath.Base(dirPathTable),
		GooqRef:    gooqRef,
		GooqImport: gooqImport,
		Tables:     tables,
	})
	if err != nil {
		mlog.Fatalf("generating sharding register failed: %+v", err)
	}
	writeGenerated(path, content)
}

// gooqPackageRef 返回引用 gooq 包所需的前缀与 import path；输出包本身是 gooq 时都为空。
func gooqPackageRef(packageName string) (ref, importPath string) {
	if packageName == "gooq" {
		return "", ""
	}
	return "gooq.", gooqImportPath
}

func generateTableContents(
	ctx context.Context, database *db.DB, spec tableSpec, dirPathTable string, columns []db.Column, tenantCfg tenantSettings,
) (string, string, string, error) {
	data, err := newTableData(ctx, database, spec, dirPathTable, columns, tenantCfg)
	if err != nil {
		return "", "", "", err
	}
	tableContent, err := renderTemplate(tplFileTable, data)
	if err != nil {
		return "", "", "", err
	}
	metaContent, err := renderTemplate(tplFileMeta, data)
	if err != nil {
		return "", "", "", err
	}
	var shardingContent string
	if spec.Sharding {
		shardingContent, err = renderTemplate(tplFileSharding, data)
		if err != nil {
			return "", "", "", err
		}
	}
	return tableContent, metaContent, shardingContent, nil
}

func newTableData(
	ctx context.Context, database *db.DB, spec tableSpec, dirPathTable string, columns []db.Column, tenantCfg tenantSettings,
) (TableData, error) {
	gooqRef, gooqImport := gooqPackageRef(filepath.Base(dirPathTable))
	tenantCol, err := tenantColumn(spec.Logical, columns, tenantCfg)
	if err != nil {
		return TableData{}, err
	}
	var (
		fields     = make([]TableField, 0, len(columns))
		imports    []string
		usedNames  = map[string]string{}
		hasStdTime bool
		hasUUID    bool
	)
	for _, field := range columns {
		goName, nameErr := goFieldName(field.Name, tableConflicts(spec.Sharding), usedNames)
		if nameErr != nil {
			return TableData{}, nameErr
		}
		fields = append(fields, TableField{
			Column:        field.Name,
			GoName:        goName,
			GoType:        tableFieldTypes(field, &hasStdTime, &hasUUID),
			LocalType:     localTypeRef(gooqRef, field.LocalType),
			Primary:       field.Primary,
			AutoIncrement: field.AutoIncrement,
			Unique:        field.Unique,
			SoftDelete:    isSoftDeleteColumn(field.Name),
			Tenant:        tenantCol != nil && tenantCol.Name == field.Name,
		})
	}
	if hasStdTime {
		imports = append(imports, "time")
	}
	if hasUUID {
		imports = append(imports, "github.com/google/uuid")
	}
	return TableData{
		Package:    filepath.Base(dirPathTable),
		GooqRef:    gooqRef,
		GooqImport: gooqImport,
		Imports:    imports,
		TableName:  spec.Logical,
		GoName:     formatFieldName(spec.Logical, FieldNameCaseCamel),
		Schema:     currentSchema(ctx, database),
		Sharding:   spec.Sharding,
		Shards:     spec.Shards,
		Fields:     fields,
	}, nil
}

func tableFieldTypes(field db.Column, hasStdTime, hasUUID *bool) string {
	goType := string(field.LocalType)
	switch field.LocalType {
	case gooq.LocalTypeDate, gooq.LocalTypeTime, gooq.LocalTypeDatetime:
		goType = "time.Time"
		*hasStdTime = true
	case gooq.LocalTypeInt64Bytes:
		goType = "int64"
	case gooq.LocalTypeUint64Bytes:
		goType = "uint64"
	case gooq.LocalTypeJson, gooq.LocalTypeJsonb, gooq.LocalTypeDecimal:
		goType = "string"
	case gooq.LocalTypeUUID:
		goType = "uuid.UUID"
		*hasUUID = true
	case gooq.LocalTypeUUIDSlice:
		*hasUUID = true
	}
	return goType
}

var localTypeConstantNames = map[gooq.LocalType]string{
	gooq.LocalTypeUndefined:    "LocalTypeUndefined",
	gooq.LocalTypeString:       "LocalTypeString",
	gooq.LocalTypeTime:         "LocalTypeTime",
	gooq.LocalTypeDate:         "LocalTypeDate",
	gooq.LocalTypeDatetime:     "LocalTypeDatetime",
	gooq.LocalTypeInt:          "LocalTypeInt",
	gooq.LocalTypeUint:         "LocalTypeUint",
	gooq.LocalTypeInt32:        "LocalTypeInt32",
	gooq.LocalTypeUint32:       "LocalTypeUint32",
	gooq.LocalTypeInt64:        "LocalTypeInt64",
	gooq.LocalTypeUint64:       "LocalTypeUint64",
	gooq.LocalTypeBigInt:       "LocalTypeBigInt",
	gooq.LocalTypeIntSlice:     "LocalTypeIntSlice",
	gooq.LocalTypeUintSlice:    "LocalTypeUintSlice",
	gooq.LocalTypeInt32Slice:   "LocalTypeInt32Slice",
	gooq.LocalTypeUint32Slice:  "LocalTypeUint32Slice",
	gooq.LocalTypeInt64Slice:   "LocalTypeInt64Slice",
	gooq.LocalTypeUint64Slice:  "LocalTypeUint64Slice",
	gooq.LocalTypeStringSlice:  "LocalTypeStringSlice",
	gooq.LocalTypeInt64Bytes:   "LocalTypeInt64Bytes",
	gooq.LocalTypeUint64Bytes:  "LocalTypeUint64Bytes",
	gooq.LocalTypeFloat32:      "LocalTypeFloat32",
	gooq.LocalTypeFloat64:      "LocalTypeFloat64",
	gooq.LocalTypeDecimal:      "LocalTypeDecimal",
	gooq.LocalTypeFloat32Slice: "LocalTypeFloat32Slice",
	gooq.LocalTypeFloat64Slice: "LocalTypeFloat64Slice",
	gooq.LocalTypeBytes:        "LocalTypeBytes",
	gooq.LocalTypeBytesSlice:   "LocalTypeBytesSlice",
	gooq.LocalTypeBool:         "LocalTypeBool",
	gooq.LocalTypeBoolSlice:    "LocalTypeBoolSlice",
	gooq.LocalTypeJson:         "LocalTypeJson",
	gooq.LocalTypeJsonb:        "LocalTypeJsonb",
	gooq.LocalTypeUUID:         "LocalTypeUUID",
	gooq.LocalTypeUUIDSlice:    "LocalTypeUUIDSlice",
}

func localTypeRef(gooqRef string, localType gooq.LocalType) string {
	if name, ok := localTypeConstantNames[localType]; ok {
		return gooqRef + name
	}
	return fmt.Sprintf("%sLocalType(%q)", gooqRef, string(localType))
}

// currentSchema 返回带 schema 渲染用的默认 schema（仅 PG）。
func currentSchema(ctx context.Context, database *db.DB) string {
	if database.Dialect().Name() != pgsql.Dialect {
		return ""
	}
	value, err := database.GetValue(ctx, "SELECT current_schema()")
	if err != nil || value == nil {
		return ""
	}
	return strings.TrimSpace(fmt.Sprint(value))
}
