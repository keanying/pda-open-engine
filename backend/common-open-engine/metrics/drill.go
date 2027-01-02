/**
 * [INPUT]: 已校验的层级计划、目标层级和祖先路径，或指定版本的分片批次。
 * [OUTPUT]: 实时查询与转 API 的 SQL 共用已核验的层级和路径。定时和手动刷新在一次读取内分别保存每一层。读取时核对批次、限定路径再分页。
 * [POS]: PDQ、PDD 和 PDG 复用同一计算入口。不从子级结果累加去重数或均值。
 * [PROTOCOL]: Update this header on change, then check AGENTS.md
 */
package metrics

import (
	"context"
	"encoding/json"
	"errors"
	"time"
)

// 仅使用 view 已校验的层级和祖先路径，确保转出的范围等于当前结果范围。
func (p compiled) forView(view *viewInfo) compiled {
	if view == nil {
		return p
	}
	return p.atLevel(p.levelIndex(view.Level), view.Path)
}

func (e *environment) explore(ctx context.Context, p compiled, n Navigation) (result, error) {
	view, err := p.view(n)
	if err != nil {
		return result{}, err
	}
	data, err := e.run(ctx, p.forView(view))
	data.View = view
	return data, err
}

func (e *environment) materialize(ctx context.Context, p compiled) (result, error) {
	if p.Hierarchy == nil {
		return e.run(ctx, p)
	}
	return withSlot(ctx, e, func(ctx context.Context) (result, error) {
		return e.warehouse.rollup(ctx, p)
	})
}

func (w warehouse) rollup(ctx context.Context, p compiled) (result, error) {
	if err := w.verifyModels(ctx, p); err != nil {
		return result{}, err
	}
	return withSource(ctx, w, func(s sourceView) (result, error) { return s.layers(ctx, p) })
}

func (w sourceView) layers(ctx context.Context, p compiled) (result, error) {
	out := result{AsOf: time.Now().UnixMilli(), Layers: map[string][]row{}}
	total := 0
	for i := p.finest; i < len(p.Hierarchy.Levels); i++ {
		data, err := w.aggregate(ctx, p.atLevel(i, nil))
		if err != nil {
			return result{}, err
		}
		raw, err := json.Marshal(data.Rows)
		if err != nil {
			return result{}, unavailable
		}
		total += len(raw)
		if total > maxBatch {
			return result{}, errors.New("层级批次超过 8 MiB，请调整最细层级或筛选条件")
		}
		out.Layers[p.Hierarchy.Levels[i].Code] = data.Rows
		out.Units = data.Units
	}
	return out, nil
}

var staleBatch = errors.New("批次已更新，请重新从第一页读取")

func (e *environment) readView(ctx context.Context, state refreshState, p compiled, n Navigation, expected string) (result, error) {
	if expected != "" && expected != state.Batch {
		return result{}, staleBatch
	}
	view, err := p.view(n)
	if err != nil {
		return result{}, err
	}
	data, err := e.readBatch(ctx, state, p)
	if err != nil || view == nil {
		return data, err
	}
	return data.selectLevel(view)
}

func (data result) selectLevel(view *viewInfo) (result, error) {
	rows, ok := data.Layers[view.Level]
	if !ok {
		return result{}, notReady
	}
	data.View = view
	data.Layers = nil
	data.Rows = make([]row, 0, len(rows))
next:
	for _, r := range rows {
		for key, value := range view.Path {
			if r[key] != value {
				continue next
			}
		}
		data.Rows = append(data.Rows, r)
	}
	return data, nil
}
