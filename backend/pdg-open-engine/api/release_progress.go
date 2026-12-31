/**
 * [INPUT]: 统一登录按单据目标环境的授权提供审批人、全局发布人和可发布本人单据的开发账号。Ticket.Transition 判定当前经办资格。
 * [OUTPUT]: 为单据附上上线锁状态和目标环境的可处理人。发布人包含具备目标权限的提交人。驳回、撤回或发布成功解除锁定。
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
	submitters            map[string]auth.Member
}

func people(r *http.Request, target string) releasePeople {
	roster := releasePeople{
		reviewers:  auth.StageMembers(r, target, "approveRelease"),
		publishers: auth.StageMembers(r, target, "publish"),
		submitters: make(map[string]auth.Member),
	}
	for _, u := range auth.StageMembers(r, target, "publishOwn") {
		roster.submitters[u.ID] = u
	}
	return roster
}

func (p releasePeople) view(t release.Ticket) ticketView {
	out := ticketView{Ticket: t, Handlers: []auth.Member{}, DevelopmentLocked: t.LocksDevelopment()}
	// 名单按当前授权生成。逐单核对提交人，不能把其他开发账号列为发布人。
	add := func(action string, person auth.Member, who release.Actor) {
		who.ID = person.ID
		copy := t
		if copy.Transition(action, t.Target, who) == nil {
			out.Handlers = append(out.Handlers, person)
		}
	}
	switch t.Status {
	case "pending":
		for _, user := range p.reviewers {
			add("approve", user, release.Actor{Reviewer: true})
		}
	case "approved":
		submitter, own := p.submitters[t.Applicant]
		if own {
			add("deploy", submitter, release.Actor{PublishOwn: true})
		}
		for _, user := range p.publishers {
			if !own || user.ID != t.Applicant {
				add("deploy", user, release.Actor{Publisher: true})
			}
		}
	}
	return out
}
