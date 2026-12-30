/**
 * [INPUT]: 预发到生产的上线单、申请人、审批人和发布人。
 * [OUTPUT]: 验证环境、角色、状态与拒绝操作后的单据内容。验证上线锁在驳回与撤回时的变化。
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
	original := Ticket{EditScope: &EditScope{Workspace: "shop", IDs: []string{"daily"}}, Selection: Selection{Source: "pre", Target: "prod"}, Applicant: author.ID, Status: "pending"}
	approved := original
	if err := approved.Transition("approve", "prod", reviewer); err != nil || approved.Status != "approved" {
		t.Fatal(approved, err)
	}
	approved.Note("approve", "prod", "核对依赖", reviewer)
	rejected := original
	rejected.Status = "rejected"
	if !original.LocksDevelopment() || rejected.LocksDevelopment() || !approved.LocksDevelopment() {
		t.Fatal("只有待审批和待发布单应锁定开发内容")
	}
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
		{"withdraw", "pre", author, rejected, ""},
		{"withdraw", "pre", reviewer, rejected, ""},
		{"withdraw", "prod", author, rejected, ""},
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
		} else if order.LocksDevelopment() {
			t.Fatalf("上线锁状态与单据不一致 %+v", order)
		}
	}
}
