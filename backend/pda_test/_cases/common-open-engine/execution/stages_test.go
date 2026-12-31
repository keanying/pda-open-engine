/**
 * [INPUT]: 分环境执行配置、运行端配置和本机变量。
 * [OUTPUT]: 验证非默认环境不继承云端凭据、环境单独绑定与作业去重。
 * [POS]: 配置层离线验证，不向云端发请求。
 * [PROTOCOL]: Update this header on change, then check AGENTS.md
 */
package execution

import (
	"testing"

	"pda-open-engine/backend/common-open-engine/config"
)

func TestStageExecutionIsolation(t *testing.T) {
	var c Config
	c.PDG.Environments = []string{"dev", "pre", "prod"}
	c.PDG.Runtime = "pre"
	c.PDG.Mode, c.PDQ.Mode = "dlc", "dlc"
	c.PDG.DLC.Engine, c.PDQ.DLC.Engine = "pre-batch", "pre-query"
	c.PDG.DLC.IDEnv = "PRE_ID"
	c.PDG.Oceanus = OceanusOptions{Enabled: true, Environment: "pre", Region: "r", Workspace: "w", Jobs: map[string]OceanusJob{"abc": {ID: "job"}}}
	var prod Stage
	prod.PDG.Mode = "dlc"
	prod.PDG.DLC = &Options{Engine: "${TEST_STAGE_ENGINE}", IDEnv: "PROD_ID"}
	prod.PDQ.Mode = "dlc"
	prod.PDQ.DLC = &Options{Database: "qa"}
	prod.PDG.Timezone = "UTC"
	c.Stages = map[string]Stage{"prod": prod}
	t.Setenv("TEST_STAGE_ENGINE", "live-batch")
	if err := c.BindStages(config.Environment{}); err != nil {
		t.Fatal(err)
	}
	dev := c.ForStage("dev")
	if dev.PDG.Oceanus.Enabled || dev.PDG.Mode != "preview" || dev.PDQ.Mode != "local" || dev.PDG.DLC.Engine != "" || dev.PDQ.DLC.Engine != "" || dev.PDG.DLC.IDEnv != "" {
		t.Fatal("开发继承了预发云端绑定")
	}
	live := c.ForStage("prod")
	if live.PDG.Timezone != "UTC" || live.PDG.DLC.Engine != "live-batch" || live.PDG.DLC.IDEnv != "PROD_ID" || live.PDQ.DLC.Database != "qa" || live.PDG.Oceanus.Enabled || !c.CloudEnabled() {
		t.Fatal("分环境覆盖未生效")
	}
	pre := c.ForStage("pre")
	if pre.PDG.DLC.Engine != "pre-batch" || pre.PDQ.DLC.Engine != "pre-query" || !pre.PDG.Oceanus.Enabled {
		t.Fatal("默认运行端配置变化")
	}
	job := pre.PDG.Oceanus
	job.Environment = "prod"
	prod.PDG.Oceanus = &job
	c.Stages["prod"] = prod
	if err := c.BindStages(config.Environment{}); err == nil {
		t.Fatal("同一作业不能绑定两个环境")
	}
	c.Stages = map[string]Stage{"prd": prod}
	if err := c.BindStages(config.Environment{}); err == nil {
		t.Fatal("未拒绝拼写错误的环境")
	}
}
