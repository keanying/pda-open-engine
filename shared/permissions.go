/**
 * [INPUT]: permissions.json 中的角色名称、业务模块、功能清单和全量数据标志。
 * [OUTPUT]: 为 Go 服务嵌入与前端相同的角色定义。
 * [POS]: 只提供静态目录。统一身份服务负责校验并执行授权。
 * [PROTOCOL]: Update this header on change, then check AGENTS.md
 */
package shared

import _ "embed"

//go:embed permissions.json
var Permissions []byte
