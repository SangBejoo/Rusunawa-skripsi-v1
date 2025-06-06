import api from '../utils/api';

const adminPaymentService = {
  /**
   * Get all payments with filtering
   */
  getPayments: async (params = {}) => {
    try {
      // DEVELOPMENT MODE: Use mock data when API is not ready yet
      if (process.env.NODE_ENV === 'development') {
        console.log('Using mock payment data (API not implemented yet)');
        
        // Generate mock payments data
        const mockPayments = Array(15).fill(null).map((_, index) => ({
          payment_id: 1000 + index,
          invoice_id: 2000 + index,
          amount: Math.floor(Math.random() * 1000000) + 300000,
          payment_method: ['bank_transfer', 'midtrans_bca', 'midtrans_bni', 'midtrans_gopay'][Math.floor(Math.random() * 4)],
          status: ['pending', 'waiting_approval', 'success', 'failed'][Math.floor(Math.random() * 4)],
          transaction_id: `TRANS-${Math.floor(Math.random() * 100000)}`,
          created_at: new Date(Date.now() - Math.floor(Math.random() * 30) * 24 * 60 * 60 * 1000).toISOString(),
          receipt_url: 'https://via.placeholder.com/300',
          tenant: {
            name: ['John Doe', 'Jane Smith', 'Ahmad Yusuf', 'Sarah Johnson'][Math.floor(Math.random() * 4)]
          },
          invoice: {
            invoice_no: `INV-${2000 + index}`
          }
        }));

        // Filter mockPayments based on params.status if provided
        let filteredPayments = mockPayments;
        if (params.status) {
          filteredPayments = mockPayments.filter(p => p.status === params.status);
        }

        // Apply simple pagination
        const page = params.page || 1;
        const limit = params.limit || 10;
        const startIndex = (page - 1) * limit;
        const endIndex = startIndex + limit;
        const paginatedPayments = filteredPayments.slice(startIndex, endIndex);

        // Simulate API response delay
        await new Promise(resolve => setTimeout(resolve, 300));
        
        return {
          payments: paginatedPayments,
          total_count: filteredPayments.length,
          page: page,
          limit: limit,
          total_pages: Math.ceil(filteredPayments.length / limit)
        };
      }
      
      // PRODUCTION MODE: Use real API
      const response = await api.get('/v1/payments', { params });
      return response.data;
    } catch (error) {
      console.error('Error fetching payments:', error);
      throw error;
    }
  },

  /**
   * Get payment by ID
   */
  getPaymentById: async (paymentId) => {
    try {
      // DEVELOPMENT MODE: Use mock data when API is not ready yet
      if (process.env.NODE_ENV === 'development') {
        console.log('Using mock payment data (API not implemented yet)');
        
        // Generate a mock payment detail
        const mockPayment = {
          payment_id: parseInt(paymentId),
          invoice_id: 2000 + parseInt(paymentId) % 100,
          amount: Math.floor(Math.random() * 1000000) + 300000,
          payment_method: ['bank_transfer', 'midtrans_bca', 'midtrans_bni', 'midtrans_gopay'][Math.floor(Math.random() * 4)],
          payment_channel: ['Bank Transfer', 'Virtual Account', 'E-Wallet', 'QR Code'][Math.floor(Math.random() * 4)],
          status: ['pending', 'waiting_approval', 'success', 'failed'][Math.floor(Math.random() * 4)],
          transaction_id: `TRANS-${Math.floor(Math.random() * 100000)}`,
          virtual_account: `80777${Math.floor(Math.random() * 10000000000)}`,
          created_at: new Date(Date.now() - Math.floor(Math.random() * 30) * 24 * 60 * 60 * 1000).toISOString(),
          updated_at: new Date(Date.now() - Math.floor(Math.random() * 15) * 24 * 60 * 60 * 1000).toISOString(),
          paid_at: new Date(Date.now() - Math.floor(Math.random() * 10) * 24 * 60 * 60 * 1000).toISOString(),
          receipt_url: 'https://via.placeholder.com/300',
          tenant: {
            tenant_id: 100 + parseInt(paymentId) % 10,
            name: ['John Doe', 'Jane Smith', 'Ahmad Yusuf', 'Sarah Johnson'][Math.floor(Math.random() * 4)],
            email: 'tenant@example.com',
            phone: '+62812345678'
          },
          invoice: {
            invoice_no: `INV-${2000 + parseInt(paymentId) % 100}`,
            status: 'paid',
            amount: Math.floor(Math.random() * 1000000) + 300000,
            issued_at: new Date(Date.now() - Math.floor(Math.random() * 40) * 24 * 60 * 60 * 1000).toISOString(),
            due_date: new Date(Date.now() + Math.floor(Math.random() * 14) * 24 * 60 * 60 * 1000).toISOString()
          },
          history: [
            {
              status: 'pending',
              timestamp: new Date(Date.now() - Math.floor(Math.random() * 20) * 24 * 60 * 60 * 1000).toISOString(),
              notes: 'Payment created'
            },
            {
              status: 'waiting_approval',
              timestamp: new Date(Date.now() - Math.floor(Math.random() * 15) * 24 * 60 * 60 * 1000).toISOString(),
              notes: 'Receipt uploaded by tenant'
            },
            {
              status: 'success',
              timestamp: new Date(Date.now() - Math.floor(Math.random() * 10) * 24 * 60 * 60 * 1000).toISOString(),
              notes: 'Payment verified by admin'
            }
          ]
        };

        // Simulate API response delay
        await new Promise(resolve => setTimeout(resolve, 300));
        
        return {
          payment: mockPayment
        };
      }
      
      // PRODUCTION MODE: Use real API
      const response = await api.get(`/v1/payments/${paymentId}`);
      return response.data;
    } catch (error) {
      console.error(`Error fetching payment ${paymentId}:`, error);
      throw error;
    }
  },

  /**
   * Approve manual payment receipt
   */
  approveManualPayment: async (paymentId) => {
    try {
      // DEVELOPMENT MODE: Mock the approval
      if (process.env.NODE_ENV === 'development') {
        console.log(`Mock approving payment #${paymentId}`);
        await new Promise(resolve => setTimeout(resolve, 500)); // Simulate delay
        return { success: true, message: 'Payment approved successfully' };
      }
      
      // PRODUCTION MODE: Use real API
      const response = await api.post(`/v1/payments/${paymentId}/approve`);
      return response.data;
    } catch (error) {
      console.error(`Error approving payment ${paymentId}:`, error);
      throw error;
    }
  },

  /**
   * Reject manual payment receipt
   */
  rejectManualPayment: async (paymentId, reason) => {
    try {
      // DEVELOPMENT MODE: Mock the rejection
      if (process.env.NODE_ENV === 'development') {
        console.log(`Mock rejecting payment #${paymentId} with reason: ${reason}`);
        await new Promise(resolve => setTimeout(resolve, 500)); // Simulate delay
        return { success: true, message: 'Payment rejected successfully' };
      }
      
      // PRODUCTION MODE: Use real API
      const response = await api.post(`/v1/payments/${paymentId}/reject`, { reason });
      return response.data;
    } catch (error) {
      console.error(`Error rejecting payment ${paymentId}:`, error);
      throw error;
    }
  },

  /**
   * Generate payment report
   */
  getPaymentStats: async () => {
    try {
      // DEVELOPMENT MODE: Mock payment stats
      if (process.env.NODE_ENV === 'development') {
        console.log('Using mock payment stats (API not implemented yet)');
        
        // Simulate API response delay
        await new Promise(resolve => setTimeout(resolve, 300));
        
        return {
          total_count: 153,
          total_amount: 78500000,
          success_count: 120,
          pending_count: 25,
          failed_count: 8
        };
      }
      
      // PRODUCTION MODE: Use real API
      const response = await api.get('/v1/payments/stats');
      return response.data;
    } catch (error) {
      console.error('Error fetching payment stats:', error);
      throw error;
    }
  },

  /**
   * Export payment report to CSV
   */
  exportPaymentsToCSV: async (filters = {}) => {
    try {
      // DEVELOPMENT MODE: Mock CSV export
      if (process.env.NODE_ENV === 'development') {
        console.log('Mock exporting payments to CSV with filters:', filters);
        
        // Simulate API response delay
        await new Promise(resolve => setTimeout(resolve, 1000));
        
        // Create a mock CSV file with dummy data for download
        const csvContent = 
          "payment_id,invoice_id,amount,payment_method,status,created_at\n" +
          "1001,2001,500000,bank_transfer,success,2023-05-15\n" +
          "1002,2002,750000,midtrans_bca,success,2023-05-16\n" +
          "1003,2003,320000,midtrans_gopay,failed,2023-05-17\n";
        
        const blob = new Blob([csvContent], { type: 'text/csv' });
        const url = window.URL.createObjectURL(blob);
        const link = document.createElement('a');
        link.href = url;
        const date = new Date().toISOString().split('T')[0];
        link.setAttribute('download', `payment-report-${date}.csv`);
        document.body.appendChild(link);
        link.click();
        link.remove();
        
        return true;
      }
      
      // PRODUCTION MODE: Use real API
      const response = await api.get('/v1/payments/export', {
        params: filters,
        responseType: 'blob'
      });
      
      // Create download link and trigger download
      const url = window.URL.createObjectURL(new Blob([response.data]));
      const link = document.createElement('a');
      link.href = url;
      const date = new Date().toISOString().split('T')[0];
      link.setAttribute('download', `payment-report-${date}.csv`);
      document.body.appendChild(link);
      link.click();
      link.remove();
      
      return true;
    } catch (error) {
      console.error('Error exporting payments to CSV:', error);
      throw error;
    }
  }
};

export default adminPaymentService;
