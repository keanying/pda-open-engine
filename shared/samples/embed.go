/**
 * [INPUT]: 同目录的 pdg.json、pdq.json 和 tags.json。
 * [OUTPUT]: 提供内嵌工作流、只读模型及可授权标签。
 * [POS]: 只包含静态数据，浏览器和服务端分别读取同一份 JSON。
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
