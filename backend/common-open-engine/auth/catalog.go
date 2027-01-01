/**
 * [INPUT]: identity.catalogs 的基础目录与服务端登记的环境标签。
 * [OUTPUT]: 在请求内固定环境目录。失效授权从账号的有效范围中移除。
 * [POS]: PDS 只信任环境配置和指标服务。个人记录不能扩充授权范围。
 * [PROTOCOL]: Update this header on change, then check AGENTS.md
 */
package auth

import (
	"context"
	"fmt"
	"regexp"
	"slices"
	"strings"
)

// 只有目录标识与展示名称参与授权。此处没有连接信息或数据行。
type Catalog struct {
	StarRocks bool                    `yaml:"-" json:"starrocks,omitempty"`
	Models    map[string]CatalogModel `json:"models"`
	Tags      map[string]string       `json:"tags"`
}

type CatalogModel struct {
	Source string   `json:"source,omitempty"`
	Name   string   `json:"name"`
	Level  string   `json:"level"`
	Fields []string `json:"fields"`
}

// 一个请求从恢复授权到执行查询共用同一目录。跨环境读取不能借用当前快照。
type catalogKey string

func RequestCatalog(ctx context.Context, stage string, base Catalog) Catalog {
	if current, ok := ctx.Value(catalogKey(stage)).(Catalog); ok {
		return current
	}
	return base
}

func (s *Identity) catalog(ctx context.Context) Catalog {
	return RequestCatalog(ctx, s.stage, s.config.Catalogs[s.stage])
}

func (root *Identity) bindCatalog(ctx context.Context, stage string) (context.Context, error) {
	if root.ResolveCatalog == nil || ctx.Value(catalogKey(stage)) != nil {
		return ctx, nil
	}
	snapshot, err := root.ResolveCatalog(ctx, stage)
	if err != nil {
		return ctx, err
	}
	return context.WithValue(ctx, catalogKey(stage), snapshot), nil
}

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
