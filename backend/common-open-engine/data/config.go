/**
 * [INPUT]: 根配置的 data 节点和公共环境变量读取器。
 * [OUTPUT]: Config.Bind 展开连接参数，保留密码引用。BindStages 绑定 MySQL 实例。BindWarehouse 按分析库校验专用账号。BindRedis 分配独立逻辑库。
 * [POS]: 主服务和独立服务共用业务库类型与连接参数。
 * [PROTOCOL]: Update this header on change, then check AGENTS.md
 */
package data

import (
	"fmt"
	"net"
	"strconv"
	"strings"
	"time"

	"pda-open-engine/backend/common-open-engine/config"
)

type SQLConfig struct {
	env                         config.Environment
	Password                    string `yaml:"password" json:"-"`
	Address, Username, Database string
	PasswordEnv                 string `yaml:"password_env"`
	MaxOpen                     int    `yaml:"max_open"`
	MaxIdle                     int    `yaml:"max_idle"`
	Lifetime                    time.Duration
}

type Config struct {
	Business   string `yaml:"business"`
	Timeout    time.Duration
	Stages     map[string]SQLConfig `yaml:"-" json:"-"`
	Warehouses map[string]SQLConfig `yaml:"-" json:"-"`
	MySQL      SQLConfig            `yaml:"mysql"`
	StarRocks  SQLConfig            `yaml:"starrocks"`
	Redis      struct {
		env               config.Environment
		Password          string `yaml:"password" json:"-"`
		Address, Username string
		PasswordEnv       string `yaml:"password_env"`
		DB                int
		Databases         map[string]string `yaml:"databases"`
		Stages            map[string]int    `yaml:"-"`
		PoolSize          int               `yaml:"pool_size"`
	}
	Kafka struct {
		Brokers  []string
		ClientID string `yaml:"client_id"`
	}
}

// 先解析地址与账号。仅在打开客户端时读取密码，离线探针不依赖业务库密码。
func (c *Config) Bind(env config.Environment) error {
	c.MySQL.env, c.StarRocks.env, c.Redis.env = env, env, env
	if err := env.Expand(&c.Business, &c.MySQL.Address, &c.MySQL.Username, &c.MySQL.Database,
		&c.StarRocks.Address, &c.StarRocks.Username, &c.StarRocks.Database,
		&c.Redis.Address, &c.Redis.Username, &c.Kafka.ClientID); err != nil {
		return err
	}
	var brokers []string
	for _, entry := range c.Kafka.Brokers {
		if err := env.Expand(&entry); err != nil {
			return err
		}
		for _, address := range strings.Split(entry, ",") {
			brokers = append(brokers, strings.TrimSpace(address))
		}
	}
	c.Kafka.Brokers = brokers
	return nil
}

// 独立实例必须显式提供凭据，避免将公共库密码发送至其他主机。
func (c *Config) BindStages(e *config.Environments) (map[string]string, error) {
	c.Stages = make(map[string]SQLConfig)
	endpoints := map[string]string{"": c.MySQL.Address}
	for stage, v := range e.Connections {
		if err := validateAddress("environments.connections."+stage+".address", v.Address); err != nil {
			return nil, err
		}
		opt := c.MySQL
		opt.Address, opt.Username, opt.Password, opt.PasswordEnv, opt.Database = v.Address, v.Username, v.Password, "", e.Databases[stage]
		c.Stages[stage] = opt
		endpoints[stage] = v.Address
	}
	return endpoints, nil
}

// 同一 StarRocks 实例可按库指定受限账号。仅库名沿用旧连接，凭据不完整时禁止回退。
func (c *Config) BindWarehouse(stage, database, username, password string) error {
	if username == "" && password == "" {
		return nil
	}
	base := c.StarRocks
	if err := base.env.Expand(&username); err != nil {
		return err
	}
	if c.Business == "sqlite" || database == "" || username == "" || password == "" {
		return fmt.Errorf("独立分析库需同时配置 database、username 和 password，并使用 MySQL 业务库")
	}
	secret, err := base.env.Password(password, "", false)
	if err != nil {
		return err
	}
	if secret == "" || strings.EqualFold(username, base.Username) {
		return fmt.Errorf("需使用独立的 StarRocks 账号和非空密码")
	}
	for other, pool := range c.Warehouses {
		if strings.EqualFold(username, pool.Username) {
			return fmt.Errorf("分析库账号与 %s 重复", other)
		}
	}
	if c.Warehouses == nil {
		c.Warehouses = make(map[string]SQLConfig)
	}
	base.Database, base.Username, base.Password, base.PasswordEnv = database, username, password, ""
	c.Warehouses[stage] = base
	return nil
}

// 旧配置从公共库号向后按固定顺序分配。显式配置必须覆盖全部启用环境。
func (c *Config) BindRedis(enabled []string) error {
	r := &c.Redis
	if r.DB < 0 {
		return fmt.Errorf("data.redis.db 必须为非负整数")
	}
	for stage := range r.Databases {
		if config.StageIndex(stage) < 0 {
			return fmt.Errorf("data.redis.databases 未知环境 %q", stage)
		}
	}
	used := map[int]string{r.DB: "公共库"}
	r.Stages = make(map[string]int, len(enabled))
	for _, stage := range enabled {
		index := config.StageIndex(stage)
		if index < 0 {
			return fmt.Errorf("未知 Redis 环境 %q", stage)
		}
		db := r.DB + index + 1
		if r.Databases != nil {
			raw := r.Databases[stage]
			if err := r.env.Expand(&raw); err != nil {
				return fmt.Errorf("data.redis.databases.%s: %w", stage, err)
			}
			var err error
			db, err = strconv.Atoi(raw)
			if err != nil {
				return fmt.Errorf("data.redis.databases.%s 必须指定非负整数", stage)
			}
		}
		if db < 0 {
			return fmt.Errorf("data.redis.databases.%s 库号无效", stage)
		}
		if prior, ok := used[db]; ok {
			return fmt.Errorf("Redis %s 与 %s 不能共用 DB %d", stage, prior, db)
		}
		used[db], r.Stages[stage] = stage, db
	}
	return nil
}

func validateAddress(name, address string) error {
	host, port, err := net.SplitHostPort(address)
	n, parseErr := strconv.Atoi(port)
	if err != nil || host == "" || parseErr != nil || n < 1 || n > 65535 {
		return fmt.Errorf("%s 需要有效的主机和端口", name)
	}
	return nil
}

func (c Config) validate() error {
	if c.Business != "" && c.Business != "mysql" && c.Business != "sqlite" {
		return fmt.Errorf("data.business 仅支持 mysql 或本机演示 sqlite")
	}
	if c.Timeout <= 0 {
		return fmt.Errorf("data.timeout 必须大于零")
	}
	for name, db := range map[string]SQLConfig{"mysql": c.MySQL, "starrocks": c.StarRocks} {
		if err := validateAddress("data."+name+".address", db.Address); err != nil {
			return err
		}
		if db.Username == "" || db.Database == "" {
			return fmt.Errorf("data.%s 缺少用户名或数据库名", name)
		}
		if db.MaxOpen < 1 || db.MaxIdle < 0 || db.MaxIdle > db.MaxOpen || db.Lifetime <= 0 {
			return fmt.Errorf("data.%s 连接池配置无效", name)
		}
	}
	if err := validateAddress("data.redis.address", c.Redis.Address); err != nil {
		return err
	}
	if c.Redis.DB < 0 || c.Redis.PoolSize < 1 {
		return fmt.Errorf("data.redis 需要非负 db 和正数 pool_size")
	}
	if len(c.Kafka.Brokers) == 0 || c.Kafka.ClientID == "" {
		return fmt.Errorf("data.kafka 缺少 brokers 或 client_id")
	}
	for _, address := range c.Kafka.Brokers {
		if err := validateAddress("data.kafka.brokers", address); err != nil {
			return err
		}
	}
	return nil
}
