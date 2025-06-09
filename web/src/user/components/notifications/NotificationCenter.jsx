import React, { useEffect } from 'react';
import {
  Box,
  Button,
  Flex,
  Text,
  Menu,
  MenuButton,
  MenuList,
  MenuItem,
  MenuDivider,
  IconButton,
  Badge,
  Spinner,
  useColorModeValue
} from '@chakra-ui/react';
import { BellIcon, CheckIcon } from '@chakra-ui/icons';
import { FiTrash2, FiCheckCircle, FiSettings } from 'react-icons/fi';
import { useNotifications } from '../../context/notificationContext';
import { Link } from 'react-router-dom';

// Format notification date
const formatNotificationDate = (dateString) => {
  const date = new Date(dateString);
  const now = new Date();
  const diffMs = now - date;
  
  // Less than a minute
  if (diffMs < 60000) {
    return 'Just now';
  }
  
  // Less than an hour
  const diffMinutes = Math.floor(diffMs / 60000);
  if (diffMinutes < 60) {
    return `${diffMinutes} minute${diffMinutes > 1 ? 's' : ''} ago`;
  }
  
  // Less than a day
  const diffHours = Math.floor(diffMinutes / 60);
  if (diffHours < 24) {
    return `${diffHours} hour${diffHours > 1 ? 's' : ''} ago`;
  }
  
  // Less than a week
  const diffDays = Math.floor(diffHours / 24);
  if (diffDays < 7) {
    return `${diffDays} day${diffDays > 1 ? 's' : ''} ago`;
  }
  
  // Format as date
  return date.toLocaleDateString();
};

// Get notification icon based on type
const getNotificationIcon = (type) => {
  switch (type) {
    case 'BOOKING':
      return '📅';
    case 'PAYMENT':
      return '💰';
    case 'ISSUE':
      return '⚠️';
    case 'DOCUMENT':
      return '📄';
    case 'SYSTEM':
      return '⚙️';
    default:
      return '🔔';
  }
};

const NotificationCenter = () => {
  const { 
    notifications, 
    unreadCount, 
    loading, 
    fetchNotifications,
    markAsRead,
    markAllAsRead,
    deleteNotification
  } = useNotifications();
  
  // Fetch notifications on first render
  useEffect(() => {
    fetchNotifications();
  }, []);
  
  const menuBg = useColorModeValue('white', 'gray.800');
  const readBg = useColorModeValue('gray.50', 'gray.700');
  const hoverBg = useColorModeValue('gray.100', 'gray.600');
  const unreadIndicatorColor = useColorModeValue('blue.500', 'blue.300');
  
  const handleNotificationClick = (notification) => {
    if (!notification.isRead) {
      markAsRead(notification.id);
    }
    
    // Navigate to relevant page if applicable
    // This will depend on your application's routing structure
    // and the notification type/data
  };
  
  return (
    <Menu closeOnSelect={false}>
      <MenuButton
        as={IconButton}
        aria-label="Notifications"
        icon={
          <Box position="relative">
            <BellIcon w={5} h={5} />
            {unreadCount > 0 && (
              <Badge
                colorScheme="red"
                borderRadius="full"
                position="absolute"
                top="-2px"
                right="-2px"
                fontSize="xs"
                fontWeight="bold"
                minWidth="18px"
                height="18px"
                textAlign="center"
                lineHeight="18px"
                p={0}
              >
                {unreadCount > 99 ? '99+' : unreadCount}
              </Badge>
            )}
          </Box>
        }
        size="md"
        variant="ghost"
      />
      <MenuList maxH="400px" w="300px" overflow="auto" bg={menuBg}>
        <Flex justify="space-between" align="center" px={3} py={2}>
          <Text fontWeight="bold">Notifications</Text>
          {unreadCount > 0 && (
            <Button
              size="xs"
              leftIcon={<CheckIcon />}
              onClick={markAllAsRead}
              colorScheme="blue"
              variant="outline"
            >
              Mark all read
            </Button>
          )}
        </Flex>
        
        <MenuDivider />
        
        {loading ? (
          <Box p={4} textAlign="center">
            <Spinner size="sm" color="blue.500" />
            <Text mt={1} fontSize="sm">Loading notifications...</Text>
          </Box>
        ) : notifications.length > 0 ? (
          <>
            {notifications.map((notification) => (
              <MenuItem 
                key={notification.id} 
                onClick={() => handleNotificationClick(notification)}
                _hover={{ bg: hoverBg }}
                bg={notification.isRead ? readBg : 'transparent'}
                position="relative"
                px={3}
                py={3}
              >
                <Flex width="100%">
                  {!notification.isRead && (
                    <Box
                      position="absolute"
                      left="0"
                      top="50%"
                      transform="translateY(-50%)"
                      width="3px"
                      height="70%"
                      bg={unreadIndicatorColor}
                      borderRadius="full"
                    />
                  )}
                  
                  <Box mr={3} fontSize="lg">
                    {getNotificationIcon(notification.type)}
                  </Box>
                  
                  <Box flex="1">
                    <Text fontSize="sm" fontWeight={notification.isRead ? 'normal' : 'medium'}>
                      {notification.title}
                    </Text>
                    <Text fontSize="xs" color="gray.500" noOfLines={2}>
                      {notification.message}
                    </Text>
                    <Text fontSize="xs" color="gray.500" mt={1}>
                      {formatNotificationDate(notification.createdAt)}
                    </Text>
                  </Box>
                  
                  <IconButton
                    size="xs"
                    icon={<FiTrash2 />}
                    aria-label="Delete notification"
                    variant="ghost"
                    colorScheme="red"
                    ml={2}
                    onClick={(e) => {
                      e.stopPropagation();
                      deleteNotification(notification.id);
                    }}
                  />
                </Flex>
              </MenuItem>
            ))}
            <MenuDivider />
            <MenuItem as={Link} to="/admin/notifications" icon={<FiSettings />}>
              <Text fontSize="sm">Manage All Notifications</Text>
            </MenuItem>
          </>
        ) : (
          <Box p={4} textAlign="center">
            <Text fontSize="sm" color="gray.500">
              No notifications yet
            </Text>
          </Box>
        )}
      </MenuList>
    </Menu>
  );
};

export default NotificationCenter;
