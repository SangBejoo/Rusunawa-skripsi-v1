/**
 * Utility functions for API handling
 */

/**
 * Validate an ID value to ensure it's usable in API calls
 * @param {string|number} id - The ID to validate
 * @returns {number|null} - The validated ID as a number or null if invalid
 */
export const validateId = (id) => {
  if (id === undefined || id === null) {
    return null;
  }
  
  // Convert to number if it's a string
  const numId = typeof id === 'string' ? parseInt(id, 10) : id;
  
  // Check if it's a valid number
  if (isNaN(numId) || numId <= 0) {
    return null;
  }
  
  return numId;
};

/**
 * Handle API errors with context
 * @param {Error} error - The error object from axios or other source
 * @param {string} context - Description of what was being attempted
 * @param {Object} options - Additional options
 * @param {boolean} options.throw - Whether to throw the error (default: true)
 * @param {Function} options.errorHandler - Custom error handler function
 * @returns {Object} - Error information object
 */
export const handleApiError = (error, context, options = {}) => {
  const { throw: shouldThrow = true, errorHandler } = options;
  
  // Extract error details
  const status = error.response?.status || 0;
  const message = error.response?.data?.message || 
                 error.response?.data?.error || 
                 error.message || 
                 'Unknown error occurred';
                 
  // Log the error with context
  console.error(`API Error (${context}): ${message}`, {
    status,
    details: error.response?.data || error,
    url: error.config?.url || 'unknown URL'
  });
  
  // Create error info object
  const errorInfo = {
    status,
    message,
    context,
    originalError: error
  };
  
  // Call custom handler if provided
  if (errorHandler) {
    errorHandler(errorInfo);
  }
  
  // Throw error if requested
  if (shouldThrow) {
    // Create new error with better message
    const enhancedError = new Error(`${context}: ${message}`);
    enhancedError.status = status;
    enhancedError.context = context;
    enhancedError.originalError = error;
    throw enhancedError;
  }
  
  return errorInfo;
};

/**
 * Safely extract and validate ID from URL parameters
 * @param {string|number} paramId - The ID from URL parameters
 * @param {string} paramName - The parameter name for error context (default: 'ID')
 * @returns {number} - Validated numeric ID
 * @throws {Error} - If ID is invalid
 */
export const safeParamId = (paramId, paramName = 'ID') => {
  const validId = validateId(paramId);
  if (validId === null) {
    throw new Error(`Invalid ${paramName}: ${paramId}`);
  }
  return validId;
};

export default {
  validateId,
  handleApiError,
  safeParamId
};
