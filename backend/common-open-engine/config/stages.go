/**
 * [INPUT]: 全站启用顺序、运行端与各环境库名。旧配置由服务入口转换。
 * [OUTPUT]: Resolve 校验启用列表，只展开已启用的库名。Stages 统一约束开发端和运行端。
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
	Enabled   []string
	Runtime   string
	Databases map[string]string
}

var supported = []string{"dev", "pre", "prod"}

func Stages(enabled []string, runtime string) ([]string, string, error) {
	if enabled == nil {
		enabled = []string{"dev"}
	}
	if len(enabled) == 0 {
		return nil, "", errors.New("至少启用一个环境")
	}
	last := -1
	for _, stage := range enabled {
		n := slices.Index(supported, stage)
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
	}
	e.Databases = names
	return nil
}
