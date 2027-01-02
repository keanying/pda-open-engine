/**
 * [INPUT]: 来源工作区的锁定范围与运行时区、单据状态、源与目标环境和服务端授权的操作人。
 * [OUTPUT]: Ticket.Transition 禁止自审。发布时核对本人或全局资格、目标环境和审批事件。LocksDevelopment 决定上线锁的起止。旧单在审批通过时另存补验凭据。
 * [POS]: 领域规则不写数据库。接口层把授权失败和状态冲突映射为独立响应。
 * [PROTOCOL]: Update this header on change, then check AGENTS.md
 */
package release

import (
	"errors"
	"time"
)

type Event struct {
	Action  string `json:"action"`
	Stage   string `json:"stage"`
	User    string `json:"user"`
	Name    string `json:"name"`
	Time    int64  `json:"time"`
	Comment string `json:"comment"`
}

type Ticket struct {
	Selection
	ID                 string        `json:"id"`
	Applicant          string        `json:"applicant"`
	Name               string        `json:"name"`
	Created            int64         `json:"created"`
	Timezone           string        `json:"timezone,omitempty"`
	Status             string        `json:"status"`
	Changed            int           `json:"changed"`
	Events             []Event       `json:"events"`
	EditScope          *EditScope    `json:"editScope,omitempty"`
	ReviewVerification *Verification `json:"reviewVerification,omitempty"`
}

type Actor struct {
	ID, Name                        string
	Reviewer, Publisher, PublishOwn bool
}

type Denied string

func (e Denied) Error() string { return string(e) }

var ErrAction = errors.New("未知的上线单操作")

func (t *Ticket) Note(action, stage, comment string, who Actor) {
	t.Events = append(t.Events, Event{Action: action, Stage: stage, User: who.ID, Name: who.Name, Time: time.Now().UnixMilli(), Comment: comment})
}

// 只有待审批和待发布的单据占用上线锁。审批驳回即结束，不需要再撤回。
func (t Ticket) LocksDevelopment() bool {
	return t.Status == "pending" || t.Status == "approved"
}

// Transition 只更新事务内存中的副本。环境版本、程序包和依赖通过校验后再持久化。
func (t *Ticket) Transition(action, stage string, who Actor) error {
	switch action {
	case "withdraw":
		if stage != t.Source || who.ID != t.Applicant {
			return Denied("仅提交人能在源环境撤回")
		}
		if !t.LocksDevelopment() {
			return errors.New("该单已结束")
		}
		t.Status = "withdrawn"
	case "approve", "reject":
		if stage != t.Target || !who.Reviewer || who.ID == t.Applicant {
			return Denied("请由其他审批人在目标环境审核")
		}
		if t.Status != "pending" {
			return errors.New("该单已处理")
		}
		t.Status = "approved"
		if action == "reject" {
			t.Status = "rejected"
		}
	case "deploy":
		if stage != t.Target || who.ID == "" || !(who.Publisher || who.PublishOwn && who.ID == t.Applicant) {
			return Denied("请由提交本单的开发人员或有发布权限的管理员在目标环境上线")
		}
		if t.Status != "approved" {
			return errors.New("仅审批通过的上线单可发布一次")
		}
		if len(t.Events) == 0 {
			return errors.New("上线单缺少审批记录")
		}
		approval := t.Events[len(t.Events)-1]
		if approval.Action != "approve" || approval.Stage != t.Target || approval.User == "" || approval.User == t.Applicant {
			return errors.New("上线单缺少目标环境的有效审批记录")
		}
		t.Status = "deployed"
	default:
		return ErrAction
	}

	return nil
}
