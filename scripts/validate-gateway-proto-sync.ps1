# GATEWAY-PROTO SYNCHRONIZATION VALIDATION
# ==========================================

Write-Host "🔍 VALIDATING GATEWAY-PROTO SYNCHRONIZATION..." -ForegroundColor Cyan
Write-Host ""

# Check 1: Verify all gateway selectors have corresponding proto methods
Write-Host "✅ CHECKING GATEWAY ENDPOINTS vs PROTO METHODS" -ForegroundColor Green
$gatewayFile = "contract\gateway_rusunawa.yaml"
$protoFile = "contract\rusunawa.proto"

if (!(Test-Path $gatewayFile)) {
    Write-Host "❌ Gateway file not found: $gatewayFile" -ForegroundColor Red
    exit 1
}

if (!(Test-Path $protoFile)) {
    Write-Host "❌ Proto file not found: $protoFile" -ForegroundColor Red
    exit 1
}

# Extract issue service selectors from gateway
$gatewayContent = Get-Content $gatewayFile -Raw
$issueSelectors = $gatewayContent | Select-String "selector: base\.IssueService\.(\w+)" -AllMatches | ForEach-Object { $_.Matches.Groups[1].Value }

Write-Host "📊 Found $($issueSelectors.Count) IssueService endpoints in gateway:"
$issueSelectors | ForEach-Object { Write-Host "   - $_" -ForegroundColor Yellow }
Write-Host ""

# Extract RPC methods from proto
$protoContent = Get-Content $protoFile -Raw
$rpcMethods = $protoContent | Select-String "rpc (\w+)\(" -AllMatches | Where-Object { $_.Line -match "IssueService" -or ($_.LineNumber -gt ($protoContent | Select-String "service IssueService" | Select-Object -First 1).LineNumber -and $_.LineNumber -lt ($protoContent | Select-String "^}" | Where-Object { $_.LineNumber -gt ($protoContent | Select-String "service IssueService" | Select-Object -First 1).LineNumber } | Select-Object -First 1).LineNumber) } | ForEach-Object { $_.Matches.Groups[1].Value }

Write-Host "📊 Found $($rpcMethods.Count) RPC methods in IssueService proto:"
$rpcMethods | ForEach-Object { Write-Host "   - $_" -ForegroundColor Yellow }
Write-Host ""

# Check for mismatches
$missingInProto = $issueSelectors | Where-Object { $_ -notin $rpcMethods }
$missingInGateway = $rpcMethods | Where-Object { $_ -notin $issueSelectors }

if ($missingInProto.Count -gt 0) {
    Write-Host "❌ MISSING IN PROTO:" -ForegroundColor Red
    $missingInProto | ForEach-Object { Write-Host "   - $_" -ForegroundColor Red }
} else {
    Write-Host "✅ All gateway selectors found in proto" -ForegroundColor Green
}

if ($missingInGateway.Count -gt 0) {
    Write-Host "⚠️  MISSING IN GATEWAY:" -ForegroundColor Yellow
    $missingInGateway | ForEach-Object { Write-Host "   - $_" -ForegroundColor Yellow }
    Write-Host "   (This is OK - not all RPC methods need HTTP endpoints)" -ForegroundColor Gray
} else {
    Write-Host "✅ All proto methods have gateway endpoints" -ForegroundColor Green
}

Write-Host ""

# Check 2: Verify enhanced features are present
Write-Host "✅ CHECKING ENHANCED FEATURES" -ForegroundColor Green

$enhancedFeatures = @(
    "UploadIssueAttachment",
    "GetIssueAttachments", 
    "AddIssueComment",
    "GetIssueStatusHistory",
    "AssignIssue",
    "GetIssueAnalytics",
    "VerifyIssueCompletion"
)

$foundFeatures = $enhancedFeatures | Where-Object { $_ -in $rpcMethods }
Write-Host "📊 Enhanced features found: $($foundFeatures.Count)/$($enhancedFeatures.Count)"
$foundFeatures | ForEach-Object { Write-Host "   ✅ $_" -ForegroundColor Green }

$missingFeatures = $enhancedFeatures | Where-Object { $_ -notin $rpcMethods }
if ($missingFeatures.Count -gt 0) {
    Write-Host "❌ Missing enhanced features:" -ForegroundColor Red
    $missingFeatures | ForEach-Object { Write-Host "   - $_" -ForegroundColor Red }
}

Write-Host ""

# Check 3: Verify data structures
Write-Host "✅ CHECKING ENHANCED DATA STRUCTURES" -ForegroundColor Green

$enhancedStructures = @(
    "EnhancedIssue",
    "IssueAttachment",
    "IssueComment", 
    "IssueStatusHistory",
    "IssueAnalytics",
    "IssuePerformanceDashboard"
)

$foundStructures = @()
foreach ($structure in $enhancedStructures) {
    if ($protoContent -match "message $structure") {
        $foundStructures += $structure
        Write-Host "   ✅ $structure" -ForegroundColor Green
    } else {
        Write-Host "   ❌ $structure" -ForegroundColor Red
    }
}

Write-Host "📊 Enhanced structures found: $($foundStructures.Count)/$($enhancedStructures.Count)"
Write-Host ""

# Check 4: Verify backward compatibility
Write-Host "✅ CHECKING BACKWARD COMPATIBILITY" -ForegroundColor Green

$legacySupport = @(
    @{ Feature = "GetIssueImage RPC"; Pattern = "rpc GetIssueImage" },
    @{ Feature = "Legacy Issue message"; Pattern = "message Issue \{" },
    @{ Feature = "Deprecated fields in EnhancedIssue"; Pattern = "image_file_url.*DEPRECATED" }
)

foreach ($check in $legacySupport) {
    if ($protoContent -match $check.Pattern) {
        Write-Host "   ✅ $($check.Feature)" -ForegroundColor Green
    } else {
        Write-Host "   ⚠️  $($check.Feature)" -ForegroundColor Yellow
    }
}

Write-Host ""

# Summary
Write-Host "🎯 SYNCHRONIZATION SUMMARY" -ForegroundColor Cyan
Write-Host "=========================" -ForegroundColor Cyan
Write-Host "Gateway Endpoints: $($issueSelectors.Count)" -ForegroundColor White
Write-Host "Proto RPC Methods: $($rpcMethods.Count)" -ForegroundColor White
Write-Host "Enhanced Features: $($foundFeatures.Count)/$($enhancedFeatures.Count)" -ForegroundColor White
Write-Host "Enhanced Structures: $($foundStructures.Count)/$($enhancedStructures.Count)" -ForegroundColor White

if ($missingInProto.Count -eq 0 -and $foundFeatures.Count -eq $enhancedFeatures.Count -and $foundStructures.Count -eq $enhancedStructures.Count) {
    Write-Host ""
    Write-Host "🎉 SYNCHRONIZATION COMPLETE!" -ForegroundColor Green
    Write-Host "Ready for backend implementation phase." -ForegroundColor Green
} else {
    Write-Host ""
    Write-Host "⚠️  SYNCHRONIZATION ISSUES DETECTED" -ForegroundColor Yellow
    Write-Host "Review the missing items above." -ForegroundColor Yellow
}

Write-Host ""
Write-Host "📋 NEXT STEPS:" -ForegroundColor Cyan
Write-Host "1. Run: make generate-proto" -ForegroundColor White
Write-Host "2. Apply database migration: ENHANCED_ISSUE_SCHEMA.sql" -ForegroundColor White
Write-Host "3. Update Go handlers and services" -ForegroundColor White
Write-Host "4. Test multi-image upload functionality" -ForegroundColor White
