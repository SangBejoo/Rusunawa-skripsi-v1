import React, { createContext, useState, useContext, useEffect } from 'react';
import notificationService from '../services/notificationService';
import { useAuth } from './authContext';

// Create context
const NotificationContext = createContext(null);

// Provider component
export const NotificationProvider = ({ children }) => {
  const [notifications, setNotifications] = useState([]);
  const [unreadCount, setUnreadCount] = useState(0);
  const [loading, setLoading] = useState(false);
  const [socket, setSocket] = useState(null);
  
  const { isAuthenticated } = useAuth();
  
  // Fetch notifications when authenticated
  useEffect(() => {
    if (isAuthenticated) {
      fetchNotifications();
      fetchUnreadCount();
      initializeSocket();
      
      // Periodic refresh of unread count
      const interval = setInterval(fetchUnreadCount, 60000); // every minute
      
      return () => {
        clearInterval(interval);
        if (socket) {
          socket.close();
        }
      };
    }
  }, [isAuthenticated]);
  
  const fetchNotifications = async (limit = 10) => {
    setLoading(true);
    try {
      const response = await notificationService.getNotifications({ limit });
      setNotifications(response.data || []);
    } catch (error) {
      console.error('Error fetching notifications:', error);
    } finally {
      setLoading(false);
    }
  };
  
  const fetchUnreadCount = async () => {
    try {
      const response = await notificationService.getUnreadCount();
      setUnreadCount(response.data?.count || 0);
    } catch (error) {
      console.error('Error fetching unread count:', error);
    }
  };
  
  const initializeSocket = () => {
    const handleNewNotification = (notification) => {
      // Add new notification to top of list
      setNotifications(prev => [notification, ...prev]);
      
      // Increase unread count
      setUnreadCount(prev => prev + 1);
    };
    
    const ws = notificationService.initializeNotificationSocket(handleNewNotification);
    setSocket(ws);
  };
  
  const markAsRead = async (notificationId) => {
    try {
      await notificationService.markAsRead(notificationId);
      
      // Update notifications list
      setNotifications(prev => 
        prev.map(n => 
          n.id === notificationId ? { ...n, isRead: true } : n
        )
      );
      
      // Update unread count
      const targetNotification = notifications.find(n => n.id === notificationId);
      if (targetNotification && !targetNotification.isRead) {
        setUnreadCount(prev => Math.max(0, prev - 1));
      }
    } catch (error) {
      console.error('Error marking notification as read:', error);
    }
  };
  
  const markAllAsRead = async () => {
    try {
      await notificationService.markAllAsRead();
      
      // Update all notifications to read
      setNotifications(prev => 
        prev.map(n => ({ ...n, isRead: true }))
      );
      
      // Reset unread count
      setUnreadCount(0);
    } catch (error) {
      console.error('Error marking all notifications as read:', error);
    }
  };
  
  const deleteNotification = async (notificationId) => {
    try {
      await notificationService.deleteNotification(notificationId);
      
      // Remove from notifications list
      const targetNotification = notifications.find(n => n.id === notificationId);
      setNotifications(prev => 
        prev.filter(n => n.id !== notificationId)
      );
      
      // Update unread count if necessary
      if (targetNotification && !targetNotification.isRead) {
        setUnreadCount(prev => Math.max(0, prev - 1));
      }
    } catch (error) {
      console.error('Error deleting notification:', error);
    }
  };
  
  // Context value
  const value = {
    notifications,
    unreadCount,
    loading,
    fetchNotifications,
    markAsRead,
    markAllAsRead,
    deleteNotification,
  };
  
  return (
    <NotificationContext.Provider value={value}>
      {children}
    </NotificationContext.Provider>
  );
};

// Custom hook for using notification context
export const useNotifications = () => {
  const context = useContext(NotificationContext);
  if (!context) {
    throw new Error('useNotifications must be used within a NotificationProvider');
  }
  return context;
};

export default NotificationContext;
