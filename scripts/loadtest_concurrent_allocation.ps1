param(
    [string]$BaseUrl = "http://localhost:8080/api/v1",
    [Parameter(Mandatory = $true)]
    [string]$BearerToken,
    [Parameter(Mandatory = $true)]
    [string]$PayloadPath,
    [string]$Endpoint = "/outbound/allocate",
    [int]$Concurrency = 25,
    [int]$Requests = 100,
    [string]$WarehouseId = ""
)

$payload = Get-Content -LiteralPath $PayloadPath -Raw
$uri = "$BaseUrl$Endpoint"
$headers = @{
    Authorization = "Bearer $BearerToken"
    "Content-Type" = "application/json"
}
if ($WarehouseId -ne "") {
    $headers["X-Warehouse-ID"] = $WarehouseId
}

$started = Get-Date
$jobs = 1..$Requests | ForEach-Object {
    $i = $_
    Start-ThreadJob -ThrottleLimit $Concurrency -ScriptBlock {
        param($Uri, $Headers, $Payload, $Index)
        $requestHeaders = @{}
        foreach ($key in $Headers.Keys) {
            $requestHeaders[$key] = $Headers[$key]
        }
        $requestHeaders["Idempotency-Key"] = "loadtest-allocation-$Index-$([guid]::NewGuid())"
        $sw = [System.Diagnostics.Stopwatch]::StartNew()
        try {
            $response = Invoke-WebRequest -Method Post -Uri $Uri -Headers $requestHeaders -Body $Payload -UseBasicParsing
            $sw.Stop()
            [pscustomobject]@{ status = [int]$response.StatusCode; ms = $sw.ElapsedMilliseconds; error = "" }
        } catch {
            $sw.Stop()
            $status = 0
            if ($_.Exception.Response -and $_.Exception.Response.StatusCode) {
                $status = [int]$_.Exception.Response.StatusCode
            }
            [pscustomobject]@{ status = $status; ms = $sw.ElapsedMilliseconds; error = $_.Exception.Message }
        }
    } -ArgumentList $uri, $headers, $payload, $i
}

$results = $jobs | Receive-Job -Wait -AutoRemoveJob
$duration = ((Get-Date) - $started).TotalSeconds

$results |
    Group-Object status |
    Sort-Object Name |
    Select-Object @{Name = "status"; Expression = { $_.Name }}, @{Name = "count"; Expression = { $_.Count }} |
    Format-Table -AutoSize

$latencies = $results | Where-Object { $_.ms -gt 0 } | Sort-Object ms
$count = $latencies.Count
if ($count -gt 0) {
    $p50 = $latencies[[Math]::Floor(($count - 1) * 0.50)].ms
    $p95 = $latencies[[Math]::Floor(($count - 1) * 0.95)].ms
    $p99 = $latencies[[Math]::Floor(($count - 1) * 0.99)].ms
    Write-Host "requests=$Requests concurrency=$Concurrency duration_seconds=$([Math]::Round($duration, 2)) p50_ms=$p50 p95_ms=$p95 p99_ms=$p99"
}
