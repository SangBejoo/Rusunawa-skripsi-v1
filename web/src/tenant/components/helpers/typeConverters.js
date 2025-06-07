/**
 * Utility functions to convert between frontend and backend data types
 */

// Convert API timestamp strings to JavaScript Date objects
export const toDate = (timestamp) => {
  if (!timestamp) return null;
  
  try {
    // If it's already a Date object, return it
    if (timestamp instanceof Date) return timestamp;
    
    // Handle string timestamps
    if (typeof timestamp === 'string') {
      return new Date(timestamp);
    }
    
    // Handle proto timestamp objects with seconds and nanos
    if (timestamp.seconds) {
      const seconds = typeof timestamp.seconds === 'string' 
        ? parseInt(timestamp.seconds) 
        : timestamp.seconds;
      
      const nanos = timestamp.nanos || 0;
      return new Date((seconds * 1000) + (nanos / 1000000));
    }
    
    return null;
  } catch (error) {
    console.error('Error converting timestamp to Date:', error);
    return null;
  }
};

// Convert JavaScript Date objects to ISO strings for API requests
export const toISOString = (date) => {
  if (!date) return null;
  
  try {
    // If it's already a string, validate it's an ISO format
    if (typeof date === 'string') {
      // Simple validation of ISO format
      if (/^\d{4}-\d{2}-\d{2}T\d{2}:\d{2}:\d{2}/.test(date)) {
        return date;
      }
      // If not ISO format, try to convert it
      return new Date(date).toISOString();
    }
    
    // If it's a Date object, convert to ISO string
    if (date instanceof Date) {
      return date.toISOString();
    }
    
    return null;
  } catch (error) {
    console.error('Error converting date to ISO string:', error);
    return null;
  }
};

// Ensure a value is a number
export const toNumber = (value, defaultValue = 0) => {
  if (value === null || value === undefined) return defaultValue;
  
  if (typeof value === 'number') return value;
  
  if (typeof value === 'string') {
    const parsed = parseFloat(value);
    return isNaN(parsed) ? defaultValue : parsed;
  }
  
  return defaultValue;
};

// Ensure a value is an integer
export const toInteger = (value, defaultValue = 0) => {
  if (value === null || value === undefined) return defaultValue;
  
  if (typeof value === 'number') return Math.floor(value);
  
  if (typeof value === 'string') {
    const parsed = parseInt(value, 10);
    return isNaN(parsed) ? defaultValue : parsed;
  }
  
  return defaultValue;
};

// Format currency values
export const formatCurrency = (amount, currency = 'IDR') => {
  const numericAmount = toNumber(amount);
  
  try {
    return new Intl.NumberFormat('id-ID', {
      style: 'currency',
      currency: currency,
      minimumFractionDigits: 0
    }).format(numericAmount);
  } catch (error) {
    console.error('Error formatting currency:', error);
    return `Rp ${numericAmount.toLocaleString('id-ID')}`;
  }
};

// Format date values
export const formatDate = (date, options = {}) => {
  const dateObj = toDate(date);
  if (!dateObj) return '';
  
  try {
    return dateObj.toLocaleDateString('id-ID', {
      year: 'numeric',
      month: 'long',
      day: 'numeric',
      ...options
    });
  } catch (error) {
    console.error('Error formatting date:', error);
    return dateObj.toLocaleDateString('id-ID');
  }
};

// Helper to adapt backend enums to frontend display strings
export const adaptEnumToDisplay = (value, mapping) => {
  return mapping[value] || value;
};

// Predefined mappings for common enums
export const statusDisplayMap = {
  'pending': 'Pending',
  'approved': 'Approved',
  'rejected': 'Rejected',
  'cancelled': 'Cancelled',
  'completed': 'Completed',
  'paid': 'Paid',
  'failed': 'Failed',
  'refunded': 'Refunded',
  'expired': 'Expired',
  'waiting_approval': 'Waiting Approval'
};

export const roomTypeDisplayMap = {
  'perempuan': 'Female Students',
  'laki_laki': 'Male Students',
  'VIP': 'VIP Room',
  'ruang_rapat': 'Meeting Room'
};

export const rentalTypeDisplayMap = {
  'harian': 'Daily',
  'bulanan': 'Monthly'
};

export const tenantTypeDisplayMap = {
  'mahasiswa': 'Student',
  'non_mahasiswa': 'Non-Student',
  '1': 'Student', // Using type_id
  '2': 'Non-Student' // Using type_id
};

export const genderDisplayMap = {
  'L': 'Male',
  'P': 'Female'
};
