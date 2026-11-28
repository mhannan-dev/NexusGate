#Requires -Version 5.1
<#
.SYNOPSIS
Starts the gateway, management API and dashboard for local development.
.EXAMPLE
powershell -NoProfile -ExecutionPolicy Bypass -File ./run.ps1 -Seed
.EXAMPLE
./run.ps1 -Check
#>
[CmdletBinding()]
param(
    [string]$EnvFile = '',
    [ValidateRange(1, 65535)]
    [int]$DashboardPort = 3000,
    [switch]$SkipDatabase,
    [switch]$Seed,
    [switch]$Check
)

$ErrorActionPreference = 'Stop'
$previousProgressPreference = $ProgressPreference
$ProgressPreference = 'SilentlyContinue'
$script:dashboardPortWasSpecified = $PSBoundParameters.ContainsKey('DashboardPort')
$script:repoRoot = $PSScriptRoot
if (-not $EnvFile) { $EnvFile = Join-Path $script:repoRoot '.env' }
$script:originalEnvironment = @{}
$script:ownedProcesses = New-Object 'System.Collections.Generic.List[object]'

function Set-DevelopmentVariable([string]$Name, [string]$Value) {
    if (-not $script:originalEnvironment.ContainsKey($Name)) {
        $script:originalEnvironment[$Name] = [Environment]::GetEnvironmentVariable($Name, 'Process')
    }
    [Environment]::SetEnvironmentVariable($Name, $Value, 'Process')
}

function Restore-DevelopmentEnvironment {
    foreach ($name in $script:originalEnvironment.Keys) {
        [Environment]::SetEnvironmentVariable($name, $script:originalEnvironment[$name], 'Process')
    }
}

function Import-DevelopmentEnvironment([string]$Path) {
    if (-not (Test-Path -LiteralPath $Path -PathType Leaf)) { return }
    $lineNumber = 0
    foreach ($line in [IO.File]::ReadAllLines($Path)) {
        $lineNumber++
        if ($line -match '^\s*(#|$)') { continue }
        if ($line -notmatch '^\s*(?:export\s+)?(NEXUSGATE_[A-Z0-9_]+|COMPOSE_PROJECT_NAME)\s*=(.*)$') {
            throw "Unsupported .env assignment on line $lineNumber. Use NEXUSGATE_* or COMPOSE_PROJECT_NAME."
        }
        $name = $Matches[1]
        $value = $Matches[2].Trim()
        if ($value.StartsWith('"') -or $value.StartsWith("'")) {
            if ($value.Length -lt 2 -or $value[$value.Length - 1] -ne $value[0]) {
                throw "Unclosed .env quote on line $lineNumber."
            }
            $value = $value.Substring(1, $value.Length - 2)
        }
        else {
            $value = ($value -replace '\s+#.*$', '').Trim()
        }
        # Values are literal data, never evaluated or interpolated. Shell settings win.
        if ([string]::IsNullOrEmpty([Environment]::GetEnvironmentVariable($name, 'Process'))) {
            Set-DevelopmentVariable $name $value
        }
    }
}

function Get-DevelopmentSetting([string]$Name, [string]$Default) {
    $value = [Environment]::GetEnvironmentVariable($Name, 'Process')
    if ([string]::IsNullOrEmpty($value)) { return $Default }
    return $value
}

function Get-LoopbackEndpoint([string]$Address, [string]$Setting = 'NEXUSGATE_CP_ADDR') {
    if ($Address -notmatch '^(?:\[([^\]]+)\]|([^:]+)):([0-9]+)$') {
        throw "$Setting must be a numeric loopback IP and port, for example 127.0.0.1:8081."
    }
    $ipText = $Matches[1]
    if (-not $ipText) { $ipText = $Matches[2] }
    $port = 0
    $ip = $null
    if (-not [int]::TryParse($Matches[3], [ref]$port) -or $port -lt 1 -or $port -gt 65535 -or
        -not [Net.IPAddress]::TryParse($ipText, [ref]$ip) -or
        -not [Net.IPAddress]::IsLoopback($ip) -or $ip.IsIPv4MappedToIPv6) {
        throw "$Setting must use a numeric loopback IP and a port from 1 to 65535."
    }
    return [Net.IPEndPoint]::new($ip, $port)
}

function Assert-DevelopmentPort([Net.IPEndPoint]$Endpoint, [string]$Name) {
    $listener = [Net.Sockets.TcpListener]::new($Endpoint)
    $listener.Server.ExclusiveAddressUse = $true
    try { $listener.Start() }
    catch { throw "$Name port $($Endpoint.Port) is occupied. Leave its owner running; inspect it with Get-NetTCPConnection -LocalPort $($Endpoint.Port)." }
    finally { $listener.Stop() }
}

function Invoke-DevelopmentCommand([string]$FilePath, [string[]]$Arguments, [string]$Directory, [string]$Label) {
    Push-Location -LiteralPath $Directory
    $previousPreference = $ErrorActionPreference
    try {
        # Native stderr can contain ordinary Go/Docker progress on Windows PowerShell.
        $ErrorActionPreference = 'Continue'
        & $FilePath @Arguments
        $commandExitCode = $LASTEXITCODE
        if ($commandExitCode -ne 0) { throw "$Label failed (exit $commandExitCode)." }
    }
    finally {
        $ErrorActionPreference = $previousPreference
        Pop-Location
    }
}

function Start-DevelopmentProcess([string]$Name, [string]$FilePath, [string[]]$Arguments, [string]$Directory, [string]$LogDirectory) {
    $stdout = Join-Path $LogDirectory "$Name.stdout.log"
    $stderr = Join-Path $LogDirectory "$Name.stderr.log"
    $options = @{
        FilePath = $FilePath; WorkingDirectory = $Directory; WindowStyle = 'Hidden'
        PassThru = $true; RedirectStandardOutput = $stdout; RedirectStandardError = $stderr
    }
    if ($Arguments.Count -gt 0) { $options.ArgumentList = $Arguments }
    $process = Start-Process @options
    $script:ownedProcesses.Add([pscustomobject]@{
        Name = $Name; Process = $process; Logs = @($stdout, $stderr); Offsets = @{}
    })
}

function Write-DevelopmentLogs {
    foreach ($child in $script:ownedProcesses) {
        foreach ($path in $child.Logs) {
            if (-not (Test-Path -LiteralPath $path -PathType Leaf)) { continue }
            $stream = [IO.File]::Open($path, [IO.FileMode]::Open, [IO.FileAccess]::Read, [IO.FileShare]::ReadWrite)
            $reader = [IO.StreamReader]::new($stream, [Text.Encoding]::UTF8)
            try {
                if ($child.Offsets.ContainsKey($path)) { $null = $stream.Seek($child.Offsets[$path], [IO.SeekOrigin]::Begin) }
                $text = $reader.ReadToEnd()
                $child.Offsets[$path] = $stream.Position
                if ($text) {
                    foreach ($line in ($text.TrimEnd([char[]]"`r`n") -split "`r?`n")) {
                        Write-Host "[$($child.Name)] $line"
                    }
                }
            }
            finally { $reader.Dispose() }
        }
    }
}

function Stop-DevelopmentProcessTree($Process) {
    $Process.Refresh()
    if (-not $Process.HasExited) {
        # Every PID here was captured from Start-Process in this invocation.
        $previousPreference = $ErrorActionPreference
        try {
            # taskkill reports on stderr when the process ended after the check above; Windows
            # PowerShell 5.1 would turn that into an exception under ErrorActionPreference Stop.
            $ErrorActionPreference = 'Continue'
            & "$env:SystemRoot/System32/taskkill.exe" /PID $Process.Id /T /F 2>$null | Out-Null
            $killExitCode = $LASTEXITCODE
        }
        finally { $ErrorActionPreference = $previousPreference }
        $null = $Process.WaitForExit(5000)
        $Process.Refresh()
        if ($killExitCode -ne 0 -and -not $Process.HasExited) {
            throw "Could not stop owned process $($Process.Id)."
        }
    }
}

function Stop-DevelopmentProcesses {
    for ($index = $script:ownedProcesses.Count - 1; $index -ge 0; $index--) {
        try { Stop-DevelopmentProcessTree $script:ownedProcesses[$index].Process }
        catch { Write-Warning "Could not clean up $($script:ownedProcesses[$index].Name). Inspect this run's logs." }
    }
}

function Assert-DevelopmentProcesses {
    foreach ($child in $script:ownedProcesses) {
        $child.Process.Refresh()
        if ($child.Process.HasExited) {
            $exitDetail = ''
            if ($null -ne $child.Process.ExitCode) { $exitDetail = " (code $($child.Process.ExitCode))" }
            throw "$($child.Name) exited$exitDetail. See this run's log directory."
        }
    }
}

function Wait-DevelopmentReady([string]$Uri, [string]$Name) {
    $deadline = [DateTime]::UtcNow.AddSeconds(30)
    while ([DateTime]::UtcNow -lt $deadline) {
        Write-DevelopmentLogs
        Assert-DevelopmentProcesses
        try {
            $response = Invoke-WebRequest -Uri $Uri -UseBasicParsing -TimeoutSec 2
            if ($response.StatusCode -eq 200) { return }
        }
        catch { }
        Start-Sleep -Milliseconds 250
    }
    throw "$Name did not become ready within 30 seconds. See this run's logs."
}

function Wait-DevelopmentListener([Net.IPEndPoint]$Endpoint, [string]$Name) {
    # The gateway has no health endpoint yet; an accepted TCP connection means it loaded its
    # route file and is listening.
    $deadline = [DateTime]::UtcNow.AddSeconds(30)
    while ([DateTime]::UtcNow -lt $deadline) {
        Write-DevelopmentLogs
        Assert-DevelopmentProcesses
        $client = [Net.Sockets.TcpClient]::new($Endpoint.AddressFamily)
        try {
            $client.Connect($Endpoint)
            return
        }
        catch { }
        finally { $client.Dispose() }
        Start-Sleep -Milliseconds 250
    }
    throw "$Name did not start listening within 30 seconds. See this run's logs."
}

function New-DevelopmentViteConfig([string]$DashboardDirectory, [string]$RunDirectory) {
    $baseConfig = (Join-Path $DashboardDirectory 'vite.config.ts').Replace('\', '/') | ConvertTo-Json -Compress
    $cacheDirectory = (Join-Path $RunDirectory 'vite-cache').Replace('\', '/') | ConvertTo-Json -Compress
    $configPath = Join-Path $RunDirectory 'vite.config.mjs'
    # Vite stores its command lock under cacheDir. Each run gets both its own
    # optimizer cache and lock without disabling another server's lock checks.
    $source = @"
import original from $baseConfig;
export default async function runnerConfig(env) {
  const config = typeof original === "function" ? await original(env) : await original;
  return { ...config, cacheDir: $cacheDirectory };
}
"@
    [IO.File]::WriteAllText($configPath, $source)
    return $configPath
}

function Invoke-DevelopmentStack {
    Import-DevelopmentEnvironment $EnvFile
    if (-not $script:dashboardPortWasSpecified) {
        $configuredDashboardPort = 0
        if (-not [int]::TryParse((Get-DevelopmentSetting 'NEXUSGATE_DASHBOARD_PORT' ([string]$DashboardPort)), [ref]$configuredDashboardPort) -or
            $configuredDashboardPort -lt 1 -or $configuredDashboardPort -gt 65535) {
            throw 'NEXUSGATE_DASHBOARD_PORT must be from 1 to 65535.'
        }
        $script:DashboardPort = $configuredDashboardPort
    }
    $commands = @('go', 'node', 'npm.cmd')
    if (-not $SkipDatabase) { $commands += 'docker' }
    foreach ($command in $commands) {
        if (-not (Get-Command $command -CommandType Application -ErrorAction SilentlyContinue)) {
            throw "Required command '$command' is unavailable on PATH."
        }
    }
    $project = Get-DevelopmentSetting 'COMPOSE_PROJECT_NAME' 'nexusgate-dev'
    if ($project -cnotmatch '^[a-z0-9][a-z0-9_-]*$') { throw 'COMPOSE_PROJECT_NAME must be a lowercase Compose project name.' }
    $databasePort = 0
    if (-not [int]::TryParse((Get-DevelopmentSetting 'NEXUSGATE_POSTGRES_PORT' '55432'), [ref]$databasePort) -or
        $databasePort -lt 1 -or $databasePort -gt 65535) { throw 'NEXUSGATE_POSTGRES_PORT must be from 1 to 65535.' }
    $apiAddress = Get-DevelopmentSetting 'NEXUSGATE_CP_ADDR' '127.0.0.1:8081'
    $apiEndpoint = Get-LoopbackEndpoint $apiAddress
    $gatewayAddress = Get-DevelopmentSetting 'NEXUSGATE_LISTEN_ADDR' '127.0.0.1:8080'
    $gatewayEndpoint = Get-LoopbackEndpoint $gatewayAddress 'NEXUSGATE_LISTEN_ADDR'
    $ports = @($gatewayEndpoint.Port, $apiEndpoint.Port, $DashboardPort)
    if (-not $SkipDatabase) { $ports += $databasePort }
    if (@($ports | Select-Object -Unique).Count -ne $ports.Count) {
        throw 'Gateway, management API, dashboard and PostgreSQL must use distinct ports.'
    }
    if ($SkipDatabase -and -not $env:NEXUSGATE_DATABASE_URL) { throw '-SkipDatabase requires NEXUSGATE_DATABASE_URL.' }
    Set-DevelopmentVariable 'COMPOSE_PROJECT_NAME' $project
    Set-DevelopmentVariable 'NEXUSGATE_POSTGRES_PORT' ([string]$databasePort)
    Set-DevelopmentVariable 'NEXUSGATE_CP_ADDR' $apiAddress
    Set-DevelopmentVariable 'NEXUSGATE_DATABASE_URL' (Get-DevelopmentSetting 'NEXUSGATE_DATABASE_URL' "postgres://nexusgate:nexusgate@127.0.0.1:$databasePort/nexusgate?sslmode=disable")
    Set-DevelopmentVariable 'NEXUSGATE_LISTEN_ADDR' $gatewayAddress
    $routeFile = Get-DevelopmentSetting 'NEXUSGATE_CONFIG' 'services/gateway/routes.example.json'
    if (-not [IO.Path]::IsPathRooted($routeFile)) { $routeFile = Join-Path $script:repoRoot $routeFile }
    if (-not (Test-Path -LiteralPath $routeFile -PathType Leaf)) { throw 'NEXUSGATE_CONFIG must name an existing gateway JSON route file.' }
    try { $null = Get-Content -LiteralPath $routeFile -Raw | ConvertFrom-Json }
    catch { throw 'NEXUSGATE_CONFIG is not valid JSON.' }
    Set-DevelopmentVariable 'NEXUSGATE_CONFIG' $routeFile
    if ($env:NEXUSGATE_JWT_SECRET -and ($env:NEXUSGATE_JWT_SECRET.Length -lt 32 -or @($env:NEXUSGATE_JWT_SECRET.ToCharArray() | Select-Object -Unique).Count -lt 10)) {
        throw 'NEXUSGATE_JWT_SECRET must contain at least 32 characters and 10 distinct characters.'
    }
    if ($Check) {
        Write-Host 'Configuration and prerequisites passed. No builds, installs, Docker commands or servers were started.'
        return
    }
    Assert-DevelopmentPort $gatewayEndpoint 'Gateway'
    Assert-DevelopmentPort $apiEndpoint 'Management API'
    Assert-DevelopmentPort (Get-LoopbackEndpoint "127.0.0.1:$DashboardPort") 'Dashboard'
    if (-not $env:NEXUSGATE_JWT_SECRET) {
        $random = [Security.Cryptography.RandomNumberGenerator]::Create()
        try {
            $bytes = New-Object byte[] 48
            $random.GetBytes($bytes)
            Set-DevelopmentVariable 'NEXUSGATE_JWT_SECRET' ([Convert]::ToBase64String($bytes))
        }
        finally { $random.Dispose() }
        Write-Host 'Using a temporary JWT secret. Set NEXUSGATE_JWT_SECRET in .env to retain sessions across restarts.'
    }
    $apiDirectory = Join-Path $script:repoRoot 'services/management-api'
    $apiCommand = './cmd/management-api'
    if (-not (Test-Path -LiteralPath (Join-Path $apiDirectory 'go.mod'))) {
        $apiDirectory = Join-Path $script:repoRoot 'services/control-plane'
        $apiCommand = './cmd/control-plane'
    }
    $gatewayDirectory = Join-Path $script:repoRoot 'services/gateway'
    $dashboardDirectory = Join-Path $script:repoRoot 'apps/dashboard'
    $viteEntry = Join-Path $dashboardDirectory 'node_modules/vite/bin/vite.js'
    $runDirectory = Join-Path $script:repoRoot ('tmp/dev-runner/' + [Guid]::NewGuid().ToString('N'))
    New-Item -ItemType Directory -Path $runDirectory -Force | Out-Null
    Write-Host "Logs and binaries: $runDirectory"
    if (-not (Test-Path -LiteralPath $viteEntry -PathType Leaf)) {
        Invoke-DevelopmentCommand 'npm.cmd' @('ci') $dashboardDirectory 'Dashboard dependency installation'
    }
    $apiBinary = Join-Path $runDirectory 'management-api.exe'
    $gatewayBinary = Join-Path $runDirectory 'gateway.exe'
    Invoke-DevelopmentCommand 'go' @('build', '-o', $apiBinary, $apiCommand) $apiDirectory 'Management API build'
    Invoke-DevelopmentCommand 'go' @('build', '-o', $gatewayBinary, './cmd/gateway') $gatewayDirectory 'Gateway build'
    if (-not $SkipDatabase) {
        Invoke-DevelopmentCommand 'docker' @('compose', '-f', (Join-Path $script:repoRoot 'compose.yml'), '-p', $project, '--progress', 'plain', 'up', '-d', '--wait', 'postgres') $script:repoRoot 'PostgreSQL startup'
    }
    Invoke-DevelopmentCommand $apiBinary @('migrate') $apiDirectory 'Database migration'
    if ($Seed) { Invoke-DevelopmentCommand $apiBinary @('seed') $apiDirectory 'Admin seeding' }
    Start-DevelopmentProcess 'management-api' $apiBinary @('serve') $apiDirectory $runDirectory
    Wait-DevelopmentReady "http://$apiAddress/health/live" 'Management API'
    Start-DevelopmentProcess 'gateway' $gatewayBinary @() $gatewayDirectory $runDirectory
    Wait-DevelopmentListener $gatewayEndpoint 'Gateway'
    $viteConfig = New-DevelopmentViteConfig $dashboardDirectory $runDirectory
    Start-DevelopmentProcess 'dashboard' (Get-Command node -CommandType Application).Source @(('"{0}"' -f $viteEntry), '--config', ('"{0}"' -f $viteConfig), '--host', '127.0.0.1', '--port', [string]$DashboardPort, '--strictPort') $dashboardDirectory $runDirectory
    Wait-DevelopmentReady "http://127.0.0.1:$DashboardPort/" 'Dashboard'
    Write-Host "Gateway: http://$gatewayAddress | API: http://$apiAddress | Dashboard: http://127.0.0.1:$DashboardPort"
    Write-Host "Press Ctrl+C to stop this run's servers. PostgreSQL project '$project' will stay running."
    while ($true) {
        Write-DevelopmentLogs
        Assert-DevelopmentProcesses
        Start-Sleep -Milliseconds 500
    }
}

$runnerExitCode = 0
try { Invoke-DevelopmentStack }
catch {
    [Console]::Error.WriteLine($_.Exception.Message)
    $runnerExitCode = 1
}
finally {
    try {
        Stop-DevelopmentProcesses
        Write-DevelopmentLogs
    }
    finally {
        Restore-DevelopmentEnvironment
        $ProgressPreference = $previousProgressPreference
    }
}
exit $runnerExitCode
