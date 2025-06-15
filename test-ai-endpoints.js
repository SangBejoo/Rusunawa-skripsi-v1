// AI Analytics Endpoint Tester
// Copy and paste this into your browser console to test the endpoints

// Test function for AI Analytics endpoints
async function testAIAnalyticsEndpoints() {
    const baseURL = 'http://localhost:8001/v1/ai-analytics';
    
    const endpoints = [
        'business-insights',
        'occupancy-analysis', 
        'performance-analysis',
        'recommendations',
        'revenue-analysis',
        'trend-analysis'
    ];
    
    console.log('🧪 Testing AI Analytics Endpoints...');
    console.log('📡 Base URL:', baseURL);
    
    for (const endpoint of endpoints) {
        const fullUrl = `${baseURL}/${endpoint}`;
        console.log(`\n🔍 Testing: ${fullUrl}`);
        
        try {
            const response = await fetch(fullUrl, {
                method: 'GET',
                headers: {
                    'Content-Type': 'application/json',
                    // Add authorization header if needed
                    // 'Authorization': `Bearer ${localStorage.getItem('adminToken')}`
                },
                // 10 minute timeout for reasoning models
                signal: AbortSignal.timeout(600000)
            });
            
            console.log(`✅ ${endpoint}: HTTP ${response.status} ${response.statusText}`);
            
            if (response.ok) {
                try {
                    const data = await response.json();
                    console.log(`📊 ${endpoint} Response:`, data);
                } catch (e) {
                    console.log(`📝 ${endpoint} Response: (Not JSON)`);
                }
            } else {
                const errorText = await response.text();
                console.log(`❌ ${endpoint} Error:`, errorText);
            }
            
        } catch (error) {
            if (error.name === 'TimeoutError') {
                console.log(`⏰ ${endpoint}: Request timed out (10 minutes)`);
            } else if (error.name === 'TypeError' && error.message.includes('fetch')) {
                console.log(`🔌 ${endpoint}: Connection failed - server may be down`);
            } else {
                console.log(`❌ ${endpoint}: ${error.message}`);
            }
        }
        
        // Small delay between requests
        await new Promise(resolve => setTimeout(resolve, 500));
    }
    
    console.log('\n🏁 Endpoint testing complete!');
}

// Quick health check function
async function quickHealthCheck() {
    const url = 'http://localhost:8001/v1/ai-analytics/business-insights';
    console.log('🏥 Quick health check:', url);
    
    try {
        const response = await fetch(url, {
            method: 'GET',
            headers: { 'Content-Type': 'application/json' },
            signal: AbortSignal.timeout(15000) // 15 second timeout for health check
        });
        
        console.log(`✅ Health check: HTTP ${response.status} ${response.statusText}`);
        return response.ok;
    } catch (error) {
        console.log(`❌ Health check failed: ${error.message}`);
        return false;
    }
}

// Check if backend server is running
async function checkBackendServer() {
    console.log('🖥️ Checking if backend server is running...');
    
    try {
        const response = await fetch('http://localhost:8001/v1/', {
            method: 'GET',
            signal: AbortSignal.timeout(5000)
        });
        
        console.log(`✅ Backend server: HTTP ${response.status} ${response.statusText}`);
        return true;
    } catch (error) {
        console.log(`❌ Backend server not accessible: ${error.message}`);
        return false;
    }
}

// Usage instructions
console.log(`
🧪 AI Analytics Testing Functions Available:

1. testAIAnalyticsEndpoints()  - Test all AI analytics endpoints
2. quickHealthCheck()          - Quick health check for business-insights
3. checkBackendServer()        - Check if backend server is running

Example usage:
await quickHealthCheck();
await testAIAnalyticsEndpoints();

Note: These tests may take several minutes due to reasoning model processing time.
`);

// Auto-run quick health check
quickHealthCheck();
