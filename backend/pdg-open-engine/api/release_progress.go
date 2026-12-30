/**
 * [INPUT]: 统一登录按功能授权提供审批人与发布人名单。Ticket.Transition 判定当前经办资格。
 * [OUTPUT]: 为单据附上当前上线锁状态和可处理人。审批驳回、撤回或发布成功即解除该单的锁定标识。
 * [POS]: 列表、详情和操作回执共用。候选人按当前角色重算，实际经办人取冻结事件。
 * [PROTOCOL]: Update this header on change, then check AGENTS.md
 */
package api

import (
	"net/http"

	"pda-open-engine/backend/common-open-engine/auth"
	"pda-open-engine/backend/pdg-open-engine/release"
)

type ticketView struct {
	release.Ticket
	Handlers          []auth.Member `json:"handlers"`
	DevelopmentLocked bool          `json:"developmentLocked"`
}

type releasePeople struct {
	reviewers, publishers []auth.Member
}

func people(r *http.Request) releasePeople {
	return releasePeople{auth.RoleMembers(r, "approveRelease"), auth.RoleMembers(r, "publish")}
}

func (p releasePeople) view(t release.Ticket) ticketView {
	out := ticketView{Ticket: t, Handlers: []auth.Member{}, DevelopmentLocked: t.LocksDevelopment()}
	var action string
	var candidates []auth.Member
	switch t.Status {
	case "pending":
		action, candidates = "approve", p.reviewers
	case "approved":
		action, candidates = "deploy", p.publishers
	default:
		return out
	}
	for _, person := range candidates {
		// 在副本上复用审批规则，保证展示的人确实能处理此单。
		copy := t
		who := release.Actor{ID: person.ID, Name: person.Name, Reviewer: action == "approve", Publisher: action == "deploy"}
		if copy.Transition(action, t.Target, who) == nil {
			out.Handlers = append(out.Handlers, person)
		}
	}
	return out
}
