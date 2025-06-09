import axios from 'axios';
import { API_BASE_URL } from '../../config/apiConfig';
import { createApiClient, handleApiError } from '../utils/apiHelper';

// Create API client with auth token
const api = createApiClient();

/**
 * Get all notifications for authenticated user
 * @param {Object} params - Query parameters
 * @returns {Promise} - List of notifications
 */
const getNotifications = async (params = {}) => {
  try {
    const response = await api.get('/notifications', { params });
    return response.data;
  } catch (error) {
    throw handleApiError(error);
  }
};

/**
 * Get unread notification count
 * @returns {Promise} - Unread notification count
 */
const getUnreadCount = async () => {
  try {
    const response = await api.get('/notifications/unread/count');
    return response.data;
  } catch (error) {
    throw handleApiError(error);
  }
};

/**
 * Mark notification as read
 * @param {number} notificationId - Notification ID
 * @returns {Promise} - Success response
 */
const markAsRead = async (notificationId) => {
  try {
    const response = await api.put(`/notifications/${notificationId}/read`);
    return response.data;
  } catch (error) {
    throw handleApiError(error);
  }
};

/**
 * Mark all notifications as read
 * @returns {Promise} - Success response
 */
const markAllAsRead = async () => {
  try {
    const response = await api.put('/notifications/read-all');
    return response.data;
  } catch (error) {
    throw handleApiError(error);
  }
};

/**
 * Delete notification
 * @param {number} notificationId - Notification ID
 * @returns {Promise} - Success response
 */
const deleteNotification = async (notificationId) => {
  try {
    const response = await api.delete(`/notifications/${notificationId}`);
    return response.data;
  } catch (error) {
    throw handleApiError(error);
  }
};

/**
 * Set notification preferences
 * @param {Object} preferences - Notification preferences
 * @returns {Promise} - Success response
 */
const setNotificationPreferences = async (preferences) => {
  try {
    const response = await api.put('/notifications/preferences', preferences);
    return response.data;
  } catch (error) {
    throw handleApiError(error);
  }
};

/**
 * Get notification preferences
 * @returns {Promise} - Notification preferences
 */
const getNotificationPreferences = async () => {
  try {
    const response = await api.get('/notifications/preferences');
    return response.data;
  } catch (error) {
    throw handleApiError(error);
  }
};

/**
 * Initialize WebSocket connection for real-time notifications
 * @param {Function} onMessage - Function to call when a new notification is received
 * @returns {WebSocket} - WebSocket instance
 */
const initializeNotificationSocket = (onMessage) => {
  const token = localStorage.getItem('admin-token');
  if (!token) return null;
  
  // Create WebSocket connection
  const socket = new WebSocket(`${API_BASE_URL.replace('http', 'ws')}/notifications/ws?token=${token}`);
  
  // Connection opened
  socket.addEventListener('open', (event) => {
    console.log('Connected to notification server');
  });
  
  // Listen for messages
  socket.addEventListener('message', (event) => {
    const notification = JSON.parse(event.data);
    if (onMessage) {
      onMessage(notification);
    }
  });
  
  // Connection closed
  socket.addEventListener('close', (event) => {
    console.log('Disconnected from notification server');
  });
  
  // Connection error
  socket.addEventListener('error', (event) => {
    console.error('Notification socket error:', event);
  });
  
  return socket;
};

const notificationService = {
  getNotifications,
  getUnreadCount,
  markAsRead,
  markAllAsRead,
  deleteNotification,
  setNotificationPreferences,
  getNotificationPreferences,
  initializeNotificationSocket
};

export default notificationService;
