/**
 * [INPUT]: 独占租约的持有账号、会话、标签页和令牌，或上线单的锁定信息。
 * [OUTPUT]: Lease.HeldBy 校验账号、会话和令牌。上线锁不接受令牌。JSON 忽略会话和标签页标识。
 * [POS]: 工作区、调度和发布共用。接口层按调用者身份决定是否返回令牌。
 * [PROTOCOL]: Update this header on change, then check AGENTS.md
 */
package domain

type Lease struct {
	ID              string `json:"id"`
	Owner           string `json:"owner"`
	Name            string `json:"name"`
	Since           int64  `json:"since"`
	Expires         int64  `json:"expires"`
	ReleaseID       string `json:"releaseId,omitempty"`
	ReleaseStatus   string `json:"releaseStatus,omitempty"`
	Token           string `json:"token,omitempty"`
	Session, Client string `json:"-"`
}

func (v Lease) HeldBy(owner, session, token string) bool {
	return v.ReleaseID == "" && owner != "" && v.Owner == owner && v.Session == session && token != "" && v.Token == token
}
