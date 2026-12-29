/**
 * [INPUT]: 同目录的 pdg.json 和 pdq.json。
 * [OUTPUT]: PDG 和 PDQ 为 Go 模块提供内嵌样例。
 * [POS]: 只包含静态数据，浏览器和服务端分别读取同一份 JSON。
 * [PROTOCOL]: Update this header on change, then check AGENTS.md
 */
package samples

import _ "embed"

//go:embed pdg.json
var PDG []byte

//go:embed pdq.json
var PDQ []byte
