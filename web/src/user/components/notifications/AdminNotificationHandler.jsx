import React, { useEffect, useCallback } from 'react';
import { useToast } from '@chakra-ui/react';
import { useNotifications } from '../../context/notificationContext';

/**
 * Component to handle real-time notifications for administrative actions
 * This acts as a service component with no UI
 */
const AdminNotificationHandler = () => {
  const { notifications, markAsRead } = useNotifications();
  const toast = useToast();
  
  // Show toast notifications for unread notifications
  const handleNewNotifications = useCallback(() => {
    const unreadNotifications = notifications.filter(n => !n.isRead);
    
    unreadNotifications.forEach(notification => {
      // Show toast for new notification
      toast({
        title: notification.title,
        description: notification.message,
        status: getNotificationStatus(notification.type),
        duration: 5000,
        isClosable: true,
        onClose: () => markAsRead(notification.id)
      });
    });
  }, [notifications, toast, markAsRead]);
  
  // Determine toast status based on notification type
  const getNotificationStatus = (type) => {
    switch (type) {
      case 'BOOKING':
      case 'DOCUMENT':
        return 'info';
      case 'PAYMENT':
        return 'success';
      case 'ISSUE':
        return 'warning';
      case 'SYSTEM':
        return 'info';
      default:
        return 'info';
    }
  };
  
  // Check for new notifications when the notifications array changes
  useEffect(() => {
    handleNewNotifications();
  }, [handleNewNotifications]);

  // This component doesn't render anything
  return null;
};

export default AdminNotificationHandler;
