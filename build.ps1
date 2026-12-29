# [INPUT]: backend 下的 Go 入口、共享样例、pnpm 锁文件、Vue 源码和根配置。
# [OUTPUT]: bin 下的一体化程序、独立服务和配置。
# [POS]: 由 pnpm run build 按锁文件同步依赖并构建，再将 Vite 产物嵌入 Go 主入口。
# [PROTOCOL]: Update this header on change, then check AGENTS.md
$ErrorActionPreference = 'Stop'
Push-Location $PSScriptRoot
try {
    Push-Location web-open-engine
    try {
        $pnpm = Get-Command pnpm -CommandType Application -ErrorAction Stop | Select-Object -First 1 -ExpandProperty Source
        & $pnpm run build
        if ($LASTEXITCODE) { throw 'pnpm run build failed' }
    } finally { Pop-Location }
    New-Item -ItemType Directory -Force bin | Out-Null
    go build -o bin/pda-open-engine-app.exe ./backend/pda-open-engine-app
    if ($LASTEXITCODE) { throw 'App build failed' }
    foreach ($id in 'pdd','pdt','pdq','pdk','pdg') {
        go build -o "bin/$id-open-engine.exe" "./backend/$id-open-engine/cmd"
        if ($LASTEXITCODE) { throw "Build failed: $id" }
    }
    Copy-Item config.yaml bin/config.yaml
} finally { Pop-Location }
