/**
 * [INPUT]: 已计算的全量结果、批次标识、环境来源和当前授权范围。
 * [OUTPUT]: 写入分片后按序回读并逐字节核对。消费时先核验范围，按序还原 JSON 和精确数值。
 * [POS]: refresh.go 在确认分片完整后切换批次号。drill.go 从同一结果表读取指定批次。
 * [PROTOCOL]: Update this header on change, then check AGENTS.md
 */
package metrics

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
)

const batchTable = "src_opr_pdt_result_f"
const chunk = 36 * 1024
const partsPerInsert = 16
const maxBatch = 8 << 20

func (e *environment) cacheDB() *sql.DB {
	if e.warehouse.local {
		return e.db.DB
	}
	return e.warehouse.db
}
func (e *environment) cacheTable() string {
	if e.warehouse.local {
		return "main." + batchTable
	}
	return e.warehouse.table(batchTable)
}

func (e *environment) writeBatch(ctx context.Context, batch string, data result) error {
	raw, err := json.Marshal(data)
	if err != nil || len(raw) > maxBatch {
		return errors.New("结果超过 8 MiB，请缩小范围")
	}
	// 每次写入至多 16 片，避免大结果反复提交小事务。
	for first := 0; first < len(raw); {
		args := make([]any, 0, 3*partsPerInsert)
		for first < len(raw) && len(args) < cap(args) {
			end := min(len(raw), first+chunk)
			part := base64.StdEncoding.EncodeToString(raw[first:end])
			args = append(args, batch, first/chunk, part)
			first = end
		}
		stmt := "INSERT INTO " + e.cacheTable() + " (batch_id,part_no,part_body) VALUES(?,?,?)" + strings.Repeat(",(?,?,?)", len(args)/3-1)
		if _, err = e.cacheDB().ExecContext(ctx, stmt, args...); err != nil {
			return unavailable
		}
	}
	// 写入成功的回执无法证明全批次都可读取。复用消费端的排序和解码逻辑，
	// 逐片比较原文。只保留当前分片，避免再分配一份全量结果。
	remaining := raw
	err = e.readParts(ctx, batch, func(part []byte) bool {
		if !bytes.HasPrefix(remaining, part) {
			return false
		}
		remaining = remaining[len(part):]
		return true
	})
	if err != nil || len(remaining) != 0 {
		return fmt.Errorf("分片校验失败，未切换批次（%w）", unavailable)
	}
	return nil
}

// 校验片号、大小和总量。消费函数拒收任何一片时，整批作废。
func (e *environment) readParts(ctx context.Context, batch string, accept func([]byte) bool) error {
	rows, err := e.cacheDB().QueryContext(ctx, "SELECT part_no,part_body FROM "+e.cacheTable()+" WHERE batch_id=? ORDER BY part_no", batch)
	if err != nil {
		return unavailable
	}
	defer rows.Close()
	size := 0
	for i := 0; rows.Next(); i++ {
		var n int
		var s string
		if rows.Scan(&n, &s) != nil || n != i || len(s) == 0 || len(s) > base64.StdEncoding.EncodedLen(chunk) {
			return notReady
		}
		part, err := base64.StdEncoding.DecodeString(s)
		if err != nil || len(part) == 0 || size+len(part) > maxBatch {
			return unavailable
		}
		if !accept(part) {
			return notReady
		}
		size += len(part)
	}
	if rows.Err() != nil || size == 0 {
		return notReady
	}
	return nil
}

func (e *environment) signature(p compiled) string {
	b, _ := json.Marshal([]any{e.stage, e.provider, e.warehouse.name, e.sourceID, p.Plan, p.scope})
	return digest(string(b))
}
func (e *environment) readBatch(ctx context.Context, v refreshState, p compiled) (result, error) {
	var out result
	if v.Batch == "" || v.Scope != e.signature(p) {
		return out, notReady
	}
	var buf bytes.Buffer
	err := e.readParts(ctx, v.Batch, func(part []byte) bool {
		buf.Write(part)
		return true
	})
	if err != nil {
		return result{}, err
	}
	decoder := json.NewDecoder(bytes.NewReader(buf.Bytes()))
	decoder.UseNumber()
	if decoder.Decode(&out) != nil || out.AsOf != v.Ready || decoder.InputOffset() != int64(buf.Len()) {
		return result{}, notReady
	}
	return out, nil
}
