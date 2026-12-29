/**
 * [INPUT]: 预发到生产的上线单、申请人、审批人和发布人。
 * [OUTPUT]: 验证环境、角色、状态与拒绝操作后的单据内容。
 * [POS]: 在内存中校验发布规则，不依赖数据库或会话。
 * [PROTOCOL]: Update this header on change, then check AGENTS.md
 */
package release

import (
	"reflect"
	"testing"
)

func TestTicketTransitions(t *testing.T) {
	author := Actor{ID: "author", Reviewer: true, Publisher: true}
	reviewer := Actor{ID: "reviewer", Reviewer: true, Publisher: true}
	publisher := Actor{ID: "publisher", Publisher: true}
	original := Ticket{Selection: Selection{Source: "pre", Target: "prod"}, Applicant: author.ID, Status: "pending"}
	approved := original
	if err := approved.Transition("approve", "prod", reviewer); err != nil || approved.Status != "approved" {
		t.Fatal(approved, err)
	}
	approved.Note("approve", "prod", "核对依赖", reviewer)
	for _, tc := range []struct {
		action, stage string
		actor         Actor
		order         Ticket
		status        string
	}{
		{"approve", "pre", reviewer, original, ""},
		{"approve", "prod", author, original, ""},
		{"approve", "prod", publisher, original, ""},
		{"withdraw", "pre", reviewer, original, ""},
		{"withdraw", "pre", author, approved, "withdrawn"},
		{"reject", "prod", reviewer, original, "rejected"},
		{"reject", "prod", reviewer, approved, ""},
		{"deploy", "prod", publisher, original, ""},
		{"deploy", "pre", publisher, approved, ""},
		{"deploy", "prod", reviewer, approved, ""},
		{"deploy", "prod", author, approved, ""},
		{"deploy", "prod", publisher, approved, "deployed"},
		{"unknown", "prod", publisher, approved, ""},
	} {
		order := tc.order
		err := order.Transition(tc.action, tc.stage, tc.actor)
		if tc.status == "" {
			if err == nil || !reflect.DeepEqual(tc.order, order) {
				t.Fatalf("不允许的变更影响了单据 %+v", tc)
			}
		} else if err != nil || order.Status != tc.status {
			t.Fatalf("变更失败 %+v %v", tc, err)
		}
	}
}
