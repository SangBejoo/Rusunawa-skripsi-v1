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

// INVOICE API METHODS
api.invoices = {
  /**
   * Get all invoices with pagination and filtering
   * @param {number} page - Page number (default: 1)
   * @param {number} limit - Items per page (default: 10)
   * @param {string} status - Filter by status (optional)
   * @param {string} paymentMethod - Filter by payment method (optional)
   * @param {string} search - Search by invoice number (optional)
   * @returns {Promise<Object>} - Invoice list response
   */
  getAll: async (params = {}) => {
    try {
      const response = await api.get('/v1/invoices', { params });
      
      // Format the response to match the component expectations
      return {
        invoices: response.data.invoices || [],
        total_count: response.data.totalCount || 0,
        status: response.data.status
      };
    } catch (error) {
      // Handle mocks for development if needed
      if (process.env.NODE_ENV === 'development' && !error.response) {
        console.warn('Using mock data for invoices');
        const mockInvoices = [
          {
            invoiceId: 3,
            bookingId: 4,
            paymentMethod: "midtrans",
            invoiceNo: "INV-2023-004",
            issuedAt: "2025-05-31T05:20:58.179612Z",
            dueDate: "2025-06-01T00:00:00Z",
            amount: 350000,
            status: "pending",
            midtransPaymentId: "mid-trx-123458",
            receiptUrl: "",
            paidAt: null,
            updatedAt: "2025-05-31T05:20:58.179612Z"
          },
          {
            invoiceId: 1,
            bookingId: 1,
            paymentMethod: "manual_upload",
            invoiceNo: "INV-2023-001",
            issuedAt: "2025-05-31T05:20:58.179612Z",
            dueDate: "2025-06-03T00:00:00Z",
            amount: 300000,
            status: "paid",
            midtransPaymentId: "",
            receiptUrl: "https://storage.example.com/payments/receipt_budi.jpg",
            paidAt: "2025-05-29T05:20:58.179612Z",
            updatedAt: "2025-05-31T05:20:58.179612Z"
          },
          {
            invoiceId: 2,
            bookingId: 2,
            paymentMethod: "midtrans",
            invoiceNo: "INV-2023-002",
            issuedAt: "2025-05-31T05:20:58.179612Z",
            dueDate: "2025-06-02T00:00:00Z",
            amount: 350000,
            status: "paid",
            midtransPaymentId: "mid-trx-123456",
            receiptUrl: "",
            paidAt: "2025-05-28T05:20:58.179612Z",
            updatedAt: "2025-05-31T05:20:58.179612Z"
          },
          {
            invoiceId: 4,
            bookingId: 5,
            paymentMethod: "manual_upload",
            invoiceNo: "INV-2023-005",
            issuedAt: "2025-05-31T05:20:58.179612Z",
            dueDate: "2025-05-31T00:00:00Z",
            amount: 500000,
            status: "paid",
            midtransPaymentId: "",
            receiptUrl: "https://storage.example.com/payments/receipt_rudi.jpg",
            paidAt: "2025-05-30T05:20:58.179612Z",
            updatedAt: "2025-05-31T05:20:58.179612Z"
          }
        ];
        
        // Apply pagination if provided
        let filteredInvoices = [...mockInvoices];
        
        // Apply status filter if provided
        if (params.status) {
          filteredInvoices = filteredInvoices.filter(inv => 
            inv.status.toLowerCase() === params.status.toLowerCase()
          );
        }
        
        // Apply payment method filter if provided
        if (params.payment_method) {
          filteredInvoices = filteredInvoices.filter(inv => 
            inv.paymentMethod === params.payment_method
          );
        }
        
        // Apply search if provided
        if (params.search) {
          filteredInvoices = filteredInvoices.filter(inv => 
            inv.invoiceNo.toLowerCase().includes(params.search.toLowerCase())
          );
        }
        
        // Paginate results
        const page = parseInt(params.page) || 1;
        const limit = parseInt(params.limit) || 10;
        const startIndex = (page - 1) * limit;
        const endIndex = startIndex + limit;
        const paginatedInvoices = filteredInvoices.slice(startIndex, endIndex);
        
        return {
          invoices: paginatedInvoices,
          total_count: filteredInvoices.length,
          status: {
            status: "success",
            message: "Invoices retrieved successfully (mock data)"
          }
        };
      }
      
      throw error;
    }
  },
  
  /**
   * Get a single invoice by ID
   * @param {string|number} id - Invoice ID
   * @returns {Promise<Object>} - Invoice details response
   */
  getById: async (id) => {
    try {
      const response = await api.get(`/v1/invoices/${id}`);
      
      return {
        invoice: response.data.invoice,
        status: response.data.status
      };
    } catch (error) {
      // Mock data for development
      if (process.env.NODE_ENV === 'development' && !error.response) {
        console.warn(`Using mock data for invoice ${id}`);
        
        // Find the invoice in our mock data based on ID
        const mockInvoices = [
          {
            invoiceId: 3,
            bookingId: 4,
            paymentMethod: "midtrans",
            invoiceNo: "INV-2023-004",
            issuedAt: "2025-05-31T05:20:58.179612Z",
            dueDate: "2025-06-01T00:00:00Z",
            amount: 350000,
            status: "pending",
            midtransPaymentId: "mid-trx-123458",
            receiptUrl: "",
            paidAt: null,
            updatedAt: "2025-05-31T05:20:58.179612Z"
          },
          {
            invoiceId: 1,
            bookingId: 1,
            paymentMethod: "manual_upload",
            invoiceNo: "INV-2023-001",
            issuedAt: "2025-05-31T05:20:58.179612Z",
            dueDate: "2025-06-03T00:00:00Z",
            amount: 300000,
            status: "paid",
            midtransPaymentId: "",
            receiptUrl: "https://storage.example.com/payments/receipt_budi.jpg",
            paidAt: "2025-05-29T05:20:58.179612Z",
            updatedAt: "2025-05-31T05:20:58.179612Z"
          }
        ];
        
        const invoice = mockInvoices.find(inv => inv.invoiceId === parseInt(id));
        
        if (invoice) {
          return {
            invoice,
            status: {
              status: "success",
              message: "Invoice retrieved successfully (mock data)"
            }
          };
        } else {
          throw new Error(`Invoice with ID ${id} not found`);
        }
      }
      
      throw error;
    }
  },
  
  /**
   * Update invoice status
   * @param {string|number} id - Invoice ID
   * @param {string} status - New status ('paid', 'failed', etc.)
   * @param {string|null} midtransPaymentId - Midtrans payment ID (optional)
   * @param {string|null} paidAt - Payment date (optional)
   * @returns {Promise<Object>} - Update status response
   */
  updateStatus: async (id, status, midtransPaymentId = null, paidAt = null) => {
    try {
      const payload = {
        status,
        ...(midtransPaymentId && { midtransPaymentId }),
        ...(paidAt && { paidAt }),
      };
      
      const response = await api.patch(`/v1/invoices/${id}`, payload);
      return response.data;
    } catch (error) {
      // Mock success response for development
      if (process.env.NODE_ENV === 'development' && !error.response) {
        console.warn(`Using mock data for updating invoice ${id} status to ${status}`);
        
        return {
          invoice: {
            invoiceId: parseInt(id),
            status,
            paidAt: status === 'paid' ? (paidAt || new Date().toISOString()) : null,
            midtransPaymentId: midtransPaymentId || null,
            updatedAt: new Date().toISOString()
          },
          status: {
            status: "success",
            message: `Invoice ${id} status updated to ${status} successfully (mock data)`
          }
        };
      }
      
      throw error;
    }
  },
  
  /**
   * Upload payment receipt for manual payments
   * @param {string|number} id - Invoice ID
   * @param {File} receiptFile - Receipt file to upload
   * @returns {Promise<Object>} - Upload response
   */
  uploadReceipt: async (id, receiptFile) => {
    try {
      // Create FormData for file upload
      const formData = new FormData();
      formData.append('receipt', receiptFile);
      
      // Special headers for file upload
      const config = {
        headers: {
          'Content-Type': 'multipart/form-data',
        },
      };
      
      const response = await api.post(`/v1/invoices/${id}/receipt`, formData, config);
      return response.data;
    } catch (error) {
      // Mock success response for development
      if (process.env.NODE_ENV === 'development' && !error.response) {
        console.warn(`Using mock data for uploading receipt for invoice ${id}`);
        
        return {
          invoice: {
            invoiceId: parseInt(id),
            status: 'pending',
            receiptUrl: URL.createObjectURL(receiptFile),
            updatedAt: new Date().toISOString()
          },
          status: {
            status: "success",
            message: "Receipt uploaded successfully, awaiting verification (mock data)"
          }
        };
      }
      
      throw error;
    }
  },
  
  /**
   * Process payment with Midtrans
   * @param {string|number} id - Invoice ID
   * @returns {Promise<Object>} - Payment initiation response
   */
  processPayment: async (id) => {
    try {
      const response = await api.post(`/v1/invoices/${id}/pay`);
      return response.data;
    } catch (error) {
      // Mock success response for development
      if (process.env.NODE_ENV === 'development' && !error.response) {
        console.warn(`Using mock data for initiating payment for invoice ${id}`);
        
        return {
          paymentUrl: `https://midtrans-sandbox.example.com/pay/${id}`,
          invoice: {
            invoiceId: parseInt(id),
            status: 'pending',
            midtransPaymentId: `mock-midtrans-${Date.now()}`,
            updatedAt: new Date().toISOString()
          },
          status: {
            status: "success",
            message: "Payment initiation successful (mock data)"
          }
        };
      }
      
      throw error;
    }
  }
};

// ISSUE API METHODS
api.issues = {
  getAll: async (params = {}) => {
    try {
      const response = await api.get('/v1/issues', { params });
      return {
        issues: response.data.issues || [],
        total_count: response.data.totalCount || 0,
        status: response.data.status
      };
    } catch (error) {
      console.error('Error fetching issues:', error);
      throw error;
    }
  },
  
  getById: async (id) => {
    try {
      const response = await api.get(`/v1/issues/${id}`);
      return {
        issue: response.data.issue,
        status: response.data.status
      };
    } catch (error) {
      console.error(`Error fetching issue ${id}:`, error);
      throw error;
    }
  },
  
  create: async (data) => {
    try {
      const response = await api.post('/v1/issues', data);
      return response.data;
    } catch (error) {
      console.error('Error creating issue:', error);
      throw error;
    }
  },
  
  updateStatus: async (id, status, comment = '') => {
    try {
      const response = await api.patch(`/v1/issues/${id}/status`, { status, comment });
      return response.data;
    } catch (error) {
      console.error(`Error updating issue ${id} status:`, error);
      throw error;
    }
  },
  
  addComment: async (id, comment) => {
    try {
      const response = await api.post(`/v1/issues/${id}/comments`, { comment });
      return response.data;
    } catch (error) {
      console.error(`Error adding comment to issue ${id}:`, error);
      throw error;
    }
  }
};

export default api;
