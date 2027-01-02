/**
 * [INPUT]: config.yaml、变量文件、启动标识和各公共包的配置结构。
 * [OUTPUT]: readConfig 严格读取 YAML。load 绑定全站环境、AI 模型、MySQL、Redis 和执行器，核对 PDQ 来源与独立分析库账号、API 前缀和监听地址。
 * [POS]: 主入口和独立入口共享的配置边界。
 * [PROTOCOL]: Update this header on change, then check AGENTS.md
 */
package server

import (
	"fmt"
	"net/url"
	"os"
	"regexp"

	"gopkg.in/yaml.v3"

	"pda-open-engine/backend/common-open-engine/agent"
	"pda-open-engine/backend/common-open-engine/auth"
	settings "pda-open-engine/backend/common-open-engine/config"
	"pda-open-engine/backend/common-open-engine/data"
	"pda-open-engine/backend/common-open-engine/execution"
	"pda-open-engine/backend/common-open-engine/logging"
	"pda-open-engine/backend/common-open-engine/metrics"
	"pda-open-engine/backend/common-open-engine/storage"
)

type endpoint struct {
	Domain, Storage string
	ImportLegacy    bool `yaml:"import_legacy"`
}
type config struct {
	App          endpoint
	Web          struct{ Domain, Proxy string }
	API          string
	Services     map[string]endpoint
	Execution    execution.Config
	Data         data.Config
	Logging      logging.Config
	Identity     auth.Config
	Metrics      map[string]metrics.Source
	Agent        agent.Settings
	Environments *settings.Environments
}

func readConfig(path string) (config, error) {
	var c config
	f, err := os.Open(path)
	if err != nil {
		return c, err
	}
	defer f.Close()
	d := yaml.NewDecoder(f)
	d.KnownFields(true)
	err = d.Decode(&c)
	return c, err
}

func load(path, envPath, id string) (string, config, error) {
	c, err := readConfig(path)
	if err != nil {
		return "", c, err
	}
	env, err := settings.Load(path, envPath)
	if err != nil {
		return "", c, err
	}
	if err := c.Data.Bind(env); err != nil {
		return "", c, fmt.Errorf("data: %w", err)
	}
	if err := c.Execution.Bind(env); err != nil {
		return "", c, fmt.Errorf("execution: %w", err)
	}
	// 旧版 YAML 沿用原环境顺序，各业务库按公共库名加环境后缀。禁止静默回退到共享业务库。
	pdg := &c.Execution.PDG
	if c.Environments == nil {
		dbs := map[string]string{}
		for _, stage := range []string{"dev", "pre", "prod"} {
			dbs[stage] = c.Data.MySQL.Database + "_" + stage
		}
		c.Environments = &settings.Environments{Enabled: pdg.Environments, Runtime: pdg.Runtime, Databases: dbs}
	} else if pdg.Environments != nil || pdg.Runtime != "" {
		return "", c, fmt.Errorf("请只在 environments 配置启用顺序和运行环境")
	}
	if err := c.Environments.Resolve(env); err != nil {
		return "", c, fmt.Errorf("environments: %w", err)
	}
	if err := c.Agent.Bind(env, c.Environments.Enabled); err != nil {
		return "", c, err
	}
	if err := c.Data.BindRedis(c.Environments.Enabled); err != nil {
		return "", c, err
	}
	if c.Data.Business != "sqlite" {
		endpoints, err := c.Data.BindStages(c.Environments)
		if err != nil {
			return "", c, err
		}
		if err := storage.ValidateTargets(c.Data.MySQL.Database, c.Environments.Databases, endpoints); err != nil {
			return "", c, err
		}
	}
	pdg.Environments, pdg.Runtime = c.Environments.Enabled, c.Environments.Runtime
	if err := c.Execution.BindStages(env); err != nil {
		return "", c, fmt.Errorf("execution: %w", err)
	}
	for _, stage := range pdg.Environments {
		if c.Execution.ForStage(stage).PDQ.Mode == "starrocks" && (c.Data.Business == "sqlite" || c.Metrics[stage].Database == "") {
			return "", c, fmt.Errorf("PDQ %s 启用 StarRocks 需使用 MySQL 业务库并配置 metrics.%s.database", stage, stage)
		}
		src := c.Metrics[stage]
		if err := c.Data.BindWarehouse(stage, src.Database, src.Username, src.Password); err != nil {
			return "", c, fmt.Errorf("metrics.%s: %w", stage, err)
		}
	}
	c.Identity.Env = env
	c.Identity.Stages = pdg.Environments
	c.Identity.Runtime = pdg.Runtime
	if !regexp.MustCompile(`^(/[a-zA-Z0-9_-]+)+$`).MatchString(c.API) {
		return "", c, fmt.Errorf("api 需要以 / 开头且不能以 / 结尾")
	}
	target := c.Services[id]
	if id == "app" {
		target = c.App
	}
	u, err := url.Parse(target.Domain)
	if err != nil || u.Scheme != "http" || u.Hostname() == "" || u.Port() == "" || u.Path != "" || u.User != nil || u.RawQuery != "" || u.Fragment != "" {
		return "", c, fmt.Errorf("%s.domain 需要 http://主机:端口", id)
	}
	return u.Host, c, nil
}
