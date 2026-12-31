/**
 * [INPUT]: 源环境专用 Redis 客户端、平台实例与环境绑定、相邻环境的开发和运维版本。
 * [OUTPUT]: ComparisonCache 限时读写五分钟有效的差异摘要。
 * [POS]: 缓存不保存脚本或配置。故障时接口回到按环境读取数据库快照。
 * [PROTOCOL]: Update this header on change, then check AGENTS.md
 */
package repository

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"time"

	"github.com/redis/go-redis/v9"

	"pda-open-engine/backend/pdg-open-engine/domain"
	"pda-open-engine/backend/pdg-open-engine/release"
)

type ComparisonCache struct {
	Client   *redis.Client
	Database string
}

// 两侧开发或运维版本任一推进即换键。缓存不参与提交、审批、发布或取代码。
func (c ComparisonCache) Key(source, target string, src, dst domain.Summary) string {
	data, _ := json.Marshal([]any{c.Database, source, src.ID, src.Revision, src.OpsRevision, src.UpdatedAt, target, dst.ID, dst.Revision, dst.OpsRevision, dst.UpdatedAt})
	return fmt.Sprintf("pda:pdg:comparison:v4:%x", sha256.Sum256(data))
}

const cacheTimeout = 150 * time.Millisecond

func (c ComparisonCache) Load(ctx context.Context, key string) (release.Manifest, bool) {
	var m release.Manifest
	if c.Client == nil {
		return m, false
	}
	ctx, cancel := context.WithTimeout(ctx, cacheTimeout)
	defer cancel()
	raw, err := c.Client.Get(ctx, key).Bytes()
	if err != nil || json.Unmarshal(raw, &m) != nil || m.Items == nil {
		return release.Manifest{}, false
	}
	for _, it := range m.Items {
		if len(it.Before)+len(it.After) > 0 {
			return release.Manifest{}, false
		}
	}
	return m, true
}

func (c ComparisonCache) Save(ctx context.Context, key string, m release.Manifest) {
	if c.Client == nil {
		return
	}
	for _, it := range m.Items {
		if len(it.Before)+len(it.After) > 0 {
			return
		}
	}
	data, err := json.Marshal(m)
	if err != nil {
		return
	}
	ctx, cancel := context.WithTimeout(ctx, cacheTimeout)
	defer cancel()
	// Redis 故障只会导致下一次重新计算。
	_ = c.Client.Set(ctx, key, data, 5*time.Minute).Err()
}
