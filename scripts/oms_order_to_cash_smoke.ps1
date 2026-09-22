param(
  [Parameter(Mandatory = $true)][string]$BaseUrl,
  [Parameter(Mandatory = $true)][string]$Token,
  [Parameter(Mandatory = $false)][string]$OrderNo,
  [Parameter(Mandatory = $false)][string]$InvoiceNo
)

$ErrorActionPreference = "Stop"

function Invoke-OmsApi {
  param(
    [Parameter(Mandatory = $true)][string]$Method,
    [Parameter(Mandatory = $true)][string]$Path,
    [object]$Body = $null,
    [hashtable]$ExtraHeaders = @{}
  )
  $headers = @{
    Authorization = "Bearer $Token"
    Accept = "application/json"
  }
  foreach ($key in $ExtraHeaders.Keys) {
    $headers[$key] = $ExtraHeaders[$key]
  }
  $uri = "$BaseUrl$Path"
  if ($null -eq $Body) {
    return Invoke-RestMethod -Method $Method -Uri $uri -Headers $headers
  }
  return Invoke-RestMethod -Method $Method -Uri $uri -Headers $headers -ContentType "application/json" -Body ($Body | ConvertTo-Json -Depth 12)
}

Write-Host "OMS order-to-cash smoke test"
Write-Host "BaseUrl: $BaseUrl"

if (-not $OrderNo) {
  Write-Host "SKIP create/ship SO: provide -OrderNo for an already shipped SO in staging."
  exit 2
}

$idem = "SMOKE-AR-INVOICE-$($OrderNo.ToUpperInvariant())"
Write-Host "Generate AR invoice for SO $OrderNo"
$generated = Invoke-OmsApi -Method "POST" -Path "/oms/billing/ar/invoices/generate" -Body @{ order_no = $OrderNo } -ExtraHeaders @{ "Idempotency-Key" = $idem }
$invoice = $generated.data
if (-not $invoice.invoice_no) {
  throw "Generate AR invoice did not return invoice_no"
}
Write-Host "Generated invoice: $($invoice.invoice_no)"

Write-Host "Retry same generate request to verify idempotency"
$retry = Invoke-OmsApi -Method "POST" -Path "/oms/billing/ar/invoices/generate" -Body @{ order_no = $OrderNo } -ExtraHeaders @{ "Idempotency-Key" = $idem }
if ($retry.data.invoice_no -ne $invoice.invoice_no) {
  throw "Retry returned different invoice: $($retry.data.invoice_no)"
}

$ref = if ($InvoiceNo) { $InvoiceNo } else { $invoice.invoice_no }
Write-Host "Open invoice detail $ref"
$detail = Invoke-OmsApi -Method "GET" -Path "/oms/billing/ar/invoices/$ref"
if (-not $detail.data.lines -or $detail.data.lines.Count -lt 1) {
  throw "Invoice detail has no product lines"
}

Write-Host "Approve invoice $ref"
$approved = Invoke-OmsApi -Method "POST" -Path "/oms/billing/ar/invoices/$ref/approve" -Body @{}
if ($approved.data.invoice_status -ne "APPROVED") {
  throw "Invoice was not approved. Status: $($approved.data.invoice_status)"
}

Write-Host "Reload approved invoice detail"
$approvedDetail = Invoke-OmsApi -Method "GET" -Path "/oms/billing/ar/invoices/$ref"
if (-not $approvedDetail.data.lines -or $approvedDetail.data.lines.Count -lt 1) {
  throw "Approved invoice detail lost product lines"
}

Write-Host "Download PDF"
$pdfPath = Join-Path $env:TEMP "$ref.pdf"
Invoke-WebRequest -Method "GET" -Uri "$BaseUrl/oms/billing/ar/invoices/$ref/pdf" -Headers @{ Authorization = "Bearer $Token" } -OutFile $pdfPath
if (-not (Test-Path $pdfPath) -or (Get-Item $pdfPath).Length -lt 1000) {
  throw "PDF download failed or file is too small"
}

Write-Host "PASS: invoice duplicate guard, approval line preservation, and PDF download verified."
Write-Host "PDF: $pdfPath"

