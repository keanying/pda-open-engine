/**
 * [INPUT]: pdgFixture.js 启动的临时库、回环网关、Vue 产物与腾讯云 SDK 请求。
 * [OUTPUT]: 按库核对引擎、签名头及单次编码。用内存库核对常量和日期。只在预发样本的下次上游查询注入指定失败。回执标明本机来源。
 * [POS]: 仅浏览器联调程序使用。生产入口不导入此包。所有 HTTP 出站请求均停在进程内。
 * [PROTOCOL]: Update this header on change, then check AGENTS.md
 */
package main

import (
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"regexp"
	"strings"
	"sync"

	"github.com/ncruces/go-sqlite3/driver"

	"pda-open-engine/backend/common-open-engine/server"
	"pda-open-engine/backend/pda-open-engine-app/web"
	pdd "pda-open-engine/backend/pdd-open-engine"
	pdg "pda-open-engine/backend/pdg-open-engine"
	pdk "pda-open-engine/backend/pdk-open-engine"
	pdq "pda-open-engine/backend/pdq-open-engine"
	pdt "pda-open-engine/backend/pdt-open-engine"
)

func main() {
	if os.Getenv("PDG_IT_SSO") == "" || len(os.Args) != 1 {
		fmt.Fprintln(os.Stderr, "请通过 pnpm test:pdg 启动隔离联调")
		os.Exit(1)
	}
	http.DefaultTransport = &offlineDLC{tasks: make(map[string]*task)}
	server.Run("app", web.Files(), pdd.Service(), pdt.Service(), pdq.Service(), pdk.Service(), pdg.Service())
}

type task struct {
	state, polls int
}
type offlineDLC struct {
	sync.Mutex
	tasks map[string]*task
}

var invalid = errors.New("本机测试只接受约定的 DLC 请求")
var query = regexp.MustCompile(`(?i)^SELECT [0-9]{1,4}(?: *[+*] *[0-9]{1,4})? AS (source_total|report_total|wait_probe|fail_probe|unknown_probe)(?:, '([0-9]{4}-[0-9]{2}-[0-9]{2})' AS biz_date)?$`)

func (s *offlineDLC) RoundTrip(r *http.Request) (*http.Response, error) {
	if r.Body == nil {
		return nil, invalid
	}
	defer r.Body.Close()
	if r.Method != "POST" || r.Header.Get("Authorization") == "" || r.Header.Get("X-TC-Version") != "2021-01-25" {
		return nil, invalid
	}
	var in struct {
		DatabaseName, DataEngineName, DatasourceConnectionName, TaskId string
		Tasks                                                          struct{ SQL, TaskType, FailureTolerance string }
		Filters                                                        []struct {
			Name   string
			Values []string
		}
	}
	if json.NewDecoder(r.Body).Decode(&in) != nil {
		return nil, invalid
	}
	region := r.Header.Get("X-TC-Region")
	stage := map[string]string{"ap-guangzhou": "dev", "ap-shanghai": "pre"}[region]
	if stage == "" {
		return nil, invalid
	}
	s.Lock()
	defer s.Unlock()
	var body string
	switch r.Header.Get("X-TC-Action") {
	case "CreateTasks":
		if in.DatabaseName != "test_"+stage || in.DataEngineName != "local_"+stage || in.DatasourceConnectionName != "DataLakeCatalog" || in.Tasks.TaskType != "SparkSQLTask" || in.Tasks.FailureTolerance != "Terminate" {
			return nil, invalid
		}
		sql, err := base64.StdEncoding.DecodeString(in.Tasks.SQL)
		match := query.FindStringSubmatch(string(sql))
		if err != nil || match == nil {
			return nil, invalid
		}
		db, err := driver.Open(":memory:")
		if err != nil {
			return nil, err
		}
		defer db.Close()
		var total int
		var date string
		cols := []any{&total}
		if match[2] != "" {
			cols = append(cols, &date)
		}
		if err := db.QueryRowContext(r.Context(), string(sql)).Scan(cols...); err != nil {
			return nil, err
		}
		id := fmt.Sprintf("local-%s-%d-%d", stage, len(s.tasks)+1, total)
		if date != "" {
			id += "-" + date
		}
		item := &task{state: 2}
		s.tasks[id] = item
		switch strings.ToLower(match[1]) {
		case "source_total":
			// 标记只位于本次联调的临时目录。消费一次后，原版本即可重跑成功。
			if stage == "pre" && os.Remove("fail-pre-source") == nil {
				item.state = -1
			}
		case "wait_probe":
			item.state = 1
		case "fail_probe":
			item.state = -1
		case "unknown_probe":
			item.state = 99
		}
		body = fmt.Sprintf(`{"BatchId":"batch-%[1]s","TaskIdSet":["%[1]s"],"RequestId":"request-%[1]s"}`, id)
	case "DescribeTasks":
		if len(in.Filters) != 1 || in.Filters[0].Name != "task-id" || len(in.Filters[0].Values) != 1 {
			return nil, invalid
		}
		id := in.Filters[0].Values[0]
		item := s.tasks[id]
		if item == nil || !strings.HasPrefix(id, "local-"+stage+"-") {
			return nil, invalid
		}
		item.polls++
		state := item.state
		if item.polls == 1 && state == 2 {
			state = 1
		}
		body = fmt.Sprintf(`{"TaskList":[{"Id":%q,"State":%d}],"RequestId":"local-status"}`, id, state)
	case "CancelTask":
		item := s.tasks[in.TaskId]
		if item == nil || !strings.HasPrefix(in.TaskId, "local-"+stage+"-") {
			return nil, invalid
		}
		item.state = -3
		body = `{"RequestId":"local-cancel"}`
	default:
		return nil, invalid
	}
	return &http.Response{StatusCode: 200, Header: make(http.Header), Request: r, Body: io.NopCloser(strings.NewReader(`{"Response":` + body + "}"))}, nil
}
