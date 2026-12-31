/**
 * [INPUT]: identity.catalogs 中的环境及模型、字段、标签标识。
 * [OUTPUT]: 校验授权目录。过滤下架对象的历史授权，不修改数据库。
 * [POS]: PDS 从受信配置读取元数据。个人创建的记录不能扩充授权范围。
 * [PROTOCOL]: Update this header on change, then check AGENTS.md
 */
package auth

import (
	"fmt"
	"regexp"
	"slices"
	"strings"
)

// 只有目录标识与展示名称参与授权。此处没有连接信息或数据行。
type Catalog struct {
	Models map[string]CatalogModel `json:"models"`
	Tags   map[string]string       `json:"tags"`
}

type CatalogModel struct {
	Source string   `json:"source,omitempty"`
	Name   string   `json:"name"`
	Level  string   `json:"level"`
	Fields []string `json:"fields"`
}

func (s *Identity) catalog() Catalog { return s.config.Catalogs[s.stage] }

var catalogCode = regexp.MustCompile(`^[a-zA-Z_][a-zA-Z0-9_]{0,127}$`)

func (c Catalog) check(stage string) error {
	for code, model := range c.Models {
		if !catalogCode.MatchString(code) || strings.TrimSpace(model.Name) == "" ||
			len(model.Fields) == 0 || !unique(model.Fields, catalogCode.MatchString) ||
			!slices.Contains([]string{"F1", "F2", "F3", "F4"}, model.Level) {
			return fmt.Errorf("identity.catalogs.%s 模型 %q 需要有效编码、名称、F1 至 F4 等级与不重复的字段", stage, code)
		}
	}
	for code, name := range c.Tags {
		if !catalogCode.MatchString(code) || strings.TrimSpace(name) == "" {
			return fmt.Errorf("identity.catalogs.%s 标签 %q 需要有效编码与名称", stage, code)
		}
	}
	return nil
}

// 恢复旧快照时，失效的字段或行限制必须一并禁用所属模型，不能降为不受限读取。
func (c Catalog) restrict(d *DataAccess) {
	d.Tags = slices.DeleteFunc(d.Tags, func(code string) bool { return c.Tags[code] == "" })
	d.Models = slices.DeleteFunc(d.Models, func(code string) bool { return len(c.Models[code].Fields) == 0 })
	deny := func(code string) {
		if d.AllModels {
			d.AllModels = false
			for name := range c.Models {
				d.Models = append(d.Models, name)
			}
			slices.Sort(d.Models)
		}
		d.Models = slices.DeleteFunc(d.Models, func(name string) bool { return code == name })
		delete(d.Fields, code)
		delete(d.Rows, code)
	}
	for code, fields := range d.Fields {
		if !unique(fields, func(f string) bool { return slices.Contains(c.Models[code].Fields, f) }) {
			deny(code)
		}
	}
	for code, rule := range d.Rows {
		if !slices.Contains(c.Models[code].Fields, rule.Field) {
			deny(code)
		}
	}
}
