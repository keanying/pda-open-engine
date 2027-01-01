/**
 * [INPUT]: DLC 的 TaskInfo、结果列、原文或 Base64 行集。也接收 PDQ 本地查询行。
 * [OUTPUT]: Table 保留列序与 NULL，限制预览大小。模型编码仅供服务端审计。read 只跟随当前任务的 NextToken。
 * [POS]: 限制单次查询快照，浏览器无权传入云任务或游标。
 * [PROTOCOL]: Update this header on change, then check AGENTS.md
 */
package execution

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"io"
	"slices"
	"strings"

	dlc "github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/dlc/v20210125"
)

const MaxBytes = 2 << 20
const MaxColumns = 128

type Table struct {
	Models    []string `json:"-"`
	Columns   []string `json:"columns"`
	Rows      [][]any  `json:"rows"`
	Truncated bool     `json:"truncated"`
	bytes     int
}

func NewTable(columns []string) (*Table, error) {
	if len(columns) == 0 || len(columns) > MaxColumns {
		return nil, errors.New("结果列数须在 1 至 128 之间")
	}
	width := 0
	for _, c := range columns {
		width += len(c)
	}
	if width > 64<<10 {
		return nil, errors.New("列名过长，请为表达式指定别名")
	}
	return &Table{Columns: columns, Rows: [][]any{}}, nil
}

func (t *Table) Append(row []any, limit int) error {
	if len(row) != len(t.Columns) {
		return errors.New("结果列数与表头不一致")
	}
	buf, err := json.Marshal(row)
	if err != nil || len(buf) > MaxBytes {
		return errors.New("单行结果过大或格式无效")
	}
	if len(t.Rows) >= limit || t.bytes+len(buf) > MaxBytes {
		t.Truncated = true
		return nil
	}
	t.bytes += len(buf)
	t.Rows = append(t.Rows, row)
	return nil
}

func decodeRows(info *dlc.TaskResultInfo) ([][]any, error) {
	raw := value(info.ResultSet)
	if raw == "" && value(info.ResultSetEncode) != "" {
		if len(*info.ResultSetEncode) > base64.StdEncoding.EncodedLen(4*MaxBytes) {
			return nil, errors.New("服务端返回的结果页过大")
		}
		decoded, err := base64.StdEncoding.DecodeString(*info.ResultSetEncode)
		if err != nil {
			return nil, errors.New("结果编码无效")
		}
		raw = string(decoded)
	}
	if raw == "" {
		return nil, errors.New("结果行集缺失")
	}
	if len(raw) > 4*MaxBytes {
		return nil, errors.New("服务端返回的结果页过大")
	}
	var rows [][]any
	decoder := json.NewDecoder(strings.NewReader(raw))
	decoder.UseNumber()
	if decoder.Decode(&rows) != nil || rows == nil || decoder.Decode(new(any)) != io.EOF {
		return nil, errors.New("结果行集格式无效")
	}
	for _, row := range rows {
		for i, v := range row {
			switch x := v.(type) {
			case json.Number:
				row[i] = x.String()
			case []any, map[string]any:
				b, _ := json.Marshal(x)
				row[i] = string(b)
			}
		}
	}
	return rows, nil
}

func (d *DLC) read(ctx context.Context, id string, limit int) (*Table, error) {
	var table *Table
	seen := map[string]bool{}
	token := ""
	for page := 0; page < 100; page++ {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		req := dlc.NewDescribeTaskResultRequest()
		req.TaskId = &id
		remaining := limit
		if table != nil {
			remaining -= len(table.Rows)
		}
		req.MaxResults = ptr(int64(min(remaining, 500)))
		if token != "" {
			req.NextToken = &token
		}
		out, err := d.api.DescribeTaskResultWithContext(ctx, req)
		if err != nil || out == nil || out.Response == nil || out.Response.TaskInfo == nil {
			return nil, errors.New("无法读取结果，请核对权限与结果有效期")
		}
		info := out.Response.TaskInfo
		if value(info.TaskId) != id || value(info.State) != 2 {
			return nil, errors.New("结果与成功任务不匹配")
		}
		columns := make([]string, len(info.ResultSchema))
		for i, col := range info.ResultSchema {
			if col == nil || col.Name == nil {
				return nil, errors.New("结果列定义缺失")
			}
			columns[i] = *col.Name
		}
		if table == nil {
			table, err = NewTable(columns)
			if err != nil {
				return nil, err
			}
		} else if len(columns) > 0 && !slices.Equal(columns, table.Columns) {
			return nil, errors.New("翻页时结果列发生变化")
		}
		rows, err := decodeRows(info)
		if err != nil {
			return nil, err
		}
		for _, row := range rows {
			if err = table.Append(row, limit); err != nil {
				return nil, err
			}
			if table.Truncated {
				return table, nil
			}
		}
		token = value(info.NextToken)
		if token == "" {
			return table, nil
		}
		if seen[token] {
			return nil, errors.New("结果游标重复")
		}
		seen[token] = true
		if len(table.Rows) >= limit {
			table.Truncated = true
			return table, nil
		}
	}
	return nil, errors.New("超过最大结果页数")
}
