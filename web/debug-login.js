// Test script to debug login issues
// Run this in the browser console on the frontend page

console.log('Testing Rusunawa Login API...');

// Test 1: Check if API is reachable
fetch('https://qtd9x9cp-8001.asse.devtunnels.ms/v1/auth/login', {
  method: 'POST',
  headers: {
    'Content-Type': 'application/json',
  },
  body: JSON.stringify({
    email: 'ayub@gmail.com',
    password: '123456'
  })
})
.then(response => {
  console.log('Response status:', response.status);
  console.log('Response headers:', [...response.headers.entries()]);
  return response.json();
})
.then(data => {
  console.log('Response data:', data);
  if (data.token) {
    console.log('✅ Login successful! Token received:', data.token.substring(0, 20) + '...');
    localStorage.setItem('adminToken', data.token);
    console.log('Token saved to localStorage');
  } else {
    console.log('❌ Login failed - no token in response');
  }
})
.catch(error => {
  console.error('❌ Network error:', error);
  console.log('This might be a CORS issue or server not running');
});

// Test 2: Check current API configuration
console.log('Frontend API Configuration:');
console.log('API_BASE_URL:', process?.env?.REACT_APP_API_BASE_URL || 'https://qtd9x9cp-8001.asse.devtunnels.ms');
console.log('API_VERSION:', process?.env?.REACT_APP_VERSION || 'v1');

// Test 3: Check if token exists in localStorage
const existingToken = localStorage.getItem('adminToken');
if (existingToken) {
  console.log('Existing token found:', existingToken.substring(0, 20) + '...');
} else {
  console.log('No existing token in localStorage');
}
