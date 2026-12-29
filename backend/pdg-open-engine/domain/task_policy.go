/**
 * [INPUT]: 平台允许新建的类型和 SQL 引擎。任务标识来自已提交版本或本次草稿。
 * [OUTPUT]: 校验配置选项和新增任务，阻止在草稿中替换原任务引擎。Flink SQL 与 Flink JAR 固定实时。
 * [POS]: 工作区提交和本地试运行共用。旧任务沿用原有定义。
 * [PROTOCOL]: Update this header on change, then check AGENTS.md
 */
package domain

import (
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strings"
)

type TaskPolicy struct {
	TaskTypes  []string `json:"taskTypes"`
	SQLEngines []string `json:"sqlEngines"`
}

var taskTypes = []string{"sql", "python", "spark_jar", "flink_jar", "shell"}
var sqlEngines = []string{"spark", "hive", "flink", "presto", "starrocks", "mysql", "sql"}
var fixedEngines = map[string]string{"spark_jar": "spark", "flink_jar": "flink", "python": "python", "shell": "bash"}

func DefaultTaskPolicy() TaskPolicy {
	return TaskPolicy{TaskTypes: slices.Clone(taskTypes), SQLEngines: slices.Clone(sqlEngines)}
}

// 空列表表示全部关闭。缺少列表时拒绝写入，避免误关全部选项。
func (p TaskPolicy) Validate() error {
	for _, group := range []struct {
		label            string
		enabled, options []string
	}{{"任务类型", p.TaskTypes, taskTypes}, {"SQL 执行引擎", p.SQLEngines, sqlEngines}} {
		if group.enabled == nil {
			return errors.New("请提供完整的" + group.label + "列表")
		}
		for i, key := range group.enabled {
			if !slices.Contains(group.options, key) || slices.Contains(group.enabled[:i], key) {
				return errors.New(group.label + "中存在未知或重复选项")
			}
		}
	}
	return nil
}

// 只把已校验的选项标识写入日志。固定目录顺序方便逐次核对。
func (p TaskPolicy) Changes(next TaskPolicy) string {
	var changes []string
	add := func(label string, options, old, newIDs []string) {
		for _, id := range options {
			was, now := slices.Contains(old, id), slices.Contains(newIDs, id)
			if was == now {
				continue
			}
			verb := "停用"
			if now {
				verb = "启用"
			}
			changes = append(changes, verb+label+" "+id)
		}
	}
	add("任务类型", taskTypes, p.TaskTypes, next.TaskTypes)
	add("引擎", sqlEngines, p.SQLEngines, next.SQLEngines)
	return strings.Join(changes, "，")
}

var ErrFixedTask = errors.New("创建后不能修改任务类型、引擎或运行模式，请重新创建")

// 停用仅限制新增任务。草稿复用已提交的标识时，固定属性必须与已提交版本一致。
func (p TaskPolicy) CheckTasks(previous []byte, tasks []Task) error {
	type definition struct{ ID, Type, Engine, Mode string }
	var old struct{ Tasks []definition }
	if json.Unmarshal(previous, &old) != nil || old.Tasks == nil {
		return errors.New("无法读取已提交任务，请刷新工作区")
	}
	known := make(map[string]definition, len(old.Tasks))
	for _, t := range old.Tasks {
		known[t.ID] = t
	}
	for _, t := range tasks {
		if before, exists := known[t.ID]; exists {
			if before.Type != t.Type || before.Engine != t.Engine || before.Mode != t.Mode {
				return fmt.Errorf("「%s」%w", t.Name, ErrFixedTask)
			}
		} else if err := p.checkNew(t); err != nil {
			return err
		}
	}
	return nil
}

func (p TaskPolicy) checkNew(t Task) error {
	if !slices.Contains(p.TaskTypes, t.Type) {
		return fmt.Errorf("「%s」的任务类型 %s 已在 PDS 停用，请核对新建任务配置", t.Name, t.Type)
	}
	// 旧版离线脚本和 Spark JAR 只传类型，固定引擎与离线模式可省略。
	if t.Type == "sql" {
		// 早期 SQL 草稿未填引擎时按通用 SQL 校验，仍受该项开关限制。
		if t.Engine == "" {
			t.Engine = "sql"
		}
		if !slices.Contains(sqlEngines, t.Engine) {
			return fmt.Errorf("「%s」的 SQL 执行引擎无效", t.Name)
		}
		if !slices.Contains(p.SQLEngines, t.Engine) {
			return fmt.Errorf("「%s」的 SQL 引擎 %s 已在 PDS 停用，请核对新建任务配置", t.Name, t.Engine)
		}
	} else if t.Engine != fixedEngines[t.Type] && (t.Engine != "" || t.Type == "flink_jar") {
		return fmt.Errorf("「%s」的任务类型与执行引擎不匹配", t.Name)
	}
	if t.Engine == "flink" {
		if t.Mode != "streaming" {
			return fmt.Errorf("「%s」的 Flink 任务必须使用实时模式", t.Name)
		}
	} else if t.Mode != "batch" && t.Mode != "" {
		return fmt.Errorf("「%s」必须使用离线模式", t.Name)
	}
	return nil
}
