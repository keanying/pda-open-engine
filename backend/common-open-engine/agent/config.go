/**
 * [INPUT]: config.Environment 解析 agent 下各环境的变量引用。
 * [OUTPUT]: Settings.Bind 校验模型、地址、密钥引用与工具协议。空配置关闭对应环境。
 * [POS]: 服务启动时绑定。每个环境独立选择模型，密钥不进入前端配置。
 * [PROTOCOL]: Update this header on change, then check AGENTS.md
 */
package agent

import (
	"errors"
	"fmt"
	"net"
	"net/url"
	"slices"
	"strings"
	"unicode"

	"pda-open-engine/backend/common-open-engine/config"
)

type Config struct {
	BaseURL     string `yaml:"base_url"`
	Model       string `yaml:"model"`
	APIKey      string `yaml:"api_key" json:"-"`
	ToolCalling string `yaml:"tool_calling"`
	local       bool
}

type Settings map[string]Config

func (s Settings) Bind(env config.Environment, enabled []string) error {
	for stage, cfg := range s {
		if err := env.Expand(&cfg.BaseURL, &cfg.Model, &cfg.ToolCalling); err != nil {
			return fmt.Errorf("agent.%s: %w", stage, err)
		}
		key, err := env.Password(cfg.APIKey, "", true)
		if err != nil {
			return fmt.Errorf("agent.%s.api_key 请使用密钥变量引用", stage)
		}
		cfg.APIKey = key
		if cfg.BaseURL == "" && cfg.Model == "" && key == "" {
			delete(s, stage)
			continue
		}
		if !slices.Contains(enabled, stage) {
			return fmt.Errorf("agent.%s 未启用该环境", stage)
		}
		if err := cfg.validate(); err != nil {
			return fmt.Errorf("agent.%s: %w", stage, err)
		}
		s[stage] = cfg
	}
	return nil
}

func (c *Config) validate() error {
	if c.Model == "" || len(c.Model) > 128 || strings.IndexFunc(c.Model, func(r rune) bool { return unicode.IsSpace(r) || unicode.IsControl(r) }) >= 0 {
		return errors.New("请填写有效的 model")
	}
	c.BaseURL = strings.TrimRight(c.BaseURL, "/")
	u, err := url.Parse(c.BaseURL)
	if err != nil || u.Hostname() == "" || u.User != nil || u.RawQuery != "" || u.ForceQuery || u.Fragment != "" || u.Opaque != "" {
		return errors.New("base_url 请填写模型服务地址，不含账号、查询参数或片段")
	}
	c.local = net.ParseIP(u.Hostname()).IsLoopback() || u.Hostname() == "localhost"
	if u.Scheme != "https" && !(c.local && u.Scheme == "http") {
		return errors.New("base_url 除本机回环地址外必须使用 HTTPS")
	}
	switch c.ToolCalling {
	case "", "off", "native":
	case "local":
		if !c.local {
			return errors.New("tool_calling 的 local 协议仅限回环地址")
		}
	default:
		return errors.New("tool_calling 只支持 native、local 或 off")
	}
	return nil
}
