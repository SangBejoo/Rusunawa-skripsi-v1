/**
 * Format a date value safely to a localized string
 * @param {*} timestamp - The date value to format (could be protobuf timestamp, ISO string, Date object)
 * @param {string} fallback - Value to return if date is invalid
 * @returns {string} Formatted date string
 */
export const formatDate = (timestamp, fallback = 'N/A') => {
  if (!timestamp) return fallback;
  
  try {
    // Handle protobuf timestamp format which could be in different shapes
    if (typeof timestamp === 'object') {
      // Check for seconds and nanos (protobuf Timestamp)
      if (timestamp.seconds !== undefined) {
        const seconds = Number(timestamp.seconds);
        const milliseconds = seconds * 1000 + (timestamp.nanos ? timestamp.nanos / 1000000 : 0);
        return new Date(milliseconds).toLocaleDateString();
      }
      
      // Handle Firestore timestamp format
      if (timestamp._seconds !== undefined) {
        return new Date(timestamp._seconds * 1000).toLocaleDateString();
      }
      
      // If it's a Date object
      if (timestamp instanceof Date) {
        return timestamp.toLocaleDateString();
      }
      
      // Handle Date objects that get serialized as objects with date fields
      if (timestamp.year || timestamp.date) {
        // Try to reconstruct from fields
        try {
          const year = timestamp.year || timestamp.getFullYear();
          const month = (timestamp.month !== undefined) ? timestamp.month : timestamp.getMonth();
          const day = timestamp.day || timestamp.date || timestamp.getDate();
          return new Date(year, month, day).toLocaleDateString();
        } catch (e) {
          console.warn("Could not parse date from object fields", timestamp);
        }
      }
      
      // For any other object format, try JSON timestamp
      if (timestamp.toJSON) {
        return new Date(timestamp.toJSON()).toLocaleDateString();
      }
    }
    
    // Handle ISO string or epoch timestamp
    if (typeof timestamp === 'string' || typeof timestamp === 'number') {
      const date = new Date(timestamp);
      return isNaN(date.getTime()) ? fallback : date.toLocaleDateString();
    }
    
    console.warn('Unknown date format:', timestamp);
    return fallback;
  } catch (e) {
    console.error('Date formatting error:', e, 'for timestamp:', JSON.stringify(timestamp));
    return fallback;
  }
};

/**
 * Format a number as IDR currency
 * @param {number} amount - The amount to format
 * @returns {string} Formatted currency string
 */
export const formatCurrency = (amount) => {
  if (amount === undefined || amount === null) return 'N/A';
  
  return new Intl.NumberFormat('id-ID', {
    style: 'currency',
    currency: 'IDR',
    minimumFractionDigits: 0,
    maximumFractionDigits: 0
  }).format(amount);
};

/**
 * Format a date string to a readable format
 * @param {string|Date} date - Date to format
 * @param {Object} options - Intl.DateTimeFormat options
 * @returns {string} Formatted date string
 */
export const formatDateString = (date, options = {}) => {
  if (!date) return 'N/A';
  
  const defaultOptions = {
    year: 'numeric',
    month: 'long',
    day: 'numeric'
  };
  
  const mergedOptions = { ...defaultOptions, ...options };
  
  try {
    return new Date(date).toLocaleDateString('id-ID', mergedOptions);
  } catch (e) {
    console.error('Error formatting date:', e);
    return 'Invalid Date';
  }
};

/**
 * Format a date with time
 * @param {string|Date} date - Date to format
 * @returns {string} Formatted datetime string
 */
export const formatDateTime = (date) => {
  if (!date) return 'N/A';
  
  try {
    return new Date(date).toLocaleString('id-ID', {
      year: 'numeric',
      month: 'long',
      day: 'numeric',
      hour: '2-digit',
      minute: '2-digit'
    });
  } catch (e) {
    console.error('Error formatting datetime:', e);
    return 'Invalid Date';
  }
};

/**
 * Get color scheme for status badges
 * @param {string} status - Status value
 * @returns {string} Color scheme name
 */
export const getStatusColor = (status) => {
  if (!status) return 'gray';
  
  switch (status.toLowerCase()) {
    case 'pending': return 'yellow';
    case 'approved': return 'green';
    case 'completed': return 'blue';
    case 'rejected': return 'red';
    case 'cancelled': return 'gray';
    case 'paid': return 'green';
    case 'failed': return 'red';
    case 'refunded': return 'purple';
    default: return 'gray';
  }
};