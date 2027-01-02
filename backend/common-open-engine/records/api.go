/**
 * [INPUT]: 统一身份入口传入已验证的环境、账号和模块列表。客户端只提供集合名、内容和上次读取的版本。
 * [OUTPUT]: 读取当前账号的业务记录。查询文件保留对话摘要、层级下限和追问条件。拒绝越权、重复标识和过期写入。
 * [POS]: 只持久化业务页面的个人记录。授权、审批、真实查询结果和密钥由各自入口负责。
 * [PROTOCOL]: Update this header on change, then check AGENTS.md
 */
package records

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"mime"
	"net/http"
	"regexp"
	"slices"
	"strings"

	"github.com/rs/zerolog/log"
	common "pda-open-engine/backend/common-open-engine"
	"pda-open-engine/backend/common-open-engine/storage"
)

type Scope struct {
	Provider, Account, Stage string
	Modules                  []string
}

// 列表标识来自业务组件。客户端不能自行选择所属模块、账号或表名。
var modules = map[string]string{
	"favorites": "PDA", "tasks": "PDA", "messages": "PDA",
	"queryDirs": "PDQ", "queryTasks": "PDQ", "plans": "PDQ", "history": "PDQ",
	"business": "PDT", "domains": "PDT", "sources": "PDT", "models": "PDT", "definition": "PDT", "tagDirs": "PDT", "calculation": "PDT",
	"apiDirs": "PDD", "apiSubs": "PDD", "endpoints": "PDD", "subscriptions": "PDD", "governance": "PDD",
}

func (s Scope) allows(key string) bool {
	module, ok := modules[key]
	return ok && slices.Contains(s.Modules, module)
}

type collection struct {
	Name     string            `json:"name"`
	Revision int64             `json:"revision"`
	Rows     []json.RawMessage `json:"rows"`
}

type update struct {
	Stage   string       `json:"environment"`
	Changes []collection `json:"changes"`
}

var identifier = regexp.MustCompile(`^[a-zA-Z0-9_.:@-]{1,96}$`)

type record struct {
	key, name string
	body      []byte
	position  int
}

// 个人文件只保存可展示的对话和追问条件。结果集和请求凭据不属于文件。
// 这里只校验存储结构。恢复后由 PDQ 按当次授权和指标版本重新编译。
type chatQuery struct {
	Metrics, Group     []string
	Concepts, Versions map[string]int64
	Periods            map[string]string
	Where              map[string][]string
	Hierarchy          *struct {
		Code, Level, Finest string
		Revision            int64
	}
}

func validChat(raw json.RawMessage) bool {
	var chat struct {
		Mode, Scope string
		Start       int
		Turns       []struct {
			Question, Ask, Draft, Model, SQLNotice string
			Steps, Groups, Columns, Explanation    []string
			Headers                                map[string]string
			Query                                  *chatQuery
			Measures                               []struct{ Model, Field, Aggregate string }
			Written                                bool
		}
	}
	d := json.NewDecoder(bytes.NewReader(raw))
	d.DisallowUnknownFields()
	if d.Decode(&chat) != nil || (chat.Mode != "assistant" && chat.Mode != "local") ||
		len(chat.Turns) > 100 || chat.Start < 0 || chat.Start > len(chat.Turns) {
		return false
	}
	for _, turn := range chat.Turns {
		if strings.TrimSpace(turn.Question) == "" || len(turn.Measures) > 1 {
			return false
		}
	}
	return true
}

func parseRows(c collection) ([]record, error) {
	if c.Revision < 0 || c.Rows == nil || len(c.Rows) > 5000 {
		return nil, errors.New("记录数量或版本无效")
	}
	seen := make(map[string]bool, len(c.Rows))
	items := make([]record, 0, len(c.Rows))
	for pos, raw := range c.Rows {
		// 保留原始标识类型，数值与字符串使用同一唯一键。
		var row map[string]json.RawMessage
		if len(raw) > 1<<20 || json.Unmarshal(raw, &row) != nil {
			return nil, errors.New("业务记录格式错误或单条超过 1 MB")
		}
		for k := range row {
			switch k {
			case "id", "values", "flag":
			case "chat":
				if c.Name != "queryTasks" || !validChat(row[k]) {
					return nil, errors.New("查询文件的对话格式不正确")
				}
			case "spec":
				if c.Name != "endpoints" && c.Name != "definition" {
					return nil, errors.New("此集合不支持规格定义")
				}
			case "sql":
				if c.Name != "history" && c.Name != "plans" && c.Name != "endpoints" {
					return nil, errors.New("此集合不支持 SQL")
				}
			case "queryId", "started", "log", "mode", "status", "error", "at":
				if c.Name != "history" {
					return nil, errors.New("查询属性仅用于执行记录")
				}
			default:
				return nil, errors.New("业务记录含未定义属性")
			}
		}
		var id any
		dec := json.NewDecoder(bytes.NewReader(row["id"]))
		dec.UseNumber()
		if dec.Decode(&id) != nil {
			return nil, errors.New("业务记录缺少标识")
		}
		var key string
		switch v := id.(type) {
		case string:
			key = v
		case json.Number:
			key = v.String()
		}
		if !identifier.MatchString(key) || seen[key] {
			return nil, errors.New("业务记录标识无效或重复")
		}
		seen[key] = true
		var fields []json.RawMessage
		if json.Unmarshal(row["values"], &fields) != nil || len(fields) == 0 || len(fields) > 64 {
			return nil, errors.New("业务记录缺少属性")
		}
		for _, field := range fields {
			if len(field) > 0 && (field[0] == '[' || field[0] == '{') {
				return nil, errors.New("列表属性不能嵌入结果集")
			}
		}
		var title string
		if json.Unmarshal(fields[0], &title) != nil {
			return nil, errors.New("业务记录名称无效")
		}
		if chars := []rune(strings.TrimSpace(title)); len(chars) > 255 {
			title = string(chars[:255])
		}
		items = append(items, record{key, title, raw, pos})
	}
	return items, nil
}

func Serve(w http.ResponseWriter, r *http.Request, db *storage.Database, s Scope) {
	w.Header().Set("Cache-Control", "no-store")
	if s.Account == "" || s.Stage == "" || s.Provider == "" {
		http.Error(w, "缺少当前身份", 403)
		return
	}
	current, err := db.In(s.Stage)
	if err != nil {
		http.Error(w, "当前环境未启用", 400)
		return
	}
	var response any
	switch r.Method {
	case http.MethodGet:
		response, err = load(r.Context(), current, s)
	case http.MethodPut:
		var input update
		typ, _, _ := mime.ParseMediaType(r.Header.Get("Content-Type"))
		dec := json.NewDecoder(http.MaxBytesReader(w, r.Body, 8<<20))
		dec.DisallowUnknownFields()
		if typ != "application/json" || dec.Decode(&input) != nil || dec.Decode(new(any)) != io.EOF || input.Stage != s.Stage || len(input.Changes) == 0 || len(input.Changes) > len(modules) {
			http.Error(w, "请检查记录大小、格式和当前环境", 400)
			return
		}
		changes := make(map[string]change)
		for _, c := range input.Changes {
			if !s.allows(c.Name) {
				http.Error(w, "当前环境没有该模块权限", 403)
				return
			}
			if _, ok := changes[c.Name]; ok {
				http.Error(w, "同一集合不能重复提交", 400)
				return
			}
			rows, invalid := parseRows(c)
			if invalid != nil {
				http.Error(w, invalid.Error(), 422)
				return
			}
			changes[c.Name] = change{c.Revision, rows}
		}
		response, err = save(r.Context(), current, s, changes)
	default:
		w.Header().Set("Allow", "GET, PUT")
		http.Error(w, "不支持此操作", 405)
		return
	}
	if errors.Is(err, errConflict) {
		http.Error(w, "其他窗口已修改当前环境的记录，已保留本窗口草稿", 409)
		return
	}
	if err != nil {
		log.Ctx(r.Context()).Error().Str("stage", s.Stage).Str("account", s.Account).Err(err).Msg("个人业务记录读写失败")
		http.Error(w, "当前环境的业务记录暂不可用", 503)
		return
	}
	common.WriteJSON(w, response)
}
