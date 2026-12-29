/**
 * [INPUT]: 本地测试配置和客户端构造函数。
 * [OUTPUT]: 验证无网络启动、独立连接池、配置错误与关闭。
 * [POS]: 约束公共客户端的生命周期。
 * [PROTOCOL]: Update this header on change, then check AGENTS.md
 */
package data

import (
	"testing"
	"time"
)

func testConfig() Config {
	c := Config{Timeout: time.Second}
	c.MySQL = SQLConfig{Address: "localhost:3306", Username: "test", Database: "test", MaxOpen: 9, Lifetime: time.Minute}
	c.StarRocks = c.MySQL
	c.StarRocks.Address = "localhost:9030"
	c.StarRocks.MaxOpen = 3
	c.Redis.Address = "localhost:6379"
	c.Redis.PoolSize = 2
	c.Kafka.ClientID = "test"
	c.Kafka.Brokers = []string{"localhost:9092"}
	return c
}

func TestClients(t *testing.T) {
	t.Setenv("TEST_CACHE_PASSWORD", "a:b@c")
	cfg := testConfig()
	cfg.Redis.PasswordEnv = "TEST_CACHE_PASSWORD"
	clients, err := Open(cfg)
	if err != nil {
		t.Fatal(err)
	}
	if clients.MySQL.Stats().MaxOpenConnections != 9 || clients.StarRocks.Stats().MaxOpenConnections != 3 {
		t.Error("连接池配置不匹配")
	}
	if clients.Redis.Options().Password != "a:b@c" || clients.Kafka == nil {
		t.Error("客户端初始化失败")
	}
	if err := clients.Close(); err != nil {
		t.Fatal(err)
	}
}

func TestInvalidConfig(t *testing.T) {
	for name, modify := range map[string]func(*Config){
		"mysql":     func(c *Config) { c.MySQL.MaxIdle = 10 },
		"starrocks": func(c *Config) { c.StarRocks.Address = "localhost" },
		"redis":     func(c *Config) { c.Redis.DB = -1 },
		"kafka":     func(c *Config) { c.Kafka.Brokers = nil },
		"timeout":   func(c *Config) { c.Timeout = 0 },
	} {
		t.Run(name, func(t *testing.T) {
			c := testConfig()
			modify(&c)
			if clients, err := Open(c); err == nil {
				clients.Close()
				t.Error("未拒绝无效配置")
			}
		})
	}
}
