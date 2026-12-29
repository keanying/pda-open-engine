/**
 * [INPUT]: 根配置的 data 节点和公共环境变量读取器。
 * [OUTPUT]: Config.Bind 展开连接参数，保留密码引用。校验连接与业务库选项。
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

	"github.com/keanying/pda-open-engine/backend/common-open-engine/config"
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
	Business  string `yaml:"business"`
	Timeout   time.Duration
	MySQL     SQLConfig `yaml:"mysql"`
	StarRocks SQLConfig `yaml:"starrocks"`
	Redis     struct {
		env               config.Environment
		Password          string `yaml:"password" json:"-"`
		Address, Username string
		PasswordEnv       string `yaml:"password_env"`
		DB                int
		PoolSize          int `yaml:"pool_size"`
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

func validateAddress(name, address string) error {
	host, port, err := net.SplitHostPort(address)
	n, parseErr := strconv.Atoi(port)
	if err != nil || host == "" || parseErr != nil || n < 1 || n > 65535 {
		return fmt.Errorf("data.%s 需要有效的主机和端口", name)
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
		if err := validateAddress(name+".address", db.Address); err != nil {
			return err
		}
		if db.Username == "" || db.Database == "" {
			return fmt.Errorf("data.%s 缺少用户名或数据库名", name)
		}
		if db.MaxOpen < 1 || db.MaxIdle < 0 || db.MaxIdle > db.MaxOpen || db.Lifetime <= 0 {
			return fmt.Errorf("data.%s 连接池配置无效", name)
		}
	}
	if err := validateAddress("redis.address", c.Redis.Address); err != nil {
		return err
	}
	if c.Redis.DB < 0 || c.Redis.PoolSize < 1 {
		return fmt.Errorf("data.redis 需要非负 db 和正数 pool_size")
	}
	if len(c.Kafka.Brokers) == 0 || c.Kafka.ClientID == "" {
		return fmt.Errorf("data.kafka 缺少 brokers 或 client_id")
	}
	for _, address := range c.Kafka.Brokers {
		if err := validateAddress("kafka.brokers", address); err != nil {
			return err
		}
	}
	return nil
}
