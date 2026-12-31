/**
 * [INPUT]: 已启用环境、execution 模块默认值和分环境执行配置。
 * [OUTPUT]: BindStages 校验环境和调度范围。ForStage 生成环境执行参数。RouteStages 按已启用环境选择网关和处理器。
 * [POS]: 只继承通用选项。云端连接和作业绑定限于显式配置的环境。
 * [PROTOCOL]: Update this header on change, then check AGENTS.md
 */
package execution

import (
	"fmt"
	"net/http"
	"slices"

	"pda-open-engine/backend/common-open-engine/config"
)

type Stage struct {
	PDG struct {
		Scheduler string
		Timezone  string
		Mode      string
		DLC       *Options
		Oceanus   *OceanusOptions
	}
	PDQ struct {
		Mode      string
		MaxRows   int `yaml:"max_rows"`
		Timeout   int `yaml:"timeout_seconds"`
		Retention int `yaml:"ttl_minutes"`
		DLC       *Options
	}
}

// 只解析已启用环境的引用。未配置的环境不读取该环境凭据。
func (c *Config) BindStages(env config.Environment) error {
	if err := env.Expand(&c.PDG.Scope); err != nil {
		return err
	}
	switch c.PDG.Scope {
	case "", "all", "runtime":
	default:
		return fmt.Errorf("pdg.scheduler_scope 仅支持 all 或 runtime")
	}
	for name, stage := range c.Stages {
		if config.StageIndex(name) < 0 {
			return fmt.Errorf("stages 未知环境 %q", name)
		}
		if !slices.Contains(c.PDG.Environments, name) {
			continue
		}
		if err := env.Expand(&stage.PDG.Scheduler, &stage.PDG.Timezone, &stage.PDG.Mode, &stage.PDQ.Mode); err != nil {
			return fmt.Errorf("stages.%s: %w", name, err)
		}
		switch stage.PDG.Scheduler {
		case "", "true", "false":
		default:
			return fmt.Errorf("stages.%s.pdg.scheduler 仅支持 true 或 false", name)
		}
		for _, opts := range []*Options{stage.PDG.DLC, stage.PDQ.DLC} {
			if opts != nil {
				if err := opts.bind(env); err != nil {
					return fmt.Errorf("stages.%s.dlc: %w", name, err)
				}
			}
		}
		if o := stage.PDG.Oceanus; o != nil {
			if err := o.bind(env); err != nil {
				return fmt.Errorf("stages.%s.pdg.oceanus: %w", name, err)
			}
		}
		c.Stages[name] = stage
	}
	// 跨环境复用同一作业会让一边的停止操作终止另一边的运行。
	type binding struct{ region, workspace, job string }
	used := map[binding]string{}
	for _, name := range c.PDG.Environments {
		o := c.ForStage(name).PDG.Oceanus
		if !o.Enabled {
			continue
		}
		for _, job := range o.Jobs {
			key := binding{o.Region, o.Workspace, job.ID}
			if prior, ok := used[key]; ok {
				return fmt.Errorf("Oceanus 作业不能在 %s 与 %s 重复绑定", prior, name)
			}
			used[key] = name
		}
	}
	return nil
}

// 旧版顶层 DLC 与 Oceanus 凭据只属于 APP_ENV。其他环境默认本地校验和无业务表的只读查询。
func (c Config) ForStage(name string) Config {
	override := c.Stages[name]
	runtime := c.PDG.Runtime
	if runtime == "" && len(c.PDG.Environments) != 0 {
		runtime = c.PDG.Environments[0]
	}
	if name != runtime && runtime != "" {
		c.PDG.Mode, c.PDG.DLC, c.PDG.Oceanus = "preview", Options{}, OceanusOptions{}
		c.PDQ.Mode, c.PDQ.DLC = "local", Options{}
	}
	p, q := override.PDG, override.PDQ
	c.PDG.Scheduler = c.PDG.Scheduler && p.Scheduler != "false" && (c.PDG.Scope != "runtime" || name == runtime)
	if p.Timezone != "" {
		c.PDG.Timezone = p.Timezone
	}
	if p.Mode != "" {
		c.PDG.Mode = p.Mode
	}
	if p.DLC != nil {
		c.PDG.DLC = *p.DLC
	}
	if p.Oceanus != nil {
		c.PDG.Oceanus = *p.Oceanus
	}
	if q.Mode != "" {
		c.PDQ.Mode = q.Mode
	}
	if q.MaxRows != 0 {
		c.PDQ.MaxRows = q.MaxRows
	}
	if q.Timeout != 0 {
		c.PDQ.Timeout = q.Timeout
	}
	if q.Retention != 0 {
		c.PDQ.Retention = q.Retention
	}
	if q.DLC != nil {
		c.PDQ.DLC = *q.DLC
	}
	c.Stages, c.PDG.Runtime = nil, name
	return c
}

func (c Config) CloudEnabled() bool {
	for _, name := range c.PDG.Environments {
		v := c.ForStage(name)
		if v.PDG.Mode == "dlc" || v.PDQ.Mode == "dlc" || v.PDG.Oceanus.Enabled {
			return true
		}
	}
	return false
}

// 未带环境头的旧请求沿用首个启用环境。指定未启用环境时不回退。
func RouteStages(parent *http.ServeMux, first string, handlers map[string]http.Handler) {
	parent.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		stage := r.Header.Get("X-PDA-Environment")
		if stage == "" {
			stage = first
			r.Header.Set("X-PDA-Environment", stage)
		}
		handler := handlers[stage]
		if handler == nil {
			http.Error(w, "环境未启用", http.StatusNotFound)
			return
		}
		handler.ServeHTTP(w, r)
	})
}
