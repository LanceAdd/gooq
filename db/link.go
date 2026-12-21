package db

import (
	"fmt"
	"net"
	"regexp"
	"strings"
)

// linkPattern 匹配 type:user:pass@protocol(host:port)/name?extra。
var linkPattern = regexp.MustCompile(`^(\w+):(.*?):(.*?)@(\w+?)\((.+?)\)/{0,1}([^\?]*)\?{0,1}(.*?)$`)

// ParsedLink 是拆开后的 GoFrame 数据库链接。
type ParsedLink struct {
	Type     string
	User     string
	Pass     string
	Protocol string
	Host     string
	Port     string
	Name     string
	Extra    string
}

func parseLink(link string) (ParsedLink, error) {
	match := linkPattern.FindStringSubmatch(link)
	if len(match) < 7 {
		return ParsedLink{}, fmt.Errorf("gooq: invalid link %q, want type:user:pass@protocol(host:port)/name", link)
	}
	parsed := ParsedLink{
		Type:     match[1],
		User:     match[2],
		Pass:     match[3],
		Protocol: match[4],
		Extra:    match[7],
	}
	if parsed.Protocol == "file" {
		parsed.Name = match[5]
		return parsed, nil
	}
	parsed.Host, parsed.Port = splitHostPort(match[5])
	parsed.Name = match[6]
	return parsed, nil
}

// splitHostPort 拆分 host:port；没有端口的主机或 unix socket 路径原样作为 host 返回。
func splitHostPort(hostPort string) (host, port string) {
	host, port, err := net.SplitHostPort(hostPort)
	if err == nil {
		return host, port
	}
	return strings.Trim(hostPort, "[]"), ""
}
