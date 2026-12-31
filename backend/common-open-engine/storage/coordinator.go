/**
 * [INPUT]: 平台连接、环境实例路由和主事务。独立环境库使用可脱离连接的 XA 分支。
 * [OUTPUT]: 公共库持久化提交决定，环境库保存回执。EnsureCommitted 在鉴权前补交未完成的分支。
 * [POS]: 一把按公共库区分的命名锁保护决策行。恢复只使用本平台持久化的编号。
 * [PROTOCOL]: Update this header on change, then check AGENTS.md
 */
package storage

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"database/sql"
	"database/sql/driver"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/go-sql-driver/mysql"
	"github.com/rs/zerolog/log"
)

type coordinator struct {
	*Database
	conn     *sql.Conn
	lock     string
	id       string
	branches map[string]*branch
}
type branch struct {
	conn  *sql.Conn
	xid   string
	ended bool
}

func newID() (string, error) {
	var b [16]byte
	_, err := rand.Read(b[:])
	return hex.EncodeToString(b[:]), err
}

func discard(c *sql.Conn) { _ = c.Raw(func(any) error { return driver.ErrBadConn }) }

func (db *Database) acquire(ctx context.Context) (*coordinator, error) {
	conn, err := db.Conn(ctx)
	if err != nil {
		return nil, err
	}
	sum := sha256.Sum256([]byte(strings.ToLower(db.Name())))
	lock := fmt.Sprintf("pda:xa:%x", sum[:24])
	var got int
	if err = conn.QueryRowContext(ctx, "SELECT GET_LOCK(?,30)", lock).Scan(&got); err != nil || got != 1 {
		if err != nil {
			discard(conn)
		} else {
			err = errors.New("等待跨实例事务超时")
		}
		conn.Close()
		return nil, err
	}
	return &coordinator{Database: db, conn: conn, lock: lock, branches: map[string]*branch{}}, nil
}

func (c *coordinator) closeBranches() {
	for _, b := range c.branches {
		_ = b.conn.Close()
	}
	clear(c.branches)
}

func (c *coordinator) close() {
	c.closeBranches()
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	var released int
	if err := c.conn.QueryRowContext(ctx, "SELECT RELEASE_LOCK(?)", c.lock).Scan(&released); err != nil || released != 1 {
		discard(c.conn)
	}
	_ = c.conn.Close()
}

func (c *coordinator) target(stage string) string {
	return c.routes.instances[stage] + "/" + c.routes.names[stage]
}

func (db *Database) startCoordinator(ctx context.Context) (*coordinator, error) {
	c, err := db.acquire(ctx)
	if err != nil {
		return nil, err
	}
	if err = c.recover(ctx); err != nil {
		c.close()
		return nil, err
	}
	c.id, err = newID()
	if err == nil {
		targets := map[string]string{}
		for stage := range db.routes.pools {
			targets[stage] = c.target(stage)
		}
		raw, _ := json.Marshal(targets)
		// 先写回滚意图。主事务未提交时，进程退出也能定位所有可能已准备的分支。
		_, err = c.conn.ExecContext(ctx, c.SQL("INSERT INTO pda.src_opr_pda_decision_f(decision_no,transaction_id,decision_code,branch_map) VALUES(1,?,'rollback',?)", ""), c.id, string(raw))
	}
	if err != nil {
		c.close()
		return nil, err
	}
	return c, nil
}

// 编号来自随机十六进制串，环境代码已通过固定列表校验。
func xid(id, stage string) string { return "'pda_" + id + "_" + stage + "'" }

func (c *coordinator) enlist(ctx context.Context, d Dialect) (executor, error) {
	if b := c.branches[d.stage]; b != nil {
		return b.conn, nil
	}
	conn, err := d.pool().Conn(ctx)
	if err != nil {
		return nil, err
	}
	b := &branch{conn: conn, xid: xid(c.id, d.stage)}
	if _, err = conn.ExecContext(ctx, "SET TRANSACTION ISOLATION LEVEL READ COMMITTED"); err == nil {
		_, err = conn.ExecContext(ctx, "XA START "+b.xid)
	}
	if err != nil {
		discard(conn)
		conn.Close()
		return nil, fmt.Errorf("开启 %s 分支: %w", d.stage, err)
	}
	c.branches[d.stage] = b
	return conn, nil
}

func (c *coordinator) prepare(ctx context.Context, root *sql.Tx) error {
	targets := map[string]string{}
	for stage, b := range c.branches {
		d, _ := c.ForStage(stage)
		res, err := b.conn.ExecContext(ctx, d.SQL("UPDATE pda.src_opr_pda_binding_f SET last_transaction=? WHERE binding_no=1 AND stage_code=? AND platform_name=? AND binding_id=?", ""), c.id, stage, c.Name(), c.routes.bindings[stage])
		if err != nil {
			return err
		}
		if n, err := res.RowsAffected(); err != nil || n != 1 {
			return fmt.Errorf("%s 缺少事务回执绑定", stage)
		}
		if _, err = b.conn.ExecContext(ctx, "XA END "+b.xid); err != nil {
			return err
		}
		b.ended = true
		if _, err = b.conn.ExecContext(ctx, "XA PREPARE "+b.xid); err != nil {
			return err
		}
		targets[stage] = c.target(stage)
	}
	raw, _ := json.Marshal(targets)
	res, err := root.ExecContext(ctx, c.SQL("UPDATE pda.src_opr_pda_decision_f SET decision_code='commit',branch_map=? WHERE decision_no=1 AND transaction_id=?", ""), string(raw), c.id)
	if err != nil {
		return err
	}
	if n, err := res.RowsAffected(); err != nil || n != 1 {
		return errors.New("跨实例事务决策丢失")
	}
	return nil
}

func (c *coordinator) finish(ctx context.Context, root *sql.Tx, commit bool) error {
	var cause error
	if commit {
		cause = c.prepare(ctx, root)
	}
	finish, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	if !commit || cause != nil {
		err := root.Rollback()
		for stage, b := range c.branches {
			if !b.ended {
				if _, e := b.conn.ExecContext(finish, "XA END "+b.xid); e != nil {
					discard(b.conn)
					err = errors.Join(err, e)
					continue
				}
			}
			if _, e := b.conn.ExecContext(finish, "XA ROLLBACK "+b.xid); e != nil {
				discard(b.conn)
				err = errors.Join(err, fmt.Errorf("回滚 %s 分支: %w", stage, e))
			}
		}
		if err == nil {
			err = c.forget(finish)
		}
		return errors.Join(cause, err)
	}
	// 提交应答丢失时不能推断失败。保留决策，由下一位持锁者读取已提交状态。
	if err := root.Commit(); err != nil {
		return fmt.Errorf("公共库提交结果待核对，事务 %s: %w", c.id, err)
	}
	for stage, b := range c.branches {
		if _, err := b.conn.ExecContext(finish, "XA COMMIT "+b.xid); err != nil {
			// 连接中断时先归还所有已脱离的分支，再用新连接按回执补交。
			c.closeBranches()
			retry, cancel := context.WithTimeout(context.Background(), 10*time.Second)
			defer cancel()
			if retryErr := c.recover(retry); retryErr != nil {
				return fmt.Errorf("公共库已提交，%s 分支待恢复，事务 %s: %w", stage, c.id, errors.Join(err, retryErr))
			}
			return nil
		}
	}
	if err := c.forget(finish); err != nil {
		log.Warn().Err(err).Str("transaction", c.id).Msg("跨实例事务已提交，待清理决策")
	}
	return nil
}

func (c *coordinator) forget(ctx context.Context) error {
	_, err := c.conn.ExecContext(ctx, c.SQL("DELETE FROM pda.src_opr_pda_decision_f WHERE decision_no=1 AND transaction_id=?", ""), c.id)
	return err
}

// 公共库已提交、环境库还未确认时，不能用旧授权响应新的业务请求。
// 正常写入在准备阶段仍为 rollback。此时无需等锁，可以使用已提交的数据。
func (db *Database) EnsureCommitted(ctx context.Context) error {
	if db.routes == nil || len(db.routes.pools) == 0 {
		return nil
	}
	return db.Root().resolveDecision(ctx, "commit", true)
}

func (db *Database) resolveDecision(ctx context.Context, filter string, allow bool) error {
	var pending bool
	q := db.SQL("SELECT EXISTS(SELECT 1 FROM pda.src_opr_pda_decision_f WHERE ?='' OR decision_code=?)", "")
	if err := db.QueryRowContext(ctx, q, filter, filter).Scan(&pending); err != nil {
		return err
	}
	if !pending {
		return nil
	}
	if !allow {
		return errors.New("存在进行中或待恢复的跨实例事务，请稍后重试或启动原配置恢复")
	}
	c, err := db.acquire(ctx)
	if err != nil {
		return err
	}
	defer c.close()
	return c.recover(ctx)
}

func (c *coordinator) recover(ctx context.Context) error {
	var code string
	var raw []byte
	err := c.conn.QueryRowContext(ctx, c.SQL("SELECT transaction_id,decision_code,branch_map FROM pda.src_opr_pda_decision_f WHERE decision_no=1", "")).Scan(&c.id, &code, &raw)
	if errors.Is(err, sql.ErrNoRows) {
		return nil
	}
	if err != nil {
		return err
	}
	var targets map[string]string
	if _, err = hex.DecodeString(c.id); err != nil || len(c.id) != 32 || json.Unmarshal(raw, &targets) != nil || targets == nil || (code != "commit" && code != "rollback") {
		return errors.New("跨实例事务决策无效")
	}
	for stage, target := range targets {
		if c.routes.pools[stage] == nil || c.target(stage) != target {
			return fmt.Errorf("待恢复的 %s 实例或库名发生变化，请使用原配置恢复", stage)
		}
	}
	for stage := range targets {
		dst, _ := c.In(stage)
		_, err = dst.ExecContext(ctx, "XA "+strings.ToUpper(code)+" "+xid(c.id, stage))
		var mysqlErr *mysql.MySQLError
		if err != nil && (!errors.As(err, &mysqlErr) || mysqlErr.Number != 1397) {
			return fmt.Errorf("恢复 %s 分支: %w", stage, err)
		}
		// XAER_NOTA 也可能来自已完成的分支。必须核对业务库回执才可清理提交决定。
		if code == "commit" {
			var receipt string
			if err = dst.QueryRowContext(ctx, dst.SQL("SELECT last_transaction FROM pda.src_opr_pda_binding_f WHERE binding_no=1 AND stage_code=?", ""), stage).Scan(&receipt); err != nil || receipt != c.id {
				return fmt.Errorf("%s 缺少事务 %s 提交回执，停止恢复", stage, c.id)
			}
		}
	}
	log.Info().Str("transaction", c.id).Str("decision", code).Msg("已恢复跨实例事务")
	return c.forget(ctx)
}
