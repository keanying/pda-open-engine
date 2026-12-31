/**
 * [INPUT]: 工作区分区、目录、任务和工作流的 JSON 快照。
 * [OUTPUT]: 提供工作区读模型、标识生成、内容比较与含表标识、运维目标和基线创建环境的对象索引。
 * [POS]: 开发、发布和迁移共用对象标识。保留旧列表清空后的空工作区。
 * [PROTOCOL]: Update this header on change, then check AGENTS.md
 */
package domain

import (
	"bytes"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"reflect"
)

type Summary struct {
	ID            string `json:"id"`
	Name          string `json:"name"`
	Description   string `json:"description"`
	Owner         string `json:"owner"`
	CreatedAt     string `json:"createdAt"`
	UpdatedAt     string `json:"updatedAt"`
	Revision      int    `json:"revision"`
	OpsRevision   int    `json:"opsRevision"`
	QueryRevision int    `json:"queryRevision"`
	TaskCount     int    `json:"taskCount"`
	FlowCount     int    `json:"flowCount"`
	HasMetadata   bool   `json:"hasMetadata"`
}
type Project struct {
	Summary
	Workspace json.RawMessage `json:"workspace"`
	Ops       json.RawMessage `json:"ops"`
	Queries   json.RawMessage `json:"queries"`
}

func NewID() string {
	var b [16]byte
	rand.Read(b[:])
	return hex.EncodeToString(b[:])
}

// 旧版清空过列表时提供空目录。首次提交前不写盘，也不恢复已删案例。
func WorkspaceRows(rows []Project) []Project {
	if len(rows) != 0 {
		return rows
	}
	return []Project{{
		Summary:   Summary{ID: "default", Name: "数据开发"},
		Workspace: EmptyWorkspace("根目录"),
		Ops:       json.RawMessage(`{"schedules":[],"instances":[],"baselines":[]}`),
		Queries:   json.RawMessage(`{}`),
	}}
}

func ActiveWorkspace(rows []Project) Project {
	for _, row := range rows {
		if row.HasMetadata {
			return row
		}
	}
	return WorkspaceRows(rows)[0]
}

type Document struct {
	Folders []json.RawMessage `json:"folders"`
	Tasks   []json.RawMessage `json:"tasks"`
	Flows   []json.RawMessage `json:"flows"`
}

type Item struct {
	ID, Name, FolderID, ParentID, Type, Mode, Engine, Table, Target, OriginStage string
	DependsOn                                                                    []string
}

func Describe(raw json.RawMessage) Item {
	var row Item
	_ = json.Unmarshal(raw, &row)
	return row
}
func SameJSON(a, b json.RawMessage) bool {
	if bytes.Equal(a, b) {
		return true
	}
	if len(a) == 0 || len(b) == 0 {
		return false
	}
	unpack := func(p []byte) any {
		var v any
		d := json.NewDecoder(bytes.NewReader(p))
		d.UseNumber()
		_ = d.Decode(&v)
		return v
	}
	return reflect.DeepEqual(unpack(a), unpack(b))
}

func Index(rows []json.RawMessage) map[string]json.RawMessage {
	m := map[string]json.RawMessage{}
	for _, raw := range rows {
		m[Describe(raw).ID] = raw
	}
	return m
}
func Assets(data []byte) map[string]json.RawMessage {
	var d Document
	_ = json.Unmarshal(data, &d)
	return Index(append(d.Tasks, d.Flows...))
}
