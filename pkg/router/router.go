// Package router 提供 Subject 层级路由匹配。
package router

import "strings"

// Match 判断订阅模式是否匹配目标 Subject。
// pattern 中星号匹配单层，大于号匹配后续所有层级；空模式不匹配任何 Subject。
func Match(pattern, subject string) bool {
	pattern = strings.TrimSpace(pattern)
	subject = strings.TrimSpace(subject)
	if pattern == "" || subject == "" {
		return false
	}
	parts := strings.Split(pattern, ".")
	tokens := strings.Split(subject, ".")
	for i, seg := range parts {
		if seg == ">" {
			return i < len(tokens)
		}
		if i >= len(tokens) {
			return false
		}
		if seg != "*" && seg != tokens[i] {
			return false
		}
	}
	return len(parts) == len(tokens)
}
