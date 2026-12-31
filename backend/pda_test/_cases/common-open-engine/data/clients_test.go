/**
 * [INPUT]: 本地测试配置和客户端构造函数。
 * [OUTPUT]: 验证无网络启动、独立连接池、Redis 同键分库与旧版兼容、配置错误、登录诊断脱敏与关闭。
 * [POS]: 约束公共客户端的生命周期。
 * [PROTOCOL]: Update this header on change, then check AGENTS.md
 */
package data

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"net"
	"os"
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

func TestRedisDatabaseMapping(t *testing.T) {
	cfg := testConfig()
	cfg.Redis.DB = 4
	if err := cfg.BindRedis([]string{"pre", "prod"}); err != nil || cfg.Redis.Stages["pre"] != 6 || cfg.Redis.Stages["prod"] != 7 {
		t.Fatal("旧配置须按固定环境偏移分库", err)
	}
	for _, dbs := range []map[string]string{{"pre": "1"}, {"pre": "1", "prod": "2", "prd": "3"}, {"pre": "1", "prod": "1"}, {"pre": "4", "prod": "2"}} {
		cfg.Redis.Databases = dbs
		if err := cfg.BindRedis([]string{"pre", "prod"}); err == nil {
			t.Fatal("无效库号被接受", dbs)
		}
	}
}

// 只在显式指定的临时回环服务写入同一个随机键。失败时键也会自动过期。
func TestRedisStageIsolation(t *testing.T) {
	address := os.Getenv("PDA_TEST_REDIS_ADDR")
	if address == "" {
		t.Skip("未指定临时 Redis 地址")
	}
	host, _, err := net.SplitHostPort(address)
	if err != nil || !net.ParseIP(host).IsLoopback() {
		t.Fatal("仅允许本机临时 Redis")
	}
	cfg := testConfig()
	cfg.Redis.Address = address
	cfg.Redis.PasswordEnv = "PDA_TEST_REDIS_PASSWORD"
	cfg.Redis.Databases = map[string]string{"dev": "5", "pre": "6", "prod": "7"}
	if err := cfg.BindRedis([]string{"dev", "pre", "prod"}); err != nil {
		t.Fatal(err)
	}
	clients, err := Open(cfg)
	if err != nil {
		t.Fatal(err)
	}
	defer clients.Close()
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	var token [16]byte
	if _, err := rand.Read(token[:]); err != nil {
		t.Fatal(err)
	}
	key := "pda:test:stage:" + hex.EncodeToString(token[:])
	for stage, cache := range clients.RedisStages {
		if ok, err := cache.SetNX(ctx, key, stage, time.Minute).Result(); err != nil || !ok {
			t.Fatal("同名键发生冲突", stage, err)
		}
	}
	if n, err := clients.Redis.Exists(ctx, key).Result(); err != nil || n != 0 {
		t.Fatal("环境键流入公共库", err)
	}
	for stage, cache := range clients.RedisStages {
		if got, err := cache.Get(ctx, key).Result(); err != nil || got != stage {
			t.Fatal("读取其他环境的值", stage, got, err)
		}
		if err := cache.Del(ctx, key).Err(); err != nil {
			t.Fatal(err)
		}
	}
}
