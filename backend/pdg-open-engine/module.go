/**
 * [INPUT]: 公共服务契约和 api.Workspace。
 * [OUTPUT]: Service 声明 PDG 的环境、业务库、旧文件导入开关、路由与运行生命周期及指标刷新回调。
 * [POS]: 主入口与独立入口复用同一组回调。
 * [PROTOCOL]: Update this header on change, then check AGENTS.md
 */
package pdg

import (
	common "pda-open-engine/backend/common-open-engine"
	"pda-open-engine/backend/pdg-open-engine/api"
)

func Service() common.Service {
	s := &api.Workspace{}
	return common.Service{BindMetrics: func(tick common.MetricTick) { s.MetricTick = tick }, ID: "pdg", Name: "数据开发", Configure: s.Configure, OpenStorage: s.OpenWithStore, Register: s.Register, Start: s.Start, Wait: s.Wait}
}
