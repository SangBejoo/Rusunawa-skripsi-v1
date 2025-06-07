/**
 * Format a number as currency (Indonesian Rupiah)
 * @param {number} amount - The amount to format
 * @param {boolean} includeRp - Whether to include the "Rp" prefix
 * @returns {string} Formatted currency string
 */
export const formatCurrency = (amount, includeRp = true) => {
  if (amount === null || amount === undefined) return includeRp ? 'Rp 0' : '0';
  
  const formatter = new Intl.NumberFormat('id-ID', {
    style: 'currency',
    currency: 'IDR',
    minimumFractionDigits: 0,
    maximumFractionDigits: 0,
  });
  
  const formatted = formatter.format(amount);
  
  // If includeRp is false, remove the "Rp" prefix and any non-breaking spaces
  return includeRp ? formatted : formatted.replace(/^(Rp|Rp\s)/, '');
};

/**
 * Format a date string in a localized format
 * @param {string|Date} date - The date to format
 * @returns {string} Formatted date string
 */
export const formatDate = (date) => {
  if (!date) return '-';
  
  try {
    const dateObj = new Date(date);
    if (isNaN(dateObj.getTime())) return '-';
    
    return dateObj.toLocaleDateString('id-ID', {
      day: '2-digit',
      month: 'short',
      year: 'numeric'
    });
  } catch (error) {
    console.error('Error formatting date:', error);
    return '-';
  }
};

/**
 * Format a date with time
 * @param {string|Date} date - The date to format
 * @returns {string} Formatted date and time string
 */
export const formatDateTime = (date) => {
  if (!date) return '-';
  
  try {
    const dateObj = new Date(date);
    if (isNaN(dateObj.getTime())) return '-';
    
    return dateObj.toLocaleDateString('id-ID', {
      day: '2-digit',
      month: 'short',
      year: 'numeric',
      hour: '2-digit',
      minute: '2-digit'
    });
  } catch (error) {
    console.error('Error formatting date and time:', error);
    return '-';
  }
};

/**
 * Get the appropriate color scheme for a status
 * @param {string} status - The status value
 * @returns {string} Chakra UI color scheme name
 */
export const getStatusColor = (status) => {
  if (!status) return 'gray';
  
  const statusMap = {
    // General statuses
    'active': 'green',
    'inactive': 'gray',
    'pending': 'yellow',
    'completed': 'blue',
    'cancelled': 'gray',
    
    // Booking statuses
    'approved': 'green',
    'rejected': 'red',
    'checked_in': 'teal',
    'checked_out': 'purple',
    
    // Payment statuses
    'paid': 'green',
    'unpaid': 'red',
    'partial': 'yellow',
    'refunded': 'purple',
    'failed': 'red',
    'waiting_approval': 'orange',
    'success': 'green',
    'expired': 'gray',
    
    // Document statuses
    'verified': 'green',
    'unverified': 'yellow',
    'expired': 'red',
    'default': 'gray'
  };
  
  // Return the color scheme for the status or default to gray
  return statusMap[status.toLowerCase()] || statusMap.default || 'gray';
};

/**
 * Capitalize the first letter of each word in a string
 * @param {string} str - The string to capitalize
 * @returns {string} Capitalized string
 */
export const capitalizeWords = (str) => {
  if (!str) return '';
  return str
    .split('_')
    .map(word => word.charAt(0).toUpperCase() + word.slice(1).toLowerCase())
    .join(' ');
};