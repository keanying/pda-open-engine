# [INPUT]: Go、Node、pnpm、pnpm-lock.yaml、Vue 源码和根配置。
# [OUTPUT]: bin 下的一体化程序、独立服务和配置。
# [POS]: 按锁文件安装前端依赖，再将 Vite 产物嵌入 Go 主入口。
# [PROTOCOL]: Update this header on change, then check AGENTS.md
$ErrorActionPreference = 'Stop'
Push-Location $PSScriptRoot
try {
    Push-Location web-open-engine
    try {
        $pnpm = Get-Command pnpm -CommandType Application -ErrorAction Stop | Select-Object -First 1 -ExpandProperty Source
        & $pnpm install --frozen-lockfile
        if ($LASTEXITCODE) { throw 'pnpm install --frozen-lockfile failed' }
        & $pnpm run build
        if ($LASTEXITCODE) { throw 'Vite build failed' }
    } finally { Pop-Location }
    New-Item -ItemType Directory -Force bin | Out-Null
    go build -o bin/pda-open-engine-app.exe ./pda-open-engine-app
    if ($LASTEXITCODE) { throw 'App build failed' }
    foreach ($id in 'pdd','pdt','pdq','pdk','pdg') {
        go build -o "bin/$id-open-engine.exe" "./$id-open-engine/cmd"
        if ($LASTEXITCODE) { throw "Build failed: $id" }
    }
    Copy-Item config.yaml bin/config.yaml
} finally { Pop-Location }
