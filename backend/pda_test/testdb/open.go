/**
 * [INPUT]: 显式指定的回环地址、tester 账号和空测试库。
 * [OUTPUT]: Open、Schemas 和 Topology 返回同实例或跨实例的空测试库，测试结束后自动关闭。
 * [POS]: 仅供集成测试使用。拒绝应用配置和非空库。
 * [PROTOCOL]: Update this header on change, then check AGENTS.md
 */
package testdb

import (
	"context"
	"database/sql"
	"net"
	"os"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/go-sql-driver/mysql"
)

// Open 限制集成测试的地址、账号、库名前缀和初始状态。
func Open(t *testing.T, variable string) (*sql.DB, string) {
	t.Helper()
	name := os.Getenv(variable)
	return openEmpty(t, name), name
}

// Schemas 通过显式的测试前缀选择四个预建空库。不同测试使用独立的 suite。
func Schemas(t *testing.T, suite string) (*sql.DB, string, map[string]string) {
	t.Helper()
	prefix := os.Getenv("PDA_TEST_SCHEMA_PREFIX")
	if prefix == "" {
		t.Skip("未指定分库测试前缀 PDA_TEST_SCHEMA_PREFIX")
	}
	base := prefix + "_" + suite + "_"
	platform := base + "platform"
	pool := openEmpty(t, platform)
	names := make(map[string]string)
	for _, stage := range []string{"dev", "pre", "prod"} {
		names[stage] = base + stage
		openEmpty(t, names[stage])
	}
	return pool, platform, names
}

func openEmpty(t *testing.T, name string) *sql.DB {
	t.Helper()
	return openAt(t, name, "")
}

func openAt(t *testing.T, name, suffix string) *sql.DB {
	t.Helper()
	address := os.Getenv("PDA_TEST_MYSQL_ADDR" + suffix)
	if address == "" || name == "" {
		t.Skip("未指定隔离 MySQL 实例和空测试库")
	}
	host, _, err := net.SplitHostPort(address)
	if err != nil || host != "127.0.0.1" || !regexp.MustCompile(`^pda_test_[a-z0-9_]{1,55}$`).MatchString(name) {
		t.Fatal("仅可使用本机临时测试库")
	}
	cfg := mysql.NewConfig()
	cfg.Net, cfg.Addr, cfg.DBName, cfg.User, cfg.Passwd = "tcp", address, name, "tester", os.Getenv("PDA_TEST_MYSQL_PASSWORD"+suffix)
	pool, err := sql.Open("mysql", cfg.FormatDSN())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { pool.Close() })
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	var n int
	if err := pool.QueryRowContext(ctx, "SELECT COUNT(*) FROM information_schema.tables WHERE table_schema=?", name).Scan(&n); err != nil || n != 0 {
		t.Fatal("必须使用空库", err)
	}
	return pool
}

// Topology 允许部分环境独立部署。独立实例使用相同的库名以检测仅按库名路由的错误。
func Topology(t *testing.T, suite string) (*sql.DB, string, map[string]string, map[string]*sql.DB) {
	t.Helper()
	prefix := os.Getenv("PDA_TEST_SCHEMA_PREFIX")
	if prefix == "" {
		t.Skip("未指定分库测试前缀")
	}
	base := prefix + "_" + suite + "_"
	platform := base + "platform"
	pool := openEmpty(t, platform)
	names := map[string]string{}
	pools := map[string]*sql.DB{}
	for _, stage := range []string{"dev", "pre", "prod"} {
		suffix := "_" + strings.ToUpper(stage)
		if os.Getenv("PDA_TEST_MYSQL_ADDR"+suffix) == "" {
			names[stage] = base + stage
			openEmpty(t, names[stage])
		} else {
			names[stage] = base + "business"
			pools[stage] = openAt(t, names[stage], suffix)
		}
	}
	return pool, platform, names, pools
}
