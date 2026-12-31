/**
 * [INPUT]: 视口变换、指针坐标、已有方向边和候选端点。
 * [OUTPUT]: 换算画布坐标，按焦点缩放并识别成环或重复的连线。
 * [POS]: PDG 工作流与 PDT 本体画布共享的纯函数。业务约束由各模块追加。
 * [PROTOCOL]: Update this header on change, then check AGENTS.md
 */
export function worldPoint(camera, p) {
  return { x: (p.x - camera.x) / (camera.scale * (camera.aspect || 1)), y: (p.y - camera.y) / camera.scale }
}
export function zoomAt(camera, scale, point) {
  const w = worldPoint(camera, point),
    s = Math.min(2.5, Math.max(0.04, scale))
  const aspect = Math.max(1, Math.min(camera.aspect || 1, 0.56 / s))
  return { x: point.x - w.x * s * aspect, y: point.y - w.y * s, scale: s, aspect }
}
export function canLink(edges, from, to) {
  if (from === to || edges.some((e) => e[0] === from && e[1] === to)) return false
  const visited = new Set()
  function reaches(id) {
    if (id === from) return true
    if (visited.has(id)) return false
    visited.add(id)
    return edges.filter((e) => e[0] === id).some((e) => reaches(e[1]))
  }
  return !reaches(to)
}
