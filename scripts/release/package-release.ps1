param(
    [string]$ProjectRoot = (Resolve-Path (Join-Path $PSScriptRoot "..\..")).Path,
    [string]$OutputRoot = "Z:\ssh-gui-release",
    [string]$PackageName = ("ssh-gui-" + (Get-Date -Format "yyyyMMdd-HHmmss"))
)

$ErrorActionPreference = "Stop"

if (-not (Test-Path $OutputRoot)) {
    New-Item -ItemType Directory -Path $OutputRoot -Force | Out-Null
}

$exePath = Join-Path $ProjectRoot "app.exe"
$configDir = Join-Path $ProjectRoot "configs"
$remoteScriptsDir = Join-Path $ProjectRoot "scripts\remote"
$hostsExamplePath = Join-Path $ProjectRoot "hosts.example.yaml"

foreach ($requiredPath in @($exePath, $configDir, $remoteScriptsDir, $hostsExamplePath)) {
    if (-not (Test-Path $requiredPath)) {
        throw "缺少发布文件：$requiredPath"
    }
}

$stageDir = Join-Path $OutputRoot $PackageName
$zipPath = Join-Path $OutputRoot ($PackageName + ".zip")

if (Test-Path $stageDir) {
    Remove-Item -Path $stageDir -Recurse -Force
}

if (Test-Path $zipPath) {
    Remove-Item -Path $zipPath -Force
}

New-Item -ItemType Directory -Path $stageDir | Out-Null

Copy-Item -Path $exePath -Destination (Join-Path $stageDir "app.exe")
Copy-Item -Path $configDir -Destination (Join-Path $stageDir "configs") -Recurse
New-Item -ItemType Directory -Path (Join-Path $stageDir "scripts") | Out-Null
Copy-Item -Path $remoteScriptsDir -Destination (Join-Path $stageDir "scripts\remote") -Recurse
Copy-Item -Path $hostsExamplePath -Destination (Join-Path $stageDir "hosts.yaml")

$readmePath = Join-Path $stageDir "README-运行说明.txt"
@"
运行目录结构：
  app.exe
  hosts.yaml
  configs\
  scripts\

默认启动方法：
  .\app.exe

说明：
  1. 当前包里的 hosts.yaml 来自 hosts.example.yaml，请先改成你自己的主机信息。
  2. configs\app.yaml 默认会读取同目录下的 hosts.yaml。
  3. 前端静态文件已经内嵌进 app.exe，不再依赖单独的 web\ 目录。
"@ | Set-Content -Path $readmePath -Encoding UTF8

Compress-Archive -Path (Join-Path $stageDir "*") -DestinationPath $zipPath -Force

Write-Host "发布目录：" $stageDir
Write-Host "压缩包：" $zipPath
