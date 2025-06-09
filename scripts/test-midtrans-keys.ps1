# PowerShell script to test Midtrans key format

# Load environment variables from .env file
$envContent = Get-Content .env
foreach ($line in $envContent) {
    if ($line -match '^([^=]+)=(.*)$' -and !$line.StartsWith("#")) {
        $key = $Matches[1].Trim()
        $value = $Matches[2].Trim()
        
        # Remove surrounding quotes if present
        if (($value.StartsWith("'") -and $value.EndsWith("'")) -or 
            ($value.StartsWith('"') -and $value.EndsWith('"'))) {
            $value = $value.Substring(1, $value.Length - 2)
        }
        
        # Set environment variable
        [Environment]::SetEnvironmentVariable($key, $value, [System.EnvironmentVariableTarget]::Process)
        
        # Output keys for debugging
        if ($key -like "*MIDTRANS*") {
            if ($key -like "*KEY*") {
                # Mask most of the key but show beginning for format validation
                $masked = $value.Substring(0, 12) + "..." + $value.Substring($value.Length - 4)
                Write-Host "$key = $masked"
            } else {
                Write-Host "$key = $value"
            }
        }
    }
}

# Test if keys have correct format
$serverKey = [Environment]::GetEnvironmentVariable("MIDTRANS_SERVER_KEY")
$clientKey = [Environment]::GetEnvironmentVariable("MIDTRANS_CLIENT_KEY")
$env = [Environment]::GetEnvironmentVariable("MIDTRANS_ENVIRONMENT")

Write-Host "`nValidating key formats:"
Write-Host "Environment: $env"

if ($env -eq "sandbox") {
    $serverPrefix = "SB-Mid-server"
    $clientPrefix = "SB-Mid-client"
} else {
    $serverPrefix = "Mid-server"
    $clientPrefix = "Mid-client"
}

Write-Host "Server key should start with: $serverPrefix"
Write-Host "Server key actually starts with: $($serverKey.Substring(0, [Math]::Min(12, $serverKey.Length)))"
Write-Host "Valid: $($serverKey.StartsWith($serverPrefix))"

Write-Host "Client key should start with: $clientPrefix"
Write-Host "Client key actually starts with: $($clientKey.Substring(0, [Math]::Min(12, $clientKey.Length)))"
Write-Host "Valid: $($clientKey.StartsWith($clientPrefix))"
