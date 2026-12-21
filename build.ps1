# [INPUT]: Go、npm、Vue 源码和根配置。
# [OUTPUT]: bin 下的一体化程序、独立服务和配置。
# [POS]: 先构建前端，再编译嵌入资源的主入口。
# [PROTOCOL]: Update this header on change, then check AGENTS.md
$ErrorActionPreference = 'Stop'
Push-Location $PSScriptRoot
try {
    Push-Location web-open-engine
    try {
        npm.cmd ci --no-audit --no-fund
        if ($LASTEXITCODE) { throw 'npm ci failed' }
        npm.cmd run build
        if ($LASTEXITCODE) { throw 'Vite build failed' }
    } finally { Pop-Location }
    New-Item -ItemType Directory -Force bin | Out-Null
    go build -o bin/pdk-open-engine-app.exe ./pdk-open-engine-app
    if ($LASTEXITCODE) { throw 'App build failed' }
    foreach ($id in 'pdd','pdt','pdq','pdk') {
        go build -o "bin/$id-open-engine.exe" "./$id-open-engine/cmd"
        if ($LASTEXITCODE) { throw "Build failed: $id" }
    }
    Copy-Item config.yaml bin/config.yaml
} finally { Pop-Location }
