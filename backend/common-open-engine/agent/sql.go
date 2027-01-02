/**
 * [INPUT]: 业务模块筛选后的模型名、字段名、当前语句与 SQL 校验器。
 * [OUTPUT]: SQLTask 生成只读查询任务。PDT 分行标明唯一表名与可用字段。追问保留未指定更改的分组、聚合和条件。
 * [POS]: 提示中排除物理库、行规则和数据行。各模块保留最终编译权。
 * [PROTOCOL]: Update this header on change, then check AGENTS.md
 */
package agent

import "strings"

type SQLModel struct {
	Code   string
	Name   string
	Fields []string
}

const queryPrompt = "你是 AI 小数，StarRocks SQL 专家。只返回一条 SELECT 原文。禁止解释、注释、星号、库名前缀、写操作。只用给出的表和字段，聚合表达式加 AS 英文别名。若缺少表或字段，只回复问号开头的中文澄清问题。"
const metricPrompt = "创建标签时只使用当前单表。先列分组字段，再写唯一一个 SUM、COUNT、AVG、MIN 或 MAX 聚合 AS tag_value。分组字段与 GROUP BY 顺序一致。条件只用字段与常量比较，多个条件用 AND。禁止表别名、排序和 LIMIT。追问只修改用户指定的部分，保留原表、分组、聚合和其他筛选条件。"

func SQLTask(models []SQLModel, question, current string, metric bool, check func(string) error) Task {
	var catalog strings.Builder
	for _, m := range models {
		fields := strings.Join(m.Fields, ", ")
		if metric {
			catalog.WriteString("表名 " + m.Code + "（" + m.Name + "）\n可用字段 " + fields + "\n")
		} else {
			catalog.WriteString(m.Code + " " + m.Name + " (" + fields + ")\n")
		}
	}
	instruction := queryPrompt
	if metric {
		instruction += metricPrompt
	} else {
		instruction += "\n追问只改用户指定的部分，保留原来的表、分组、聚合、筛选和排序。没有指定条数就不要加 LIMIT。按汇总值排序用聚合列别名。按汇总值筛选用 HAVING 聚合函数，例如 HAVING SUM(price) > 100。"
		instruction += "\n示例：表orders (id, price)，列出订单编号和金额，输出 SELECT id, price FROM orders。"
	}
	return Task{Instruction: instruction, Metadata: catalog.String(), Question: question, Current: current, Validate: check}
}
