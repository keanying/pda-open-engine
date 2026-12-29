/**
 * [INPUT]: 根配置副本、临时变量文件与进程覆盖值。
 * [OUTPUT]: 核对主入口和独立服务的变量绑定、客户端密码与离线启动。
 * [POS]: 覆盖配置到客户端的路径。用本地连接池做校验，不访问外部服务。
 * [PROTOCOL]: Update this header on change, then check AGENTS.md
 */
package server

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/keanying/pda-open-engine/backend/common-open-engine/data"
)

func testConfigPath(t *testing.T, contents string) string {
	t.Helper()
	// 隔离开发者本机的环境和 .env。测试结束后恢复进程变量。
	for _, key := range []string{"DATA_BUSINESS", "APP_ENV", "MYSQL_ADDRESS", "MYSQL_USERNAME", "MYSQL_DATABASE",
		"MYSQL_PASSWORD", "PDA_MYSQL_PASSWORD", "REDIS_ADDRESS", "REDIS_PASSWORD", "PDA_REDIS_PASSWORD",
		"STARROCKS_ADDRESS", "KAFKA_BROKERS", "KAFKA_CLIENT_ID", "PDA_PDG_DLC_ENGINE", "PDA_PDQ_DLC_DATABASE",
		"PDA_PDG_OCEANUS_WORKSPACE_ID", "PDA_SSO_GATEWAY_KEY", "PDA_PDG_DLC_SECRET_KEY"} {
		t.Setenv(key, "")
		if err := os.Unsetenv(key); err != nil {
			t.Fatal(err)
		}
	}
	source, err := os.ReadFile("../../../config.yaml")
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	path := filepath.Join(dir, "config.yaml")
	if err := os.WriteFile(path, source, 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, ".env"), []byte(contents), 0600); err != nil {
		t.Fatal(err)
	}
	return path
}

func TestConfigEnvironment(t *testing.T) {
	path := testConfigPath(t, `APP_ENV=pre
MYSQL_DATABASE=sampledb
MYSQL_ADDRESS=localhost:3310
MYSQL_USERNAME=local
MYSQL_PASSWORD='test #1:$a=b'
STARROCKS_ADDRESS=localhost:9031
REDIS_ADDRESS=localhost:6380
REDIS_PASSWORD='test #2:$a=b'
KAFKA_BROKERS=localhost:9092, localhost:9093
PDA_PDG_DLC_ENGINE=demo
PDA_PDQ_DLC_DATABASE=report
PDA_PDG_OCEANUS_WORKSPACE_ID=demo-workspace
PDA_SSO_GATEWAY_KEY=test-gateway
PDA_PDG_DLC_SECRET_KEY=test-key
`)
	t.Setenv("MYSQL_USERNAME", "process")
	for _, id := range []string{"app", "pdd", "pdt", "pdg", "pdq", "pdk"} {
		_, cfg, err := load(path, "", id)
		if err != nil {
			t.Fatal(id, err)
		}
		d, e := cfg.Data, cfg.Execution
		if d.MySQL.Username != "process" || d.MySQL.Database != "sampledb" || d.MySQL.Address != "localhost:3310" ||
			d.StarRocks.Address != "localhost:9031" || d.Redis.Address != "localhost:6380" ||
			!slices.Equal(d.Kafka.Brokers, []string{"localhost:9092", "localhost:9093"}) {
			t.Fatal(id, "连接配置不匹配")
		}
		if e.PDG.Runtime != "pre" || e.PDG.DLC.Engine != "demo" || e.PDQ.DLC.Database != "report" ||
			e.PDG.Oceanus.Workspace != "demo-workspace" || e.PDG.DLC.Env.Get(e.PDG.DLC.SecretEnv) != "test-key" ||
			cfg.Identity.Env.Get(cfg.Identity.GatewayEnv) != "test-gateway" {
			t.Fatal(id, "执行器或身份配置没有使用所选变量文件")
		}
		clients, err := data.Open(d)
		if err != nil {
			t.Fatal(id, err)
		}
		if clients.Redis.Options().Password != "test #2:$a=b" {
			t.Error(id, "Redis 凭据解析错误")
		}
		if err := clients.Close(); err != nil {
			t.Fatal(err)
		}
	}
}

func TestMySQLPasswordAndOfflineConfig(t *testing.T) {
	path := testConfigPath(t, "MYSQL_PASSWORD=only-local\n")
	_, cfg, err := load(path, "../../../.env.example", "app")
	if err != nil {
		t.Fatal(err)
	}
	if clients, err := data.Open(cfg.Data); err == nil {
		clients.Close()
		t.Fatal("缺少 MySQL 密码时不应使用其他文件的值")
	} else if !strings.Contains(err.Error(), "MYSQL_PASSWORD") {
		t.Fatal("错误未提示密码变量名")
	}
	t.Setenv("DATA_BUSINESS", "sqlite")
	_, cfg, err = load(path, "../../../.env.example", "app")
	if err != nil {
		t.Fatal(err)
	}
	clients, err := data.Open(cfg.Data)
	if err != nil {
		t.Fatal("离线模式不应要求 MySQL 密码", err)
	}
	clients.Close()
}
