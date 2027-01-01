/**
 * [INPUT]: 受控查询请求、提交时的数据授权、开发参数、进程上下文、只读内存库、环境 StarRocks 授权来源或 DLC。通过 zerolog 记录进度。logging.Outcome 区分终态级别。
 * [OUTPUT]: Service 按环境创建查询池并等待退出。限制并发与保存期限。先写 PDS 审计摘要，再返回终态和只读快照。缺权只附申请目标。
 * [POS]: PDQ 查询生命周期。HTTP 轮询结束不影响执行。日志不包含 SQL、云游标或行值。
 * [PROTOCOL]: Update this header on change, then check AGENTS.md
 */
package query

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"slices"
	"strings"
	"sync"
	"time"
	_ "time/tzdata"

	"github.com/rs/zerolog/log"

	"pda-open-engine/backend/common-open-engine/auth"
	"pda-open-engine/backend/common-open-engine/execution"
	"pda-open-engine/backend/common-open-engine/logging"
	"pda-open-engine/backend/common-open-engine/metrics"
)

// 提交后不持有 HTTP 请求。StarRocks 来源只含当前环境和本次授权列、行范围。
type querySource struct {
	local    auth.DataAccess
	analysis *metrics.Analysis
	audit    func(auth.QuerySummary) error
}

type Service struct {
	stages       map[string]*Service
	first        string
	mu           sync.Mutex
	wg           sync.WaitGroup
	ctx          context.Context
	mode         string
	runtime      string
	zone         *time.Location
	maxRows      int
	timeout, ttl time.Duration
	cloud        *execution.DLC
	tables       map[string]localTable
	jobs         map[string]*query
}

type logLine struct {
	Time  string `json:"time"`
	Level string `json:"level"`
	Text  string `json:"text"`
}

type snapshot struct {
	ID        string              `json:"id"`
	Mode      string              `json:"mode"`
	Status    string              `json:"status"`
	Started   int64               `json:"started"`
	MS        int64               `json:"ms"`
	Log       []logLine           `json:"log"`
	Error     string              `json:"error,omitempty"`
	Access    *auth.MissingAccess `json:"access,omitempty"`
	Total     int                 `json:"total"`
	Truncated bool                `json:"truncated"`
}
type query struct {
	snapshot
	owner      string
	start      time.Time
	expires    time.Time
	cancel     context.CancelFunc
	finalizing bool
	table      *execution.Table
}

func New() *Service {
	return &Service{ctx: context.Background(), zone: time.UTC, mode: "local", maxRows: 1000, timeout: time.Minute, ttl: 10 * time.Minute, jobs: map[string]*query{}}
}

func (s *Service) Start(ctx context.Context, c execution.Config) error {
	if len(c.PDG.Environments) == 0 {
		if err := s.configure(c); err != nil {
			return err
		}
		s.collect(ctx)
		return nil
	}
	// 每个环境独立计数、回收、选择引擎。切换环境不影响正在运行的查询。
	s.first = c.PDG.Environments[0]
	s.stages = make(map[string]*Service)
	for _, stage := range c.PDG.Environments {
		child := New()
		if err := child.configure(c.ForStage(stage)); err != nil {
			return fmt.Errorf("PDQ %s: %w", stage, err)
		}
		s.stages[stage] = child
	}
	for _, child := range s.stages {
		child.collect(ctx)
	}
	return nil
}

func (s *Service) configure(c execution.Config) error {
	o := c.PDQ
	// 数据开发中的查询与工作流使用同一个业务时区。
	name := c.PDG.Timezone
	if name == "" {
		name = "Asia/Shanghai"
	}
	zone, err := time.LoadLocation(name)
	if err != nil {
		return errors.New("数据查询参数时区无效")
	}
	s.zone, s.runtime = zone, c.PDG.Runtime
	if o.MaxRows < 0 || o.MaxRows > 10000 || o.Timeout < 0 || o.Timeout > 3600 || o.Retention < 0 || o.Retention > 60 {
		return errors.New("PDQ 预览上限为 10000 行、超时 3600 秒、快照保存 60 分钟")
	}
	if o.MaxRows > 0 {
		s.maxRows = o.MaxRows
	}
	if o.Timeout > 0 {
		s.timeout = time.Duration(o.Timeout) * time.Second
	}
	if o.Retention > 0 {
		s.ttl = time.Duration(o.Retention) * time.Minute
	}
	switch o.Mode {
	case "", "local":
	case "starrocks":
		s.mode = "starrocks"
	case "dlc":
		d, err := o.DLC.Connect()
		if err != nil {
			return err
		}
		s.mode, s.cloud = "dlc", d
	default:
		return errors.New("PDQ mode 仅支持 local、starrocks 或 dlc")
	}
	return nil
}

func (s *Service) collect(ctx context.Context) {
	s.ctx = ctx
	s.wg.Add(1)
	go func() {
		defer s.wg.Done()
		t := time.NewTicker(time.Minute)
		defer t.Stop()
		for {
			select {
			case <-t.C:
				s.mu.Lock()
				s.purge(time.Now())
				s.mu.Unlock()
			case <-ctx.Done():
				return
			}
		}
	}()
}

func randomID() string {
	var key [16]byte
	rand.Read(key[:])
	return hex.EncodeToString(key[:])
}

func (s *Service) purge(now time.Time) {
	for id, q := range s.jobs {
		if !q.expires.IsZero() && !now.Before(q.expires) {
			delete(s.jobs, id)
		}
	}
}

func (q *query) log(level, text string) {
	if len(q.Log) >= 80 {
		q.Log = q.Log[1:]
	}
	q.Log = append(q.Log, logLine{time.Now().Format("15:04:05"), level, text})
}

func (q *query) view() snapshot {
	v := q.snapshot
	v.Log = slices.Clone(q.Log)
	if q.cancel != nil {
		v.MS = time.Since(q.start).Milliseconds()
	}
	return v
}

func (s *Service) submit(owner string, source querySource, sql string, params ...execution.Parameter) (snapshot, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	now := time.Now()
	s.purge(now)
	var oldest *query
	active, own := 0, 0
	for _, q := range s.jobs {
		if q.cancel != nil {
			active++
			if q.owner == owner {
				own++
			}
		} else if oldest == nil || q.expires.Before(oldest.expires) {
			oldest = q
		}
	}
	if s.ctx.Err() != nil || active >= 8 || own >= 2 {
		return snapshot{}, errors.New("运行中的查询已达上限，请稍后再试")
	}
	if len(s.jobs) >= 32 && oldest != nil {
		delete(s.jobs, oldest.ID)
	}
	ctx, cancel := context.WithTimeout(s.ctx, s.timeout)
	q := &query{snapshot: snapshot{ID: randomID(), Mode: s.mode, Status: "running", Started: now.UnixMilli()}, owner: owner, start: now, cancel: cancel}
	log.Info().Str("stage", s.runtime).Str("query_id", q.ID).Str("mode", q.Mode).Msg("PDQ 开始查询")
	q.log("INFO", "已提交，正在检查只读语句")
	s.jobs[q.ID] = q
	s.wg.Add(1)
	go func() {
		defer s.wg.Done()
		defer cancel()
		s.execute(ctx, q, source, sql, params)
	}()
	return q.view(), nil
}

func (s *Service) execute(ctx context.Context, q *query, source querySource, sql string, params []execution.Parameter) {
	report := func(e execution.Event) {
		if e.TaskID != "" || e.RequestID != "" {
			log.Info().Str("stage", s.runtime).Str("query_id", q.ID).Str("task_id", e.TaskID).Str("batch_id", e.BatchID).
				Str("cloud_request_id", e.RequestID).Msg("PDQ DLC 查询进度")
		}
		s.mu.Lock()
		defer s.mu.Unlock()
		q.log("INFO", e.Message)
	}
	var table *execution.Table
	text, err := execution.Statement(sql, true)
	if err == nil && (len(params) > 0 || strings.Contains(text, "${") || strings.Contains(text, "#{")) {
		var vars execution.Variables
		vars, err = execution.ResolveParameters(q.start.In(s.zone), params)
		if err == nil {
			text, err = vars.BindSQL(text)
			if err == nil {
				text, err = execution.Statement(text, true)
			}
		}
	}
	if err == nil {
		if s.mode == "starrocks" {
			if source.analysis == nil {
				err = errors.New("缺少 StarRocks 查询授权，请重新连接")
			} else {
				report(execution.Event{Message: "StarRocks 只读查询 · 校验模型、字段及行范围"})
				table, err = source.analysis.Run(ctx, text, s.maxRows)
			}
		} else if s.cloud == nil {
			report(execution.Event{Message: "本地只读查询"})
			table, err = s.localQuery(ctx, source.local, text, s.maxRows)
		} else if strings.ContainsAny(text, ";\\") {
			err = errors.New("DLC 单条查询不接受含分号或反斜线的字面量")
		} else {
			table, err = s.cloud.Run(ctx, text, s.maxRows, report)
		}
	}
	// 固定取消结果。审计写库期间仍计算并发，不阻塞其他查询的轮询。
	s.mu.Lock()
	q.finalizing = true
	done := q.view()
	stop := ctx.Err()
	s.mu.Unlock()
	switch {
	case errors.Is(err, execution.ErrUncertain):
		done.Status, done.Error = "unknown", err.Error()
	case errors.Is(err, execution.ErrFailed):
		done.Status, done.Error = "failed", err.Error()
	case errors.Is(stop, context.DeadlineExceeded):
		done.Status, done.Error = "failed", "查询已超时"
	case errors.Is(err, execution.ErrCanceled) || stop != nil:
		done.Status, done.Error = "canceled", "查询已取消"
	case err != nil:
		done.Status, done.Error = "failed", err.Error()
		errors.As(err, &done.Access)
	default:
		done.Status, done.Total, done.Truncated = "success", len(table.Rows), table.Truncated
	}
	if source.audit != nil && source.audit(done.summary(table)) != nil {
		log.Error().Str("stage", s.runtime).Str("query_id", done.ID).Msg("PDQ 查询审计写入失败")
		done.Status, done.Error = "failed", "无法记录查询审计，请稍后重试"
		done.Total, done.Truncated, done.Access = 0, false, nil
	}
	logging.Outcome(done.Status).Str("stage", s.runtime).Str("query_id", done.ID).Int("rows", done.Total).
		Int64("elapsed_ms", done.MS).Msg("PDQ 结束查询")

	s.mu.Lock()
	defer s.mu.Unlock()
	q.snapshot, q.cancel, q.expires = done, nil, time.Now().Add(s.ttl)
	if q.Status != "success" {
		q.log("ERROR", q.Error)
		return
	}
	q.table = table
	if q.Truncated {
		q.log("WARN", "结果达到预览上限，仅展示部分数据")
	}
	q.log("INFO", fmt.Sprintf("返回 %d 行 · %d ms · 快照最多保留 %d 分钟", q.Total, q.MS, int(s.ttl.Minutes())))
}

func (v snapshot) summary(table *execution.Table) auth.QuerySummary {
	e := auth.QuerySummary{ID: v.ID, Mode: v.Mode, Status: v.Status, MS: v.MS, Rows: v.Total}
	if v.Access != nil {
		e.Status, e.Models, e.Fields = "denied", []string{v.Access.Asset}, len(v.Access.Fields)
	} else if v.Status == "success" {
		e.Models, e.Fields = table.Models, len(table.Columns)
	}
	return e
}

// 终态行只写一次，不把表附在状态轮询响应中。
func (s *Service) get(id, owner string, stop bool) (snapshot, *execution.Table, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.purge(time.Now())
	q := s.jobs[id]
	if q == nil || q.owner != owner {
		return snapshot{}, nil, false
	}
	if stop && q.Status == "running" && !q.finalizing {
		q.Status = "canceling"
		q.log("WARN", "已请求取消，等待执行端确认")
		q.cancel()
	}
	return q.view(), q.table, true
}

// Wait 在进程取消后等待查询与缓存回收协程退出。
func (s *Service) Wait() {
	s.wg.Wait()
	for _, child := range s.stages {
		child.wg.Wait()
	}
}
