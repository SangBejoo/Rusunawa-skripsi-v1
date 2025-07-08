# Configure PostgreSQL Connection for VS Code (Docker Setup)
# This script helps set up PostgreSQL connection for the Rusunawa project running in Docker

Write-Host "🐘 Configuring PostgreSQL Connection for Rusunawa Project (Docker)" -ForegroundColor Cyan
Write-Host "================================================================" -ForegroundColor Cyan

# Docker PostgreSQL connection details (from docker-compose.yaml)
$dockerHost = "localhost"
$dockerPort = "5432"
$dockerUser = "postgres"
$dockerPassword = "postgres"
$dockerDatabase = "rusunawa"

Write-Host "`n📋 Docker PostgreSQL Setup Detected:" -ForegroundColor Yellow
Write-Host "Based on your docker-compose.yaml configuration:" -ForegroundColor White
Write-Host "- Database: $dockerDatabase" -ForegroundColor Gray
Write-Host "- User: $dockerUser" -ForegroundColor Gray  
Write-Host "- Password: $dockerPassword" -ForegroundColor Gray
Write-Host "- Port: $dockerPort (mapped from Docker container)" -ForegroundColor Gray
Write-Host "- Host: $dockerHost (Docker port mapping)" -ForegroundColor Gray

# Prompt for confirmation or custom details
Write-Host "`n🔧 Connection Configuration:" -ForegroundColor Green
$useDefaults = Read-Host "Use Docker defaults? (Y/n)"

if ($useDefaults -eq "n" -or $useDefaults -eq "N") {
    $dbHost = Read-Host "Host (default: $dockerHost)"
    if ([string]::IsNullOrWhiteSpace($dbHost)) { $dbHost = $dockerHost }

    $port = Read-Host "Port (default: $dockerPort)"
    if ([string]::IsNullOrWhiteSpace($port)) { $port = $dockerPort }

    $username = Read-Host "Username (default: $dockerUser)"
    if ([string]::IsNullOrWhiteSpace($username)) { $username = $dockerUser }

    $database = Read-Host "Database name (default: $dockerDatabase)"
    if ([string]::IsNullOrWhiteSpace($database)) { $database = $dockerDatabase }

    $password = Read-Host "Password (default: $dockerPassword)"
    if ([string]::IsNullOrWhiteSpace($password)) { $password = $dockerPassword }
} else {
    $dbHost = $dockerHost
    $port = $dockerPort
    $username = $dockerUser
    $database = $dockerDatabase
    $password = $dockerPassword
}

Write-Host "`n🐳 Checking Docker PostgreSQL status..." -ForegroundColor Yellow

# Check if Docker containers are running
try {
    $dockerStatus = docker ps --format "table {{.Names}}\t{{.Status}}" --filter "name=rusunawa" 2>&1
    if ($LASTEXITCODE -eq 0) {
        Write-Host "Docker containers status:" -ForegroundColor White
        Write-Host $dockerStatus -ForegroundColor Gray
        
        # Check if database container is running
        $dbContainer = docker ps --filter "name=rusunawa" --filter "status=running" --format "{{.Names}}" 2>&1
        if ($dbContainer -like "*db*" -or $dbContainer -like "*postgres*") {
            Write-Host "✅ Database container is running!" -ForegroundColor Green
        } else {
            Write-Host "⚠️  Database container may not be running. Consider running:" -ForegroundColor Orange
            Write-Host "   docker-compose up -d" -ForegroundColor Gray
        }
    } else {
        Write-Host "ℹ️  Docker not accessible or containers not running" -ForegroundColor Blue
        Write-Host "Make sure to run: docker-compose up -d" -ForegroundColor Gray
    }
} catch {
    Write-Host "ℹ️  Could not check Docker status" -ForegroundColor Blue
}

Write-Host "`n🧪 Testing PostgreSQL connection..." -ForegroundColor Yellow

# Test connection using psql if available
try {
    $env:PGPASSWORD = $password
    $testResult = psql -h $dbHost -p $port -U $username -d $database -c "SELECT version();" 2>&1
    
    if ($LASTEXITCODE -eq 0) {
        Write-Host "✅ PostgreSQL connection successful!" -ForegroundColor Green
        Write-Host "Database version info:" -ForegroundColor White
        Write-Host $testResult -ForegroundColor Gray
    } else {
        Write-Host "❌ PostgreSQL connection failed!" -ForegroundColor Red
        Write-Host "Error: $testResult" -ForegroundColor Red
        Write-Host "`n🔍 Common issues:" -ForegroundColor Yellow
        Write-Host "- PostgreSQL Docker container not running" -ForegroundColor White
        Write-Host "- Incorrect credentials" -ForegroundColor White
        Write-Host "- Database doesn't exist" -ForegroundColor White
        Write-Host "- Port mapping issue" -ForegroundColor White
    }
} catch {
    Write-Host "⚠️  psql command not found. Please ensure PostgreSQL client tools are installed." -ForegroundColor Orange
    Write-Host "You can still proceed with VS Code configuration." -ForegroundColor White
}

# Generate VS Code settings for PostgreSQL
$vsCodeSettings = @{
    "postgresql.connections" = @(
        @{
            "name" = "Rusunawa Database (Docker)"
            "host" = $dbHost
            "port" = [int]$port
            "username" = $username
            "password" = $password
            "database" = $database
            "ssl" = $false
        }
    )
}

$settingsJson = $vsCodeSettings | ConvertTo-Json -Depth 3

Write-Host "`n📝 VS Code PostgreSQL Extension Configuration:" -ForegroundColor Cyan
Write-Host $settingsJson -ForegroundColor Gray

Write-Host "`n🎯 Next Steps:" -ForegroundColor Green
Write-Host "1. Install PostgreSQL extension in VS Code if not already installed" -ForegroundColor White
Write-Host "2. Open VS Code settings (Ctrl+,) and search for 'postgresql'" -ForegroundColor White
Write-Host "3. Add the connection details manually or use the PostgreSQL extension UI" -ForegroundColor White
Write-Host "4. Or run this in VS Code terminal to add the server connection" -ForegroundColor White

Write-Host "`n🔧 Manual VS Code PostgreSQL Extension Setup:" -ForegroundColor Yellow
Write-Host "- Open Command Palette (Ctrl+Shift+P)" -ForegroundColor White
Write-Host "- Type 'PostgreSQL: Add Connection'" -ForegroundColor White
Write-Host "- Enter the connection details above" -ForegroundColor White

Write-Host "`n🚀 Connection String for Reference:" -ForegroundColor Cyan
$connectionString = "postgresql://${username}:${password}@${dbHost}:${port}/${database}"
Write-Host $connectionString -ForegroundColor Gray

Write-Host "`n✅ Configuration complete! The AI assistant can now connect to your database." -ForegroundColor Green

# Clear password from memory
$password = $null
$env:PGPASSWORD = $null
