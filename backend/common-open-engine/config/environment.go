/**
 * [INPUT]: 进程环境、配置文件路径和可选的 -env 文件路径。
 * [OUTPUT]: Load 读取一个变量文件。Get 优先取进程变量。Defined 区分空值和未配置。
 * [POS]: 公共配置层。文件值只供本次启动使用，不写回进程和磁盘。
 * [PROTOCOL]: Update this header on change, then check AGENTS.md
 */
package config

import (
	"bufio"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"unicode/utf8"
)

var variable = regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_]*$`)

// 零值只查进程环境。文件内容留在闭包中，格式化配置时不会展开密钥。
type Environment struct {
	lookup func(string) (string, bool)
}

func Load(configPath, envPath string) (Environment, error) {
	explicit := envPath != ""
	if !explicit {
		envPath = filepath.Join(filepath.Dir(configPath), ".env")
	}
	f, err := os.Open(envPath)
	if err != nil {
		if !explicit && os.IsNotExist(err) {
			return Environment{}, nil
		}
		return Environment{}, fmt.Errorf("读取环境变量文件失败: %w", err)
	}
	defer f.Close()

	values := make(map[string]string)
	scanner := bufio.NewScanner(f)
	for line := 1; scanner.Scan(); line++ {
		text := scanner.Text()
		if line == 1 {
			text = strings.TrimPrefix(text, "\uFEFF")
		}
		text = strings.TrimSpace(text)
		if text == "" || strings.HasPrefix(text, "#") {
			continue
		}
		key, raw, ok := strings.Cut(strings.TrimPrefix(text, "export "), "=")
		key = strings.TrimSpace(key)
		if !ok || !variable.MatchString(key) {
			return Environment{}, fmt.Errorf("%s 第 %d 行需要 变量名=值", envPath, line)
		}
		if _, exists := values[key]; exists {
			return Environment{}, fmt.Errorf("%s 第 %d 行变量重复", envPath, line)
		}
		value, ok := parseValue(raw)
		if !ok || !utf8.ValidString(value) || strings.IndexByte(value, 0) >= 0 {
			return Environment{}, fmt.Errorf("%s 第 %d 行变量值格式错误，请检查引号和编码", envPath, line)
		}
		values[key] = value
	}
	if err := scanner.Err(); err != nil {
		return Environment{}, fmt.Errorf("读取 %s 失败: %w", envPath, err)
	}
	return Environment{lookup: func(key string) (string, bool) {
		value, ok := values[key]
		return value, ok
	}}, nil
}

// 单引号保留原文，双引号识别转义。密码里的 $ 和 = 均按原文读取。
func parseValue(raw string) (string, bool) {
	s := strings.TrimSpace(raw)
	var value, rest string
	switch {
	case strings.HasPrefix(s, "'"):
		var ok bool
		value, rest, ok = strings.Cut(s[1:], "'")
		if !ok {
			return "", false
		}
	case strings.HasPrefix(s, "\""):
		quoted, err := strconv.QuotedPrefix(s)
		if err != nil {
			return "", false
		}
		value, err = strconv.Unquote(quoted)
		if err != nil {
			return "", false
		}
		rest = s[len(quoted):]
	default:
		for i := 1; i < len(raw); i++ {
			if raw[i] == '#' && (raw[i-1] == ' ' || raw[i-1] == '\t') {
				return strings.TrimSpace(raw[:i]), true
			}
		}
		return s, true
	}
	rest = strings.TrimSpace(rest)
	return value, rest == "" || strings.HasPrefix(rest, "#")
}

func (e Environment) Defined(key string) bool {
	if _, ok := os.LookupEnv(key); ok {
		return true
	}
	if e.lookup == nil {
		return false
	}
	_, ok := e.lookup(key)
	return ok
}

func (e Environment) Get(key string) string {
	if key == "" {
		return ""
	}
	keys := []string{key}
	switch key {
	case "MYSQL_PASSWORD", "STARROCKS_PASSWORD", "REDIS_PASSWORD":
		// 旧版 IDEA 运行配置里的密码也优先于文件。
		keys = append(keys, "PDA_"+key)
	}
	for _, name := range keys {
		if v, ok := os.LookupEnv(name); ok {
			return v
		}
	}
	if e.lookup != nil {
		for _, name := range keys {
			if v, ok := e.lookup(name); ok {
				return v
			}
		}
	}
	return ""
}
