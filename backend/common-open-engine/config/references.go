/**
 * [INPUT]: YAML 解码后的后端配置字段与 Environment。
 * [OUTPUT]: Expand 解析整字段变量引用。Password 仅接受密码变量引用或旧变量名。
 * [POS]: 仅替换调用方选定的字段。变量值不再作为 YAML 或表达式解析。
 * [PROTOCOL]: Update this header on change, then check AGENTS.md
 */
package config

import (
	"errors"
	"fmt"
	"strings"
)

func (e Environment) Expand(fields ...*string) error {
	for _, field := range fields {
		if !strings.HasPrefix(*field, "${") {
			continue
		}
		value, err := e.resolve(*field, false, false)
		if err != nil {
			return err
		}
		*field = value
	}
	return nil
}

func (e Environment) Password(ref, legacy string, optional bool) (string, error) {
	if ref == "" {
		return e.Get(legacy), nil
	}
	if legacy != "" {
		return "", errors.New("password 和 password_env 只能配置一项")
	}
	return e.resolve(ref, true, optional)
}

func (e Environment) resolve(ref string, secret, optional bool) (string, error) {
	body, ok := strings.CutPrefix(ref, "${")
	body, closed := strings.CutSuffix(body, "}")
	name, fallback, hasDefault := strings.Cut(body, ":-")
	if !ok || !closed || !variable.MatchString(name) || strings.ContainsAny(fallback, "{}") {
		return "", errors.New("环境变量引用格式错误，请使用 ${变量名} 或 ${变量名:-默认值}")
	}
	if secret && fallback != "" {
		return "", errors.New("密码不能在 YAML 中设置明文默认值")
	}
	if value := e.Get(name); value != "" {
		return value, nil
	}
	if hasDefault || optional {
		return fallback, nil
	}
	return "", fmt.Errorf("缺少非空环境变量 %s，请在进程环境或所用的环境变量文件中设置", name)
}
