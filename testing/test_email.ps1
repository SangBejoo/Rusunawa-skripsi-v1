# Run test_email.go with a recipient email
# Usage: ./test_email.ps1 [email_address] [app_password]

param (
    [string]$EmailAddress = "ayubsubagiya@gmail.com",
    [string]$AppPassword = "dlxf ccpv exna yoce"
)

# Set environment variables
$env:SMTP_HOST = "smtp.gmail.com"
$env:SMTP_PORT = "587"
$env:SMTP_USERNAME = "rusunawapnj@gmail.com"
$env:SMTP_PASSWORD = $AppPassword
$env:EMAIL_SENDER_NAME = "Rusunawa PNJ"
$env:EMAIL_SENDER_ADDRESS = "rusunawapnj@gmail.com"
$env:APP_BASE_URL = "http://localhost:8001"

# Run the Go program
Write-Host "Running email test with recipient: $EmailAddress"
go run tools/test_email.go -to $EmailAddress
