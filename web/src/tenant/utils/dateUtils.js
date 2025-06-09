/**
 * Utility functions for date manipulation and formatting
 */

/**
 * Format date into standard display format
 * @param {string|Date} date - The date to format
 * @param {boolean} includeTime - Whether to include time in the output
 * @returns {string} Formatted date string
 */
export const formatDate = (date, includeTime = false) => {
  if (!date) {
    return '-';
  }

  try {
    const dateObj = new Date(date);
    
    // Check if date is valid
    if (isNaN(dateObj.getTime())) {
      return '-';
    }
    
    const options = {
      year: 'numeric',
      month: 'long',
      day: 'numeric',
    };
    
    if (includeTime) {
      options.hour = 'numeric';
      options.minute = 'numeric';
    }
    
    return dateObj.toLocaleDateString('en-US', options);
  } catch (err) {
    console.error('Error formatting date:', err);
    return '-';
  }
};

/**
 * Format date in a short format (e.g., "Jun 15, 2023")
 * @param {string|Date} date - The date to format
 * @returns {string} Formatted date string
 */
export const formatShortDate = (date) => {
  if (!date) {
    return '-';
  }

  try {
    const dateObj = new Date(date);
    
    // Check if date is valid
    if (isNaN(dateObj.getTime())) {
      return '-';
    }
    
    const options = {
      year: 'numeric',
      month: 'short',
      day: 'numeric',
    };
    
    return dateObj.toLocaleDateString('en-US', options);
  } catch (err) {
    console.error('Error formatting date:', err);
    return '-';
  }
};

/**
 * Format date range for display
 * @param {string|Date} startDate - Start date
 * @param {string|Date} endDate - End date
 * @returns {string} Formatted date range string
 */
export const formatDateRange = (startDate, endDate) => {
  if (!startDate || !endDate) {
    return '-';
  }

  try {
    const start = new Date(startDate);
    const end = new Date(endDate);
    
    // Check if dates are valid
    if (isNaN(start.getTime()) || isNaN(end.getTime())) {
      return '-';
    }
    
    // If same month and year
    if (
      start.getMonth() === end.getMonth() &&
      start.getFullYear() === end.getFullYear()
    ) {
      return `${start.getDate()} - ${end.getDate()} ${start.toLocaleDateString('en-US', { month: 'long', year: 'numeric' })}`;
    }
    
    // If different month but same year
    if (start.getFullYear() === end.getFullYear()) {
      return `${start.toLocaleDateString('en-US', { month: 'short', day: 'numeric' })} - ${end.toLocaleDateString('en-US', { month: 'short', day: 'numeric', year: 'numeric' })}`;
    }
    
    // If different years
    return `${start.toLocaleDateString('en-US', { month: 'short', day: 'numeric', year: 'numeric' })} - ${end.toLocaleDateString('en-US', { month: 'short', day: 'numeric', year: 'numeric' })}`;
    
  } catch (err) {
    console.error('Error formatting date range:', err);
    return '-';
  }
};

/**
 * Calculate number of nights between two dates
 * @param {string|Date} startDate - Check-in date
 * @param {string|Date} endDate - Check-out date
 * @returns {number} Number of nights
 */
export const calculateNights = (startDate, endDate) => {
  if (!startDate || !endDate) {
    return 0;
  }

  try {
    const start = new Date(startDate);
    const end = new Date(endDate);
    
    // Check if dates are valid
    if (isNaN(start.getTime()) || isNaN(end.getTime())) {
      return 0;
    }
    
    // Calculate difference in days
    const diffTime = Math.abs(end - start);
    const diffDays = Math.ceil(diffTime / (1000 * 60 * 60 * 24));
    
    return diffDays;
  } catch (err) {
    console.error('Error calculating nights:', err);
    return 0;
  }
};

/**
 * Calculate number of months between two dates
 * @param {string|Date} startDate - Start date
 * @param {string|Date} endDate - End date
 * @returns {number} Number of months
 */
export const calculateMonths = (startDate, endDate) => {
  if (!startDate || !endDate) {
    return 0;
  }

  try {
    const start = new Date(startDate);
    const end = new Date(endDate);
    
    // Check if dates are valid
    if (isNaN(start.getTime()) || isNaN(end.getTime())) {
      return 0;
    }
    
    // Calculate months difference
    const monthDiff = (end.getFullYear() - start.getFullYear()) * 12 + 
                     (end.getMonth() - start.getMonth());
    
    // If end day is earlier than start day, subtract 1 month
    const adjustForDay = end.getDate() < start.getDate() ? -1 : 0;
    
    // Ensure at least 1 month is returned
    return Math.max(1, monthDiff + adjustForDay);
  } catch (err) {
    console.error('Error calculating months:', err);
    return 0;
  }
};

/**
 * Get today's date in ISO format (YYYY-MM-DD)
 * @returns {string} Today's date in ISO format
 */
export const getTodayISO = () => {
  const today = new Date();
  return today.toISOString().split('T')[0];
};

/**
 * Get a future date in ISO format (YYYY-MM-DD)
 * @param {number} days - Number of days in the future
 * @returns {string} Future date in ISO format
 */
export const getFutureDateISO = (days = 1) => {
  const date = new Date();
  date.setDate(date.getDate() + days);
  return date.toISOString().split('T')[0];
};

export default {
  formatDate,
  formatShortDate,
  formatDateRange,
  calculateNights,
  calculateMonths,
  getTodayISO,
  getFutureDateISO,
};
