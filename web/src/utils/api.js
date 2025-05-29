import axios from 'axios';

// Create axios instance with base URL
const api = axios.create({
  // Improved fallback for environment variable
  baseURL: process.env.REACT_APP_API_URL || 'http://localhost:8001',
  headers: {
    'Content-Type': 'application/json',
    'Accept': 'application/json'
  },
  // Increase timeout for slower connections
  timeout: 15000,
});

// Track API connectivity status
let isApiConnected = null;

// Function to check API connectivity - export this!
export const checkApiConnectivity = async () => {
  try {
    console.log('Checking API connectivity to:', api.defaults.baseURL);
    
    // Try a simple request to the health endpoint
    const response = await axios.get(`${api.defaults.baseURL}/v1/health`, { 
      timeout: 5000,
      // Don't throw error for any status code
      validateStatus: () => true
    });
    
    console.log('Health check response:', response.status, response.statusText);
    isApiConnected = response.status === 200;
    
    // If we got any response at all, the server is at least reachable
    const serverReachable = response.status !== undefined;
    
    if (!serverReachable) {
      console.error('Server is completely unreachable');
    } else if (!isApiConnected) {
      console.warn('Server is reachable but health check failed:', response.status);
    } else {
      console.log('API is connected and healthy');
    }
    
    return serverReachable;
  } catch (error) {
    console.error('API connectivity check failed:', error.message);
    isApiConnected = false;
    
    // Log additional debugging information
    if (error.code === 'ECONNREFUSED') {
      console.error('Connection refused. Server might not be running at', api.defaults.baseURL);
    } else if (error.code === 'ECONNABORTED') {
      console.error('Connection timed out. Server might be slow or unreachable.');
    } else if (error.message.includes('Network Error')) {
      console.error('Network error. Check if the server is running and accessible.');
    }
    
    return false;
  }
};

// Request interceptor
api.interceptors.request.use(
  (config) => {
    // Special handling for booking creation
    if (config.url === '/v1/bookings' && config.method === 'post') {
      console.log('BOOKING REQUEST:', JSON.stringify(config.data, null, 2));
      
      // Ensure room_id is an integer
      if (config.data && config.data.room_id) {
        config.data.room_id = parseInt(config.data.room_id);
      }
      
      // Ensure dates are properly formatted as ISO strings
      if (config.data && config.data.start_date) {
        if (!(config.data.start_date instanceof Date) && typeof config.data.start_date === 'string') {
          config.data.start_date = new Date(config.data.start_date).toISOString();
        } else if (config.data.start_date instanceof Date) {
          config.data.start_date = config.data.start_date.toISOString();
        }
      }
      
      if (config.data && config.data.end_date) {
        if (!(config.data.end_date instanceof Date) && typeof config.data.end_date === 'string') {
          config.data.end_date = new Date(config.data.end_date).toISOString();
        } else if (config.data.end_date instanceof Date) {
          config.data.end_date = config.data.end_date.toISOString();
        }
      }
      
      console.log('PROCESSED BOOKING REQUEST:', JSON.stringify(config.data, null, 2));
    }
    
    console.log(`API Request: ${config.method.toUpperCase()} ${config.url}`, config.params || {});
    
    // Add appropriate token based on URL path
    let token;
    
    if (config.url.includes('/tenant/')) {
      token = localStorage.getItem('tenantToken');
    } else {
      token = localStorage.getItem('adminToken');
    }

    if (token) {
      config.headers['Authorization'] = `Bearer ${token}`;
    }
    
    return config;
  },
  (error) => {
    console.error('API request interceptor error:', error);
    return Promise.reject(error);
  }
);

// Response interceptor with enhanced booking response handling
api.interceptors.response.use(
  (response) => {
    console.log(`API Response Success: ${response.config.url}`, response.status);
    
    // Special handling for booking endpoint responses
    if (response.config.url.includes('/v1/bookings') && response.config.method === 'post') {
      console.log('Processing booking response:', response.data);
      
      // Fix missing booking object if status is success
      if (response.data && 
          response.data.status && 
          response.data.status.status === 'success' && 
          !response.data.booking) {
            
        try {
          // Try to extract data from request
          const requestData = JSON.parse(response.config.data || '{}');
          
          console.warn('Adding missing booking object to successful response');
          response.data.booking = {
            booking_id: 'temp-' + Date.now(),  // Generate temporary ID
            tenant_id: requestData.tenant_id,
            room_id: requestData.room_id,
            start_date: requestData.start_date,
            end_date: requestData.end_date,
            status: 'pending',
            created_at: new Date().toISOString()
          };
        } catch (e) {
          console.error('Error fixing booking response:', e);
        }
      }
    }
    
    // Fix room field naming inconsistencies in responses
    if (response.config.url.includes('/v1/rooms')) {
      console.log('Processing room data to normalize fields');
      try {
        if (response.data && response.data.rooms && Array.isArray(response.data.rooms)) {
          // Handle room list responses
          response.data.rooms = response.data.rooms.map(room => normalizeRoomFields(room));
        } else if (response.data && response.data.room) {
          // Handle single room responses
          response.data.room = normalizeRoomFields(response.data.room);
        }
      } catch (err) {
        console.warn('Error normalizing room fields:', err);
      }
    }
    
    return response;
  },
  (error) => {
    // Enhanced error logging
    if (!error.response) {
      console.error('Network Error - Server may be down:', error.message);
      
      // Add mock data for development when server is down
      if (process.env.NODE_ENV === 'development') {
        console.log('Mock data mode activated for URL:', error.config.url);
        
        // Mock room data - GET request
        if (error.config.url === '/v1/rooms' && error.config.method === 'get') {
          console.warn('Using mock data for rooms GET request');
          
          // Ensure all mock rooms have a valid, numeric room_id
          const mockRooms = [
            { 
              room_id: 1, // Must be a number
              name: 'Room A-101', 
              classification: 'perempuan', 
              rental_type: 'bulanan', 
              rate: 500000, 
              capacity: 2,
              description: 'Standard room for female students'
            },
            { 
              room_id: 2, // Must be a number
              name: 'Room B-102', 
              classification: 'laki_laki', 
              rental_type: 'bulanan', 
              rate: 500000, 
              capacity: 2,
              description: 'Standard room for male students'
            },
            { 
              room_id: 3, // Must be a number
              name: 'Room C-201', 
              classification: 'VIP', 
              rental_type: 'harian', 
              rate: 800000, 
              capacity: 1,
              description: 'Luxury VIP room'
            },
            { 
              room_id: 4, // Must be a number
              name: 'Meeting Room 1', 
              classification: 'ruang_rapat', 
              rental_type: 'harian', 
              rate: 1000000, 
              capacity: 20,
              description: 'Large conference room with projector'
            }
            // Example of a potentially problematic entry (if it were present):
            // { name: 'Room Without ID', classification: 'unknown', rental_type: 'harian', rate: 100, capacity: 1 }
          ];
          
          return Promise.resolve({
            data: {
              rooms: mockRooms,
              total_count: mockRooms.length,
              status: {
                status: "success",
                message: "Rooms retrieved successfully (mock data)"
              }
            }
          });
        }
        
        // Mock room deletion - DELETE request
        if (error.config.url.match(/\/v1\/rooms\/\d+$/) && error.config.method === 'delete') {
          console.warn('Using mock response for room DELETE request');
          
          // Extract the room ID from the URL properly
          const roomId = parseInt(error.config.url.split('/').pop());
          
          // Check if the room ID is valid
          if (isNaN(roomId)) {
            return Promise.reject(new Error(`Invalid room ID: ${error.config.url.split('/').pop()}`));
          }
          
          return Promise.resolve({
            data: {
              status: {
                status: "success",
                message: `Room ${roomId} deleted successfully (mock data)`
              }
            }
          });
        }
        
        // Mock room creation - POST request
        if (error.config.url === '/v1/rooms' && error.config.method === 'post') {
          console.warn('Using mock response for room POST request');
          const roomData = JSON.parse(error.config.data);
          return Promise.resolve({
            data: {
              room: {
                ...roomData,
                room_id: Math.floor(Math.random() * 1000) + 100, // Generate random ID
                created_at: new Date().toISOString(),
                updated_at: new Date().toISOString()
              },
              status: {
                status: "success",
                message: "Room created successfully (mock data)"
              }
            }
          });
        }
        
        // Mock room update - PUT request
        if (error.config.url.match(/\/v1\/rooms\/\d+$/) && error.config.method === 'put') {
          console.warn('Using mock response for room PUT request');
          const roomId = parseInt(error.config.url.split('/').pop());
          const roomData = JSON.parse(error.config.data);
          return Promise.resolve({
            data: {
              room: {
                ...roomData,
                room_id: roomId,
                updated_at: new Date().toISOString()
              },
              status: {
                status: "success",
                message: "Room updated successfully (mock data)"
              }
            }
          });
        }
        
        // Mock room stats 
        if (error.config.url === '/v1/rooms/stats') {
          return Promise.resolve({
            data: {
              available: 2,
              occupied: 1,
              maintenance: 1,
              total: 4,
              status: {
                status: "success",
                message: "Room statistics retrieved successfully (mock data)"
              }
            }
          });
        }
      }
    } else {
      console.error(`API Error ${error.response.status}: ${error.config.url}`, error.response.data);
      
      // Handle auth errors with improved logic
      if (error.response.status === 401) {
        // Check if this is a tenant API call or if we're in the tenant section
        const isTenantRequest = error.config.url.includes('/tenant/') || 
                               error.config.url.includes('/v1/tenant/') ||
                               window.location.pathname.includes('/tenant/');
        
        if (isTenantRequest) {
          localStorage.removeItem('tenantToken');
          window.location.href = '/tenant/login';
        } else {
          localStorage.removeItem('adminToken');
          window.location.href = '/admin/login';
        }
      }
    }
    
    // Enhanced error logging for booking errors
    if (error.config && error.config.url.includes('/bookings')) {
      console.error('BOOKING ERROR:', {
        status: error.response?.status,
        data: error.response?.data,
        request: error.config.data ? JSON.parse(error.config.data) : {}
      });
      
      // Add mock success response for dev environment
      if (process.env.NODE_ENV === 'development' && 
          error.config.url === '/v1/bookings' && 
          error.config.method === 'post') {
        console.warn('Using mock response for booking creation');
        
        try {
          const bookingData = JSON.parse(error.config.data);
          const mockBookingId = Math.floor(Math.random() * 1000) + 1;
          
          return Promise.resolve({
            data: {
              booking: {
                booking_id: mockBookingId,
                tenant_id: bookingData.tenant_id,
                room_id: parseInt(bookingData.room_id),
                start_date: bookingData.start_date,
                end_date: bookingData.end_date,
                status: 'pending',
                created_at: new Date().toISOString(),
                updated_at: new Date().toISOString()
              },
              status: {
                status: "success",
                message: "Booking created successfully (mock data)"
              }
            }
          });
        } catch (e) {
          console.error('Failed to create mock booking response:', e);
        }
      }
    }
    
    return Promise.reject(error);
  }
);

// Helper function to normalize room field names
function normalizeRoomFields(room) {
  if (!room) return room;
  
  return {
    ...room,
    // Ensure both naming conventions are available for key fields
    room_id: room.room_id || room.roomId,
    roomId: room.roomId || room.room_id,
    rental_type: room.rental_type || room.rentalType,
    rentalType: room.rentalType || room.rental_type,
  };
}

export default api;
