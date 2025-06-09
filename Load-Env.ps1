# PowerShell script to load environment variables from .env file
function Load-EnvFile {
    param (
        [string]$EnvFilePath = ".env"
    )
    
    if (Test-Path $EnvFilePath) {
        $envContent = Get-Content $EnvFilePath
        
        foreach ($line in $envContent) {
            if ($line.Trim() -and !$line.StartsWith("#")) {
                $keyValue = $line -split "=", 2
                if ($keyValue.Length -eq 2) {
                    $key = $keyValue[0].Trim()
                    $value = $keyValue[1].Trim()
                    
                    # Remove quotes if present
                    if ($value.StartsWith('"') -and $value.EndsWith('"')) {
                        $value = $value.Substring(1, $value.Length - 2)
                    } elseif ($value.StartsWith("'") -and $value.EndsWith("'")) {
                        $value = $value.Substring(1, $value.Length - 2)
                    }
                    
                    # Set environment variable
                    [Environment]::SetEnvironmentVariable($key, $value, [EnvironmentVariableTarget]::Process)
                    Write-Host "Set $key = $value"
                }
            }
        }
        Write-Host "Environment variables loaded from $EnvFilePath"
    } else {
        Write-Host "Error: .env file not found at $EnvFilePath" -ForegroundColor Red
    }
}

# Load the .env file
Load-EnvFile
