# Dependency-free checks. Native commands and process startup are mocked; the only
# socket test binds its own ephemeral loopback port.
#Requires -Version 5.1
$ErrorActionPreference = 'Stop'
$previousProgressPreference = $ProgressPreference
$root = [IO.Path]::GetFullPath((Join-Path $PSScriptRoot '../..'))
$tokens = $null
$errors = $null
$ast = [Management.Automation.Language.Parser]::ParseFile((Join-Path $root 'run.ps1'), [ref]$tokens, [ref]$errors)
if ($errors.Count) { throw ($errors | Out-String) }
foreach ($definition in $ast.FindAll({ param($node) $node -is [Management.Automation.Language.FunctionDefinitionAst] }, $false)) {
    Invoke-Expression $definition.Extent.Text
}
$cleanupBlock = @($ast.EndBlock.Statements | Where-Object { $_ -is [Management.Automation.Language.TryStatementAst] })[-1].Extent.Text
$fixture = Join-Path $root ('tmp/runner-tests-' + [Guid]::NewGuid().ToString('N'))
New-Item -ItemType Directory -Path (Join-Path $fixture 'services/gateway') -Force | Out-Null
Set-Content -LiteralPath (Join-Path $fixture 'services/gateway/routes.example.json') -Value '{"routes":[]}'
$script:repoRoot = $fixture
$savedEnvironment = @{}
Get-ChildItem Env: | Where-Object { $_.Name -like 'NEXUSGATE_*' -or $_.Name -eq 'COMPOSE_PROJECT_NAME' } | ForEach-Object {
    $savedEnvironment[$_.Name] = $_.Value
    [Environment]::SetEnvironmentVariable($_.Name, $null, 'Process')
}

function Assert-True([bool]$Condition, [string]$Message) {
    if (-not $Condition) { throw $Message }
}
function Assert-Throws([scriptblock]$Action, [string]$Pattern) {
    try { & $Action }
    catch {
        if ($_.Exception.Message -like $Pattern) { return }
        throw
    }
    throw "Expected failure matching $Pattern."
}
function Reset-RunnerTest {
    Restore-DevelopmentEnvironment
    $script:originalEnvironment = @{}
    $script:ownedProcesses = New-Object 'System.Collections.Generic.List[object]'
    $script:nativeCalls = New-Object 'System.Collections.Generic.List[object]'
    $script:stopped = New-Object 'System.Collections.Generic.List[int]'
    $script:scenario = ''
    $script:runnerExitCode = 0
    $script:EnvFile = Join-Path $fixture 'missing.env'
    $script:DashboardPort = 31001
    $script:dashboardPortWasSpecified = $false
    $script:SkipDatabase = $true
    $script:Seed = $false
    $script:Check = $true
    Set-DevelopmentVariable 'NEXUSGATE_DATABASE_URL' 'postgres://synthetic@127.0.0.1/test'
    Set-DevelopmentVariable 'NEXUSGATE_CP_ADDR' '127.0.0.1:31002'
    Set-DevelopmentVariable 'NEXUSGATE_LISTEN_ADDR' '127.0.0.1:31003'
}

try {
    $script:originalEnvironment = @{}
    $script:ownedProcesses = New-Object 'System.Collections.Generic.List[object]'
    $envPath = Join-Path $fixture 'literal.env'
    Set-Content -LiteralPath $envPath -Value @('NEXUSGATE_TEST_LITERAL="$(not-executed)"', 'NEXUSGATE_CP_ADDR=127.0.0.1:31004')
    Set-DevelopmentVariable 'NEXUSGATE_CP_ADDR' '127.0.0.1:31005'
    Import-DevelopmentEnvironment $envPath
    Assert-True ($env:NEXUSGATE_TEST_LITERAL -eq '$(not-executed)') 'Dotenv evaluated a literal value.'
    Assert-True ($env:NEXUSGATE_CP_ADDR -eq '127.0.0.1:31005') 'Dotenv overwrote a shell setting.'
    Restore-DevelopmentEnvironment
    Assert-True (-not $env:NEXUSGATE_TEST_LITERAL) 'Dotenv state was not restored.'
    Set-Content -LiteralPath $envPath -Value 'PATH=unsafe'
    Assert-Throws { Import-DevelopmentEnvironment $envPath } '*Unsupported .env assignment*'
    Set-Content -LiteralPath $envPath -Value 'NEXUSGATE_TEST_LITERAL="unclosed'
    Assert-Throws { Import-DevelopmentEnvironment $envPath } '*Unclosed .env quote*'
    Write-Output 'PASS dotenv: literal values, shell precedence, restoration, invalid assignments/quotes'

    foreach ($address in @('0.0.0.0:8101', 'localhost:8101', '127.0.0.1:70000', '[::ffff:127.0.0.1]:8101', '127.0.0.1')) {
        Assert-Throws { Get-LoopbackEndpoint $address } '*must*'
    }
    $listener = [Net.Sockets.TcpListener]::new([Net.IPAddress]::Loopback, 0)
    $listener.Start()
    try {
        Assert-Throws { Assert-DevelopmentPort $listener.LocalEndpoint 'Test' } '*occupied*'
        Assert-True $listener.Server.IsBound 'Port check disturbed the existing listener.'
    }
    finally { $listener.Stop() }
    Write-Output 'PASS endpoints: invalid/non-loopback addresses rejected; occupied listener left intact'

    # A child that exits between the HasExited check and taskkill makes taskkill write to stderr.
    # Windows PIDs are multiples of 4, so PID 3 never names a real process.
    $vanished = [pscustomobject]@{ Id = 3; HasExited = $false; Checks = 0 }
    $vanished | Add-Member -MemberType ScriptMethod -Name Refresh -Value { $this.Checks++; if ($this.Checks -gt 1) { $this.HasExited = $true } }
    $vanished | Add-Member -MemberType ScriptMethod -Name WaitForExit -Value { param($Milliseconds) return $true }
    $ErrorActionPreference = 'Stop'
    Stop-DevelopmentProcessTree $vanished
    Assert-True $vanished.HasExited 'Cleanup did not re-check a process that exited during taskkill.'
    Write-Output 'PASS cleanup: a child that exits during taskkill does not raise a false cleanup failure'

    # All orchestration tests below simulate external resources.
    function Get-Command { param($Name, $CommandType, $ErrorAction) return [pscustomobject]@{ Source = 'node.exe' } }
    function Assert-DevelopmentPort { param($Endpoint, $Name) }
    function Invoke-DevelopmentCommand {
        param($FilePath, $Arguments, $Directory, $Label)
        $script:nativeCalls.Add([pscustomobject]@{ FilePath = $FilePath; Arguments = $Arguments; Label = $Label })
    }
    function Start-DevelopmentProcess {
        param($Name, $FilePath, $Arguments, $Directory, $LogDirectory)
        $process = [pscustomobject]@{ Id = (1000 + $script:ownedProcesses.Count); HasExited = $false; ExitCode = 0 }
        $process | Add-Member -MemberType ScriptMethod -Name Refresh -Value { }
        $script:ownedProcesses.Add([pscustomobject]@{ Name = $Name; Process = $process; Logs = @(); Offsets = @{} })
    }
    function Stop-DevelopmentProcessTree {
        param($Process)
        if (-not $Process.HasExited) { $script:stopped.Add($Process.Id); $Process.HasExited = $true }
    }
    function Write-DevelopmentLogs { }
    function Wait-DevelopmentListener { param($Endpoint, $Name) }
    function Wait-DevelopmentReady {
        param($Uri, $Name)
        if ($Name -eq 'Dashboard' -and $script:scenario -eq 'startup failure') { throw 'synthetic startup failure' }
        if ($Name -eq 'Dashboard' -and $script:scenario -eq 'child exit') {
            $script:ownedProcesses[1].Process.HasExited = $true
            $script:ownedProcesses[1].Process.ExitCode = $null
        }
    }

    Reset-RunnerTest
    Invoke-Expression $cleanupBlock
    Assert-True ($runnerExitCode -eq 0 -and $script:nativeCalls.Count -eq 0 -and $script:ownedProcesses.Count -eq 0) 'Preflight started external work.'
    Write-Output 'PASS preflight: no native commands, builds, installs, containers or child processes'

    Reset-RunnerTest
    Set-DevelopmentVariable 'NEXUSGATE_DASHBOARD_PORT' '31006'
    Invoke-Expression $cleanupBlock
    Assert-True ($script:DashboardPort -eq 31006) 'Dashboard environment setting was ignored.'
    Reset-RunnerTest
    $script:dashboardPortWasSpecified = $true
    Set-DevelopmentVariable 'NEXUSGATE_DASHBOARD_PORT' '31006'
    Invoke-Expression $cleanupBlock
    Assert-True ($script:DashboardPort -eq 31001) 'Dashboard environment setting overrode the explicit parameter.'
    Write-Output 'PASS dashboard port: environment default supported; explicit parameter wins'

    Reset-RunnerTest
    Set-DevelopmentVariable 'NEXUSGATE_CP_ADDR' '127.0.0.1:31001'
    Assert-Throws { Invoke-DevelopmentStack } '*distinct ports*'
    Restore-DevelopmentEnvironment
    Reset-RunnerTest
    $script:SkipDatabase = $false
    Set-DevelopmentVariable 'NEXUSGATE_POSTGRES_PORT' '31002'
    Assert-Throws { Invoke-DevelopmentStack } '*distinct ports*'
    Restore-DevelopmentEnvironment
    Reset-RunnerTest
    Set-DevelopmentVariable 'NEXUSGATE_DATABASE_URL' ''
    Assert-Throws { Invoke-DevelopmentStack } '*SkipDatabase requires*'
    Restore-DevelopmentEnvironment
    Write-Output 'PASS configuration: duplicate service or PostgreSQL ports and missing external database rejected'

    foreach ($testScenario in @('startup failure', 'child exit')) {
        Reset-RunnerTest
        $script:Check = $false
        $script:SkipDatabase = $false
        $script:scenario = $testScenario
        Invoke-Expression $cleanupBlock
        Assert-True ($runnerExitCode -eq 1 -and $script:ownedProcesses.Count -eq 3) 'Failure did not propagate from the foreground runner.'
        Assert-True (@($script:ownedProcesses | Where-Object { -not $_.Process.HasExited }).Count -eq 0) 'Failure left an owned process running.'
        Assert-True (@($script:stopped | Where-Object { $_ -lt 1000 -or $_ -gt 1002 }).Count -eq 0) 'Cleanup targeted a process it did not start.'
        $dockerCalls = @($script:nativeCalls | Where-Object { $_.FilePath -eq 'docker' })
        Assert-True ($dockerCalls.Count -eq 1 -and $dockerCalls[0].Arguments -contains '-p' -and $dockerCalls[0].Arguments -contains 'up') 'Compose project was not explicit or cleanup changed containers.'
        Write-Output "PASS $testScenario`: owned processes cleaned, failure exit retained, Compose project isolated"
    }
    Write-Output 'All runner checks passed.'
}
finally {
    Restore-DevelopmentEnvironment
    Get-ChildItem Env: | Where-Object { $_.Name -like 'NEXUSGATE_*' -or $_.Name -eq 'COMPOSE_PROJECT_NAME' } | ForEach-Object {
        [Environment]::SetEnvironmentVariable($_.Name, $null, 'Process')
    }
    foreach ($name in $savedEnvironment.Keys) { [Environment]::SetEnvironmentVariable($name, $savedEnvironment[$name], 'Process') }
}
