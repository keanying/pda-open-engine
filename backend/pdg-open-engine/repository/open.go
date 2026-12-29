/**
 * [INPUT]: 业务数据库、程序包目录、脱敏样例和 domain 校验规则。
 * [OUTPUT]: OpenWithStore 打开业务库与案例元数据。Open 供本机离线测试。
 * [POS]: 首次启动读取 seed.json 或内嵌数据。失败时关闭已建立的连接。
 * [PROTOCOL]: Update this header on change, then check AGENTS.md
 */
package repository

import (
	"bytes"
	"compress/gzip"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"

	"github.com/keanying/pda-open-engine/backend/common-open-engine/storage"
	"github.com/keanying/pda-open-engine/backend/pdg-open-engine/domain"
)

type Catalog struct {
	DB                   *storage.Database
	Stages               []string
	Runtime              string
	Dir                  string
	Initial              domain.Project
	Metadata, Compressed []byte
}

func (s *Catalog) Open(dir string) error { return s.OpenWithStore(dir, nil) }

func (s *Catalog) OpenWithStore(dir string, db *storage.Database) (failure error) {
	s.DB = db
	defer func() {
		if failure != nil && s.DB != nil {
			s.DB.Close()
		}
	}()
	if err := os.MkdirAll(dir, 0700); err != nil {
		return err
	}
	s.Dir = dir
	data, err := s.connectCatalog(dir)
	if err != nil {
		return err
	}
	var seed struct {
		Project  domain.Project
		Metadata json.RawMessage
	}
	if json.Unmarshal(data, &seed) != nil || len(seed.Metadata) == 0 || seed.Project.ID == "" || !filepath.IsLocal(seed.Project.ID) || strings.ContainsAny(seed.Project.ID, "/\\") {
		return errors.New("无法识别开发案例")
	}
	counts, err := domain.Validate(seed.Project.Workspace)
	if err != nil {
		return err
	}
	if err = domain.ValidateOperations(seed.Project.Ops, seed.Project.Workspace); err != nil {
		return err
	}
	seed.Project.HasMetadata = true
	seed.Project.TaskCount = counts[0]
	seed.Project.FlowCount = counts[1]
	s.Initial, s.Metadata = seed.Project, seed.Metadata
	var buffer bytes.Buffer
	writer := gzip.NewWriter(&buffer)
	if _, err = writer.Write(s.Metadata); err != nil {
		return err
	}
	if err = writer.Close(); err != nil {
		return err
	}
	s.Compressed = buffer.Bytes()
	return s.openCatalog(data)
}
