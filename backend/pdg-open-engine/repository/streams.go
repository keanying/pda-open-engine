/**
 * [INPUT]: 目标环境、任务、工作区版本和 Oceanus 回执。
 * [OUTPUT]: 在元数据事务中读取历史版本、写入作业回执与操作审计。
 * [POS]: 只保存平台已核验的作业操作。外部请求由接口层在事务外发送。
 * [PROTOCOL]: Update this header on change, then check AGENTS.md
 */
package repository

import (
	"database/sql"
	"encoding/json"
	"errors"

	"github.com/keanying/pda-open-engine/backend/common-open-engine/execution"
)

type StreamRecord struct {
	execution.Receipt
	Revision int    `json:"revision"`
	Action   string `json:"action"`
	Updated  int64  `json:"updated"`
}

func ReadStream(tx *sql.Tx, stage, k string) (StreamRecord, error) {
	var raw []byte
	var v StreamRecord
	err := tx.QueryRow("SELECT request FROM streams WHERE stage=? AND task=?", stage, k).Scan(&raw)
	if errors.Is(err, sql.ErrNoRows) {
		return v, nil
	}
	if err != nil {
		return v, err
	}
	return v, json.Unmarshal(raw, &v)
}

func WriteStream(tx *sql.Tx, stage, k, user string, v StreamRecord) error {
	raw, err := json.Marshal(v)
	if err != nil {
		return err
	}
	_, err = tx.Exec("INSERT OR REPLACE INTO streams(stage,task,job,revision,action,state,version,request,updated) VALUES(?,?,?,?,?,?,?,?,?)",
		stage, k, v.Job, v.Revision, v.Action, v.State, v.Version, raw, v.Updated)
	if err == nil {
		err = Audit(tx, user, stage, k, "oceanus."+v.Action, string(raw))
	}
	return err
}

func VersionBody(tx *sql.Tx, stage, space string, revision int) ([]byte, error) {
	var raw []byte
	err := tx.QueryRow("SELECT body FROM versions WHERE stage=? AND space=? AND revision=?", stage, space, revision).Scan(&raw)
	return raw, err
}
