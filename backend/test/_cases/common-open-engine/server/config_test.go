/**
 * [INPUT]: 根配置副本、临时变量文件与进程覆盖值。
 * [OUTPUT]: 核对主入口和独立服务的变量绑定、运行环境、独立实例与库名、Redis 库、调度开关、客户端密码、StarRocks 分环境凭据与连接池、离线启动。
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

	"pda-open-engine/backend/common-open-engine/data"
)

func testConfigPath(t *testing.T, contents string) string {
	t.Helper()
	// 隔离开发者本机的环境和 .env。测试结束后恢复进程变量。
	for _, key := range []string{"PDA_PDG_SCHEDULER_SCOPE", "PDA_PDG_SCHEDULER_DEV", "PDA_PDG_SCHEDULER_PRE", "PDA_PDG_SCHEDULER_PROD",
		"REDIS_DB_DEV", "REDIS_DB_PRE", "REDIS_DB_PROD", "DATA_BUSINESS", "APP_ENV", "MYSQL_ADDRESS", "MYSQL_USERNAME", "MYSQL_DATABASE",
		"MYSQL_DATABASE_DEV", "MYSQL_DATABASE_PRE", "MYSQL_DATABASE_PROD",
		"MYSQL_ADDRESS_DEV", "MYSQL_ADDRESS_PRE", "MYSQL_ADDRESS_PROD",
		"MYSQL_USERNAME_DEV", "MYSQL_USERNAME_PRE", "MYSQL_USERNAME_PROD",
		"MYSQL_PASSWORD_DEV", "MYSQL_PASSWORD_PRE", "MYSQL_PASSWORD_PROD",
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
MYSQL_DATABASE_DEV=shop_dev
MYSQL_DATABASE_PRE=shop_pre
MYSQL_DATABASE_PROD=shop_prod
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
		if cfg.Identity.Runtime != "pre" || !slices.Equal(cfg.Identity.Stages, []string{"dev", "pre", "prod"}) ||
			cfg.Environments.Databases["dev"] != "shop_dev" || cfg.Environments.Databases["pre"] != "shop_pre" || cfg.Environments.Databases["prod"] != "shop_prod" {
			t.Fatal(id, "全站环境与身份服务不一致")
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

func TestEnvironmentProfile(t *testing.T) {
	path := testConfigPath(t, "MYSQL_DATABASE=data_root\nMYSQL_DATABASE_DEV=invalid.name\nMYSQL_DATABASE_PRE=data_uat\nMYSQL_DATABASE_PROD=data_online\n")
	original, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	loadStages := func(stages string) (config, error) {
		t.Helper()
		yaml := strings.Replace(string(original), "enabled: [dev, pre, prod]", "enabled: "+stages, 1)
		if err := os.WriteFile(path, []byte(yaml), 0600); err != nil {
			t.Fatal(err)
		}
		_, cfg, err := load(path, "", "app")
		return cfg, err
	}
	cfg, err := loadStages("[pre, prod]")
	if err != nil || cfg.Identity.Runtime != "pre" || len(cfg.Environments.Databases) != 2 || cfg.Environments.Databases["dev"] != "" || cfg.Execution.PDG.Environments[0] != "pre" {
		t.Fatalf("停用开发后仅使用预发、生产两库，%v", err)
	}
	for _, stages := range []string{"[]", "[dev]", "[unknown]", "[prod]", "[pre,pre]", "[pre,dev]"} {
		if _, err = loadStages(stages); err == nil {
			t.Fatalf("未拒绝无效环境或库名 %s", stages)
		}
	}
	for _, bad := range []string{"DATA_ROOT", "data_online", "mysql", "information_schema", "data.invalid", strings.Repeat("d", 65)} {
		t.Setenv("MYSQL_DATABASE_PRE", bad)
		if _, err = loadStages("[pre, prod]"); err == nil {
			t.Fatalf("未拦截无效环境库 %q", bad)
		}
	}
	t.Setenv("MYSQL_DATABASE_PRE", "data_uat")
	t.Setenv("APP_ENV", "dev")
	if _, err = loadStages("[pre, prod]"); err == nil {
		t.Fatal("不可启用已关闭的运行环境")
	}
}

func TestIndependentMySQLConnections(t *testing.T) {
	path := testConfigPath(t, "MYSQL_PASSWORD=public-test\nMYSQL_DATABASE_DEV=business\nMYSQL_DATABASE_PROD=business\nMYSQL_ADDRESS_DEV=127.0.0.1:13306\nMYSQL_USERNAME_DEV=d\nMYSQL_PASSWORD_DEV=dev-test\nMYSQL_ADDRESS_PROD=127.0.0.1:23306\nMYSQL_USERNAME_PROD=p\nMYSQL_PASSWORD_PROD=prod-test\n")
	_, cfg, err := load(path, "", "app")
	if err != nil {
		t.Fatal(err)
	}
	stages := cfg.Data.Stages
	if len(stages) != 2 || stages["dev"].Username != "d" || stages["prod"].Address != "127.0.0.1:23306" || stages["dev"].Database != "business" || stages["prod"].Database != "business" {
		t.Fatal("连接映射有误")
	}
	clients, err := data.Open(cfg.Data)
	if err != nil {
		t.Fatal(err)
	}
	defer clients.Close()
	if clients.Stages["pre"] != nil || clients.Stages["prod"] == clients.Stages["dev"] || clients.MySQL == clients.Stages["prod"] {
		t.Fatal("连接池未隔离")
	}
	for _, key := range []string{"MYSQL_ADDRESS_DEV", "MYSQL_USERNAME_DEV", "MYSQL_PASSWORD_DEV"} {
		t.Run(key, func(t *testing.T) {
			t.Setenv(key, "")
			if _, _, err := load(path, "", "app"); err == nil || strings.Contains(err.Error(), "dev-test") {
				t.Fatal("独立连接缺项或错误泄密")
			}
		})
	}
	t.Setenv("MYSQL_ADDRESS_DEV", "127.0.0.1:23306")
	if _, _, err = load(path, "", "app"); err == nil {
		t.Fatal("同地址重复库名")
	}
	t.Setenv("MYSQL_ADDRESS_DEV", "invalid")
	if _, _, err = load(path, "", "app"); err == nil || !strings.HasPrefix(err.Error(), "environments.connections.dev.address") {
		t.Fatal("无效的实例地址应提示准确的 YAML 路径", err)
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if err = os.WriteFile(path, []byte(strings.Replace(string(raw), "enabled: [dev, pre, prod]", "enabled: [pre, prod]", 1)), 0600); err != nil {
		t.Fatal(err)
	}
	_, cfg, err = load(path, "", "app")
	if err != nil || len(cfg.Data.Stages) != 1 {
		t.Fatal("停用环境不应初始化连接", err)
	}
}

func TestIndependentStageSettings(t *testing.T) {
	path := testConfigPath(t, "APP_ENV=pre\nDATA_BUSINESS=sqlite\nPDA_PDG_SCHEDULER_PRE=false\nREDIS_DB_DEV=7\nREDIS_DB_PRE=9\nREDIS_DB_PROD=11\n")
	_, cfg, err := load(path, "", "app")
	if err != nil {
		t.Fatal(err)
	}
	for stage, enabled := range map[string]bool{"dev": true, "pre": false, "prod": true} {
		if cfg.Execution.ForStage(stage).PDG.Scheduler != enabled {
			t.Fatalf("调度开关未隔离 %s", stage)
		}
	}
	clients, err := data.Open(cfg.Data)
	if err != nil {
		t.Fatal(err)
	}
	defer clients.Close()
	if clients.Redis.Options().DB != 0 || len(clients.RedisStages) != 3 || clients.RedisStages["unknown"] != nil {
		t.Fatal("公共缓存库与环境映射不正确")
	}
	for stage, db := range map[string]int{"dev": 7, "pre": 9, "prod": 11} {
		cache := clients.RedisStages[stage]
		if cache == nil || cache.Options().DB != db || cache == clients.Redis {
			t.Errorf("环境 %s 未独立选库", stage)
		}
	}
	t.Setenv("PDA_PDG_SCHEDULER_SCOPE", "runtime")
	t.Setenv("PDA_PDG_SCHEDULER_PRE", "true")
	_, cfg, err = load(path, "", "pdg")
	if err != nil {
		t.Fatal(err)
	}
	for _, stage := range cfg.Identity.Stages {
		if cfg.Execution.ForStage(stage).PDG.Scheduler != (stage == "pre") {
			t.Fatal("分进程调度范围错误", stage)
		}
	}
	cfg.Execution.PDG.Scheduler = false
	if cfg.Execution.ForStage("pre").PDG.Scheduler {
		t.Fatal("总开关不能被环境开关绕开")
	}
	for key, values := range map[string][]string{"PDA_PDG_SCHEDULER_SCOPE": {"other"}, "PDA_PDG_SCHEDULER_PROD": {"ture"}, "REDIS_DB_DEV": {"0", "-1", "pre", "9", "11", "1.5"}} {
		for _, v := range values {
			t.Run(key+"_"+v, func(t *testing.T) {
				t.Setenv(key, v)
				if _, _, err := load(path, "", "pdg"); err == nil {
					t.Errorf("未拒绝 %s 的无效值", key)
				}
			})
		}
	}
}

func TestDisabledStageNeedsNoRedisOrScheduler(t *testing.T) {
	path := testConfigPath(t, "DATA_BUSINESS=sqlite\nREDIS_DB_DEV=bad\nPDA_PDG_SCHEDULER_DEV=bad\n")
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	body := strings.Replace(string(raw), "enabled: [dev, pre, prod]", "enabled: [pre, prod]", 1)
	if err = os.WriteFile(path, []byte(body), 0600); err != nil {
		t.Fatal(err)
	}
	_, cfg, err := load(path, "", "pdg")
	if err != nil || len(cfg.Data.Redis.Stages) != 2 || cfg.Data.Redis.Stages["pre"] != 2 || cfg.Data.Redis.Stages["prod"] != 3 || !cfg.Execution.ForStage("prod").PDG.Scheduler {
		t.Fatal("停用环境不应影响其他环境", err)
	}
}

func TestStageWarehouseAccounts(t *testing.T) {
	t.Setenv("STARROCKS_USERNAME", "pda")
	path := testConfigPath(t, "MYSQL_PASSWORD=local-test\nSR_PRE=pre-test\nSR_PROD=prod-test\n")
	src, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	read := func(pre, prod string) (config, error) {
		t.Helper()
		mapping := "metrics:\n  dev: {database: sr_dev}\n  pre: {database: sr_pre" + pre + "}\n  prod: {database: sr_prod" + prod + "}"
		if err := os.WriteFile(path, []byte(strings.Replace(string(src), "metrics: {}", mapping, 1)), 0600); err != nil {
			t.Fatal(err)
		}
		_, cfg, err := load(path, "", "app")
		return cfg, err
	}
	pre := ", username: pre_reader, password: '${SR_PRE}'"
	prod := ", username: prod_reader, password: '${SR_PROD}'"
	for _, bad := range []string{", username: pre_reader", ", password: '${SR_PRE}'", ", username: pre_reader, password: literal", ", username: pda, password: '${SR_PRE}'", ", username: PROD_READER, password: '${SR_PRE}'", ", username: pre_reader, password: '${SR_MISSING_TEST:-}'"} {
		if _, err := read(bad, prod); err == nil || !strings.Contains(err.Error(), "metrics.") {
			t.Fatal("接受了无效的环境账号", err)
		}
	}
	cfg, err := read(pre, prod)
	if err != nil {
		t.Fatal(err)
	}
	clients, err := data.Open(cfg.Data)
	if err != nil {
		t.Fatal(err)
	}
	defer clients.Close()
	dev, stage, live := clients.Warehouse("dev"), clients.Warehouse("pre"), clients.Warehouse("prod")
	if dev != clients.StarRocks || stage == dev || live == dev || stage == live || stage == nil || live == nil {
		t.Fatal("环境未绑定独立分析连接")
	}
	legacy, err := read("", "")
	if err != nil || len(legacy.Data.Warehouses) != 0 {
		t.Fatal("仅配置库名时应保留原连接", err)
	}
}

func TestPDQRequiresStarRocksByStage(t *testing.T) {
	path := testConfigPath(t, "APP_ENV=dev\nMYSQL_PASSWORD=local-test\n")
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	config := strings.Replace(string(raw), "mode: local", "mode: starrocks", 1)
	write := func(s string) {
		t.Helper()
		if err := os.WriteFile(path, []byte(s), 0600); err != nil {
			t.Fatal(err)
		}
	}
	write(config)
	if _, _, err := load(path, "", "app"); err == nil || !strings.Contains(err.Error(), "metrics.dev.database") {
		t.Fatal(err)
	}
	write(strings.Replace(config, "metrics: {}", "metrics: {dev: {database: sr_dev}}", 1))
	_, cfg, err := load(path, "", "app")
	if err != nil || cfg.Execution.ForStage("dev").PDQ.Mode != "starrocks" || cfg.Execution.ForStage("prod").PDQ.Mode != "local" {
		t.Fatal("环境隔离失败", err)
	}
	t.Setenv("DATA_BUSINESS", "sqlite")
	if _, _, err := load(path, "", "pdq"); err == nil || !strings.Contains(err.Error(), "MySQL") {
		t.Fatal("离线模式不能切换真实库", err)
	}
}
