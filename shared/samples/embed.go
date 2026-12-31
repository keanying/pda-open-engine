/**
 * [INPUT]: 同目录的 pdg.json、pdq.json、tags.json 和 geography.sql。
 * [OUTPUT]: 为测试提供工作流、只读模型、标签与层级对账数据。
 * [POS]: 仅在测试显式导入。生产应用使用空库与配置目录。
 * [PROTOCOL]: Update this header on change, then check AGENTS.md
 */
package samples

import _ "embed"

//go:embed pdg.json
var PDG []byte

//go:embed pdq.json
var PDQ []byte

//go:embed tags.json
var Tags []byte

//go:embed geography.sql
var GeographySQL string
