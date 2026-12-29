/**
 * [INPUT]: 源为空、目标独有一项任务的两个工作区。
 * [OUTPUT]: 核对保留项、表标识和按需返回的对比内容。
 * [POS]: 保证只读对比不把目标独有项算作删除或新增。
 * [PROTOCOL]: Update this header on change, then check AGENTS.md
 */
package release

import (
	"encoding/json"
	"testing"

	"github.com/keanying/pda-open-engine/backend/pdg-open-engine/domain"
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
