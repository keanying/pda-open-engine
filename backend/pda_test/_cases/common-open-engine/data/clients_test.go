/**
 * [INPUT]: 本地测试配置和客户端构造函数。
 * [OUTPUT]: 验证无网络启动、独立连接池、配置错误、登录诊断脱敏与关闭。
 * [POS]: 约束公共客户端的生命周期。
 * [PROTOCOL]: Update this header on change, then check AGENTS.md
 */
package data

import (
	"errors"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/go-sql-driver/mysql"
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

func TestMySQLLoginError(t *testing.T) {
	denied := &mysql.MySQLError{Number: 1045, Message: "Access denied"}
	wrapped := fmt.Errorf("初始化失败: %w", denied)
	const custom = "PRIVATE_MYSQL_SET_IN_CONFIG"
	const secret = "test-only-value"
	for _, tc := range []struct{ env, password, want string }{
		{"", "", "未指定变量名"},
		{"PDA_MYSQL_PASSWORD", "", "PDA_MYSQL_PASSWORD"},
		{custom, "", "data.mysql.password_env"},
		{custom, secret, "来源主机授权"},
	} {
		if tc.env != "" {
			t.Setenv(tc.env, tc.password)
		}
		cfg := SQLConfig{PasswordEnv: tc.env}
		err := cfg.MySQLLoginError(wrapped)
		if !errors.Is(err, denied) || !strings.Contains(err.Error(), tc.want) {
			t.Fatal("未保留错误或缺少登录提示")
		}
		if strings.Contains(err.Error(), custom) || strings.Contains(err.Error(), secret) {
			t.Fatal("登录提示泄漏了配置")
		}
	}
	cfg := SQLConfig{}
	other := &mysql.MySQLError{Number: 1049, Message: "Unknown database"}
	if cfg.MySQLLoginError(nil) != nil || cfg.MySQLLoginError(other) != other {
		t.Fatal("不应改写非登录错误")
	}
}
