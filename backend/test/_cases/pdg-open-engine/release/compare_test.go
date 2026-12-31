/**
 * [INPUT]: 两个工作区、关联对象、不同环境的调度和基线。
 * [OUTPUT]: 核对保留项、表标识和配置合并、不同来源基线的标识冲突、运行历史与告警隔离。
 * [POS]: 保证只读对比不把目标独有项算作删除或新增。
 * [PROTOCOL]: Update this header on change, then check AGENTS.md
 */
package release

import (
	"encoding/json"
	"testing"

	"pda-open-engine/backend/pdg-open-engine/domain"
)

func TestCompareDestinationOnly(t *testing.T) {
	source := domain.Project{Workspace: json.RawMessage(`{"folders":[{"id":"root"}]}`)}
	target := domain.Project{Workspace: json.RawMessage(`{"folders":[{"id":"root"}],"tasks":[{"id":"old","name":"旧任务","table":"dwd_order","code":"select 1"}]}`)}
	index, err := Compare(source, target, "", "")
	if err != nil || len(index.Items) != 1 || index.Changed != 0 {
		t.Fatal("目标独有对象不计入发布变更", err)
	}
	row := index.Items[0]
	if row.Status != "retained" || row.Table != "dwd_order" || row.Before != nil || row.After != nil {
		t.Fatal("目标独有对象摘要有误", row)
	}
	detail, err := Compare(source, target, "task", "old")
	if err != nil || len(detail.Items) != 1 || detail.Items[0].Before == nil || detail.Items[0].After != nil {
		t.Fatal("缺失源对象时应保留空白", err)
	}
}

func TestApplySelectedSettings(t *testing.T) {
	src := domain.Project{Ops: json.RawMessage(`{"schedules":[{"id":"s","target":"t","name":"调度","cron":"0 8 * * *","retries":3,"enabled":false,"updatedAt":"from"},{"id":"other","target":"excluded"}],"baselines":[{"id":"b","target":"f","time":"08:15","ack":"from"},{"id":"retained","target":"excluded"},{"id":"legacy"}],"instances":[{"id":"dev"}]}`)}
	dst := domain.Project{Ops: json.RawMessage(`{"schedules":[{"id":"s","target":"t","name":"调度","cron":"0 7 * * *"}],"baselines":[{"id":"b","target":"f","time":"08:15","ack":"to"}],"instances":[]}`)}
	b := newBundle(src, dst)
	selected := func(id string) bool { return id == "f" || id == "t" }
	if err := b.includeSettings(src, dst, selected); err != nil {
		t.Fatal(err)
	}
	if len(b.Manifest.Items) != 2 || b.Manifest.Changed != 1 {
		t.Fatal("选区、更新时间或告警确认影响了配置判定", b.Manifest)
	}
	current := json.RawMessage(`{"schedules":[{"id":"local","target":"x"},{"id":"s","target":"t","name":"调度","cron":"0 7 * * *","updatedAt":"to"}],"baselines":[{"id":"b","target":"f","time":"08:15","ack":"new-confirmation"}],"instances":[{"id":"pre"}],"zone":"local"}`)
	got, changed, err := b.ApplyOperations(current)
	want := json.RawMessage(`{"schedules":[{"id":"local","target":"x"},{"id":"s","target":"t","name":"调度","cron":"0 8 * * *","retries":3,"enabled":false}],"baselines":[{"id":"b","target":"f","time":"08:15","ack":"new-confirmation"}],"instances":[{"id":"pre"}],"zone":"local"}`)
	if err != nil || !changed || !domain.SameJSON(got, want) {
		t.Fatalf("调度、目标新增规则、告警或实例合并错误 %v %s", err, got)
	}
	if _, _, err := b.ApplyOperations(got); err == nil {
		t.Fatal("不允许重复应用过期清单")
	}
	rebound := domain.Project{Ops: json.RawMessage(`{"schedules":[{"id":"s","target":"excluded"}],"baselines":[],"instances":[]}`)}
	if err := b.includeSettings(src, rebound, selected); err == nil {
		t.Fatal("不允许覆盖选区外的同标识调度")
	}
}

func TestRejectBaselineCollision(t *testing.T) {
	src := domain.Project{Ops: json.RawMessage(`{"baselines":[{"id":"one","name":"基线","target":"t","originStage":"dev"}]}`)}
	dst := domain.Project{Ops: json.RawMessage(`{"baselines":[{"id":"one","name":"本地","target":"t","originStage":"pre"}]}`)}
	var b Bundle
	if err := b.includeSettings(src, dst, func(string) bool { return true }); err == nil {
		t.Fatal("目标自建基线被覆盖")
	}
}
