/**
 * [INPUT]: 全站启用顺序、运行端、环境库名和独立连接引用。旧配置由服务入口转换。
 * [OUTPUT]: Resolve 校验启用列表，只展开已启用的库名和独立连接。Stages 统一约束开发端和默认运行端。StageIndex 固定环境序号。
 * [POS]: 全站配置与独立 PDG 共用一个环境顺序规则。库名只在后端使用。
 * [PROTOCOL]: Update this header on change, then check AGENTS.md
 */
package config

import (
	"errors"
	"fmt"
	"slices"
)

type Environments struct {
	Enabled     []string
	Runtime     string
	Databases   map[string]string
	Connections map[string]Connection
}

type Connection struct {
	Address, Username string
	Password          string `json:"-"`
}

var supported = []string{"dev", "pre", "prod"}

// 环境序号固定，关闭其他环境不会改变已启用环境的默认分库。
func StageIndex(stage string) int { return slices.Index(supported, stage) }

func Stages(enabled []string, runtime string) ([]string, string, error) {
	if enabled == nil {
		enabled = []string{"dev"}
	}
	if len(enabled) == 0 {
		return nil, "", errors.New("至少启用一个环境")
	}
	last := -1
	for _, stage := range enabled {
		n := StageIndex(stage)
		if n <= last || (last == -1 && stage == "prod") {
			return nil, "", errors.New("需按 dev、pre、prod 顺序启用环境，开发端只能为 dev 或 pre")
		}
		last = n
	}
	if runtime == "" {
		runtime = enabled[0]
	}
	if !slices.Contains(enabled, runtime) {
		return nil, "", errors.New("运行环境未启用")
	}
	return enabled, runtime, nil
}

func (e *Environments) Resolve(env Environment) error {
	if err := env.Expand(&e.Runtime); err != nil {
		return err
	}
	var err error
	e.Enabled, e.Runtime, err = Stages(e.Enabled, e.Runtime)
	if err != nil {
		return err
	}
	for k := range e.Databases {
		if !slices.Contains(supported, k) {
			return fmt.Errorf("未知的环境库标识 %q", k)
		}
	}
	for k := range e.Connections {
		if !slices.Contains(supported, k) {
			return fmt.Errorf("未知的环境连接标识 %q", k)
		}
	}
	connections := make(map[string]Connection)
	names := make(map[string]string, len(e.Enabled))
	for _, stage := range e.Enabled {
		name := e.Databases[stage]
		if err := env.Expand(&name); err != nil {
			return fmt.Errorf("databases.%s: %w", stage, err)
		}
		if name == "" {
			return fmt.Errorf("缺少 environments.databases.%s", stage)
		}
		names[stage] = name
		c := e.Connections[stage]
		if err := env.Expand(&c.Address, &c.Username); err != nil {
			return fmt.Errorf("connections.%s: %w", stage, err)
		}
		secret, err := env.Password(c.Password, "", true)
		if err != nil {
			return fmt.Errorf("connections.%s.password: %w", stage, err)
		}
		if c.Address == "" && c.Username == "" && secret == "" {
			continue
		}
		if c.Address == "" || c.Username == "" || secret == "" {
			return fmt.Errorf("connections.%s 独立连接需要同时配置地址、用户名和密码", stage)
		}
		connections[stage] = c
	}
	e.Connections = connections
	e.Databases = names
	return nil
}
