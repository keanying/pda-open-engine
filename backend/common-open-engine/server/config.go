/**
 * [INPUT]: config.yaml、变量文件、启动标识和各公共包的配置结构。
 * [OUTPUT]: load 严格读取 YAML，绑定后端变量，校验 API 前缀与监听地址。
 * [POS]: 主入口和独立入口共享的配置边界。
 * [PROTOCOL]: Update this header on change, then check AGENTS.md
 */
package server

import (
	"fmt"
	"net/url"
	"os"
	"regexp"

	"github.com/keanying/pda-open-engine/backend/common-open-engine/auth"
	settings "github.com/keanying/pda-open-engine/backend/common-open-engine/config"
	"github.com/keanying/pda-open-engine/backend/common-open-engine/data"
	"github.com/keanying/pda-open-engine/backend/common-open-engine/execution"
	"github.com/keanying/pda-open-engine/backend/common-open-engine/logging"
	"gopkg.in/yaml.v3"
)

type endpoint struct{ Domain, Storage string }
type config struct {
	App       endpoint
	Web       struct{ Domain, Proxy string }
	API       string
	Services  map[string]endpoint
	Execution execution.Config
	Data      data.Config
	Logging   logging.Config
	Identity  auth.Config
}

func load(path, envPath, id string) (string, config, error) {
	var c config
	f, err := os.Open(path)
	if err != nil {
		return "", c, err
	}
	defer f.Close()
	d := yaml.NewDecoder(f)
	d.KnownFields(true)
	if err := d.Decode(&c); err != nil {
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
	c.Identity.Env = env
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
