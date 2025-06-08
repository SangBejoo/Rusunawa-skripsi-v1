/**
 * Environment variables access utility
 */

export const API_URL = process.env.REACT_APP_API_URL || 'http://localhost:8001';
export const APP_VERSION = process.env.REACT_APP_VERSION || '1.0.0';
export const APP_ENV = process.env.REACT_APP_ENV || 'development';

// Construct API paths with version
export const getApiPath = (path) => {
  // Remove leading slash if present
  const cleanPath = path.startsWith('/') ? path.substring(1) : path;
  return `${API_URL}/v1/${cleanPath}`;
};

export default {
  API_URL,
  APP_VERSION,
  APP_ENV,
  getApiPath,
};
