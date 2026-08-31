[CmdletBinding()]
param(
    [string]$BaseUrl = 'http://127.0.0.1:3000',
    [Parameter(Mandatory = $true)][string]$Username,
    [Parameter(Mandatory = $true)][string]$Password
)

$ErrorActionPreference = 'Stop'
$BaseUrl = $BaseUrl.TrimEnd('/')
$results = [System.Collections.Generic.List[object]]::new()

function Test-Endpoint {
    param(
        [string]$Name,
        [string]$Method = 'Get',
        [string]$Path,
        [hashtable]$Headers = @{},
        [object]$Body = $null,
        [int[]]$ExpectedStatus = @(200)
    )

    try {
        $params = @{
            Method = $Method
            Uri = "$BaseUrl$Path"
            Headers = $Headers
            UseBasicParsing = $true
        }
        if ($null -ne $Body) {
            $params.ContentType = 'application/json'
            $params.Body = ($Body | ConvertTo-Json -Depth 10 -Compress)
        }
        $response = Invoke-WebRequest @params
        $json = $null
        try { $json = $response.Content | ConvertFrom-Json } catch { }
        $success = ($null -eq $json -or $json.success -eq $true)
        $passed = ($ExpectedStatus -contains [int]$response.StatusCode) -and $success
        $results.Add([pscustomobject]@{ Name = $Name; Status = $response.StatusCode; Passed = $passed })
        if (-not $passed) { throw '接口返回 success=false 或状态码不符合预期' }
        return $json
    } catch {
        $results.Add([pscustomobject]@{ Name = $Name; Status = 'ERROR'; Passed = $false })
        throw "[$Name] $($_.Exception.Message)"
    }
}

Test-Endpoint -Name '首页' -Path '/' | Out-Null
$status = Test-Endpoint -Name '状态接口' -Path '/api/status'
$setup = Test-Endpoint -Name '初始化状态' -Path '/api/setup'
if ($status.data.setup -ne $true -or $setup.data.status -ne $true) {
    throw '系统尚未完成初始化，请先打开首页完成初始化向导。'
}

$login = Test-Endpoint -Name '管理员登录' -Method Post -Path '/api/user/login' -Body @{ username = $Username; password = $Password }
if ([string]::IsNullOrWhiteSpace($login.data.access_token)) { throw '登录成功但未返回 access_token' }
$headers = @{ Authorization = "Bearer $($login.data.access_token)" }

$authTests = @(
    @('当前用户', '/api/user/self'),
    @('用户模型', '/api/user/models'),
    @('登录会话', '/api/user/sessions'),
    @('用户分组', '/api/user/groups'),
    @('渠道列表', '/api/channel/'),
    @('令牌列表', '/api/token/'),
    @('日志统计', '/api/log/stat'),
    @('系统选项', '/api/option/'),
    @('性能统计', '/api/performance/stats'),
    @('系统实例', '/api/system-info/instances'),
    @('任务插件选项', '/api/task_plugin_options'),
    @('订阅计划', '/api/subscription/plans')
)
foreach ($test in $authTests) {
    Test-Endpoint -Name $test[0] -Path $test[1] -Headers $headers | Out-Null
}

$passed = @($results | Where-Object Passed).Count
$total = $results.Count
$results | Format-Table -AutoSize
Write-Output "通过: $passed/$total"
if ($passed -ne $total) { exit 1 }
