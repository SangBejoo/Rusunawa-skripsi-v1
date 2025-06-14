#!/bin/bash

# Midtrans Callback Debugging Script
# This script helps debug Midtrans callback issues

echo "=== Midtrans Callback Debug Script ==="
echo "Checking callback configuration and connectivity..."

# Check if ngrok is installed
if ! command -v ngrok &> /dev/null; then
    echo "❌ ngrok is not installed"
    echo "Please install ngrok to expose localhost to internet:"
    echo "1. Download from https://ngrok.com/download"
    echo "2. Install and setup your authtoken"
    echo "3. Run: ngrok http 8001"
    echo ""
    echo "Alternative: Use a deployed server with public URL"
    exit 1
fi

# Check if app is running
echo "🔍 Checking if application is running on port 8001..."
if curl -s http://localhost:8001/health > /dev/null 2>&1; then
    echo "✅ Application is running on port 8001"
else
    echo "❌ Application is not running on port 8001"
    echo "Please start the application first:"
    echo "cd deployment && docker-compose up"
    exit 1
fi

# Check callback endpoint
echo "🔍 Testing callback endpoint..."
if curl -s -X POST http://localhost:8001/v1/midtrans/callback -H "Content-Type: application/json" -d '{"test": true}' > /dev/null 2>&1; then
    echo "✅ Callback endpoint is accessible"
else
    echo "❌ Callback endpoint is not accessible"
    echo "Check if the server is running and endpoint is registered"
fi

# Test with sample callback
echo "🧪 Testing with sample callback data..."
cat > /tmp/test_callback.json << 'EOF'
{
  "transaction_time": "2025-06-12 10:30:00",
  "transaction_status": "settlement",
  "transaction_id": "test-txn-12345",
  "status_message": "midtrans payment notification",
  "status_code": "200",
  "signature_key": "test_signature",
  "payment_type": "bank_transfer",
  "order_id": "ORDER-1-test123",
  "merchant_id": "G793700637",
  "gross_amount": "100000.00",
  "fraud_status": "accept",
  "currency": "IDR"
}
EOF

echo "📤 Sending test callback..."
RESPONSE=$(curl -s -X POST http://localhost:8001/v1/midtrans/callback \
  -H "Content-Type: application/json" \
  -d @/tmp/test_callback.json)

echo "📨 Response: $RESPONSE"

# Clean up
rm -f /tmp/test_callback.json

echo ""
echo "=== Troubleshooting Steps ==="
echo "1. ✅ Make sure application is running (docker-compose up)"
echo "2. ✅ Verify callback endpoint works locally"
echo "3. 🌐 Setup ngrok to expose localhost:"
echo "   ngrok http 8001"
echo "4. 🔧 Update Midtrans webhook URL in dashboard:"
echo "   https://your-ngrok-url.ngrok.io/v1/midtrans/callback"
echo "5. 📋 Check application logs for callback processing"
echo "6. 🗄️ Verify database entries are created"
echo ""
echo "=== Database Check ==="
echo "Check if callbacks are being logged in database:"
echo "docker-compose exec db psql -U postgres -d postgres -c \"SELECT * FROM midtrans_transactions ORDER BY created_at DESC LIMIT 5;\""
echo ""
echo "Check payments table:"
echo "docker-compose exec db psql -U postgres -d postgres -c \"SELECT payment_id, amount, status, payment_method, transaction_id, created_at FROM payments ORDER BY created_at DESC LIMIT 5;\""
