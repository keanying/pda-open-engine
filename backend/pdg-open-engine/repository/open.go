/**
 * [INPUT]: 业务数据库、旧文件导入开关、可选 seed.json、程序包目录与 domain 校验。
 * [OUTPUT]: OpenWithStore 打开已保存的工作区。新库默认只建根目录。
 * [POS]: 校验初始工作区。只压缩显式提供的元数据。打开失败时关闭连接。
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

	"pda-open-engine/backend/common-open-engine/storage"
	"pda-open-engine/backend/pdg-open-engine/domain"
)

type initialData struct {
	Project  domain.Project
	Metadata json.RawMessage
}

type Catalog struct {
	DB                   *storage.Database
	Stages               []string
	Runtime              string
	Dir                  string
	Initial              domain.Project
	Metadata, Compressed []byte
}

func (s *Catalog) Open(dir string) error { return s.OpenWithStore(dir, nil, false) }

func (s *Catalog) OpenWithStore(dir string, db *storage.Database, importLegacy bool) (failure error) {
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
	data, err := s.connectCatalog(dir, importLegacy)
	if err != nil {
		return err
	}
	var seed initialData
	if json.Unmarshal(data, &seed) != nil || len(seed.Metadata) == 0 || seed.Project.ID == "" || !filepath.IsLocal(seed.Project.ID) || strings.ContainsAny(seed.Project.ID, "/\\") {
		return errors.New("无法识别初始开发工作区")
	}
	counts, err := domain.Validate(seed.Project.Workspace)
	if err != nil {
		return err
	}
	if err = domain.ValidateOperations(seed.Project.Ops, seed.Project.Workspace); err != nil {
		return err
	}
	seed.Project.HasMetadata = !bytes.Equal(seed.Metadata, []byte("null"))
	seed.Project.TaskCount = counts[0]
	seed.Project.FlowCount = counts[1]
	s.Initial, s.Metadata, s.Compressed = seed.Project, nil, nil
	if !seed.Project.HasMetadata {
		return s.openCatalog(data, importLegacy)
	}
	s.Metadata = seed.Metadata
	var buffer bytes.Buffer
	writer := gzip.NewWriter(&buffer)
	if _, err = writer.Write(s.Metadata); err != nil {
		return err
	}
	if err = writer.Close(); err != nil {
		return err
	}
	s.Compressed = buffer.Bytes()
	return s.openCatalog(data, importLegacy)
}
