# [INPUT]: Windows x64、指定版本的 llama.cpp 和 Qwen2.5-Coder 量化文件。
# [OUTPUT]: 校验下载后启动本机 pda-coder，监听 127.0.0.1:18091。仅 -Download 允许下载缺少的文件。
# [POS]: 专用于 StarRocks 联调。运行目录位于 bin，平台凭据和配置由调用者提供。
# [PROTOCOL]: Update this header on change, then check AGENTS.md
[CmdletBinding()]
param([switch]$Download)

$ErrorActionPreference = 'Stop'
$base = [IO.Path]::GetFullPath((Join-Path $PSScriptRoot '../../../bin/starrocks-local/ai'))
$null = New-Item -ItemType Directory -Path $base -Force
$server = Join-Path $base 'llama-b13880/llama-server.exe'
$pidPath = Join-Path $base 'llama.pid'
$api = 'http://127.0.0.1:18091'

function Get-VerifiedArtifact([string]$Name, [string]$Url, [string]$Digest) {
    $path = Join-Path $base $Name
    if (!(Test-Path -LiteralPath $path -PathType Leaf)) {
        if (!$Download) { throw "缺少 $Name，请先提供文件或添加 -Download" }
        $partial = $path + '.part'
        & curl.exe --fail --silent --show-error --location --proto '=https' --proto-redir '=https' --retry 2 -C - -o $partial $Url
        if ($LASTEXITCODE) { throw "$Name 下载失败，下次运行将继续下载" }
        if ((Get-FileHash -LiteralPath $partial -Algorithm SHA256).Hash -ne $Digest) {
            throw "请检查 $partial 的 SHA256，文件校验失败"
        }
        Rename-Item -LiteralPath $partial -NewName $Name
    } elseif ((Get-FileHash -LiteralPath $path -Algorithm SHA256).Hash -ne $Digest) {
        throw "$Name 校验失败，停止启动。请检查文件版本"
    }
    return $path
}

function Test-LocalCoder {
    # 本机模型只在回环地址。健康检查不使用系统代理，不跟随重定向。
    Add-Type -AssemblyName System.Net.Http
    $handler = [System.Net.Http.HttpClientHandler]::new()
    $handler.UseProxy = $false
    $handler.AllowAutoRedirect = $false
    $client = [System.Net.Http.HttpClient]::new($handler)
    $client.Timeout = [TimeSpan]::FromSeconds(3)
    try {
        $health = $client.GetStringAsync("$api/health").GetAwaiter().GetResult() | ConvertFrom-Json
        $models = $client.GetStringAsync("$api/v1/models").GetAwaiter().GetResult() | ConvertFrom-Json
        return ($health.status -eq 'ok' -and $models.data.id -contains 'pda-coder')
    } catch { return $false }
    finally { $client.Dispose() }
}

$listener = Get-NetTCPConnection -LocalPort 18091 -State Listen -ErrorAction SilentlyContinue
if ($listener) {
    if ((Test-Path -LiteralPath $pidPath) -and $listener.LocalAddress -eq '127.0.0.1' -and
        $listener.OwningProcess -eq [int](Get-Content -LiteralPath $pidPath) -and
        (Get-Process -Id $listener.OwningProcess).Path -eq $server -and (Test-LocalCoder)) {
        Write-Output "模型已就绪 $api/v1"
        return
    }
    throw '18091 已占用，请先核对已有服务'
}

$archive = Get-VerifiedArtifact 'llama-b13880.zip' 'https://github.com/ggml-org/llama.cpp/releases/download/b13880/llama-b13880-bin-win-cpu-x64.zip' '7e68d505477f6389defca1a1108e3e2c513cdbce4ac6589070062e284c3c24f0'
$null = Get-VerifiedArtifact 'coder.gguf' 'https://huggingface.co/Qwen/Qwen2.5-Coder-1.5B-Instruct-GGUF/resolve/f86cb2c1fa58255f8052cc32aeede1b7482d4361/qwen2.5-coder-1.5b-instruct-q4_k_m.gguf' 'cc324af070c2ecbfd324a30884d2f951a7ff756aba85cb811a6ec436933bb046'
Expand-Archive -LiteralPath $archive -DestinationPath (Split-Path -Parent $server) -Force
$arguments = @('-m','coder.gguf','-a','pda-coder','--host','127.0.0.1','--port','18091','-c','4096','-t','6','-np','1','--no-webui','--log-disable')
$proc = Start-Process -WindowStyle Hidden -FilePath $server -WorkingDirectory $base -ArgumentList $arguments -RedirectStandardOutput (Join-Path $base 'server.out.log') -RedirectStandardError (Join-Path $base 'server.err.log') -PassThru
$proc.Id | Set-Content -Encoding ascii -LiteralPath $pidPath
$timer = [System.Diagnostics.Stopwatch]::StartNew()
while ($timer.Elapsed.TotalSeconds -lt 60) {
    if ($proc.HasExited) { throw '模型进程启动失败，请检查本机运行环境' }
    if (Test-LocalCoder) {
        Write-Output "模型已就绪 $api/v1"
        return
    }
    Start-Sleep -Seconds 1
}
throw '等待模型启动超时，请核对 llama.pid 和本机端口'
