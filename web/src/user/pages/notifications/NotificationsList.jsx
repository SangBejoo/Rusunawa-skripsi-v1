import React, { useState, useEffect } from 'react';
import {
  Box,
  Heading,
  VStack,
  HStack,
  Text,
  Badge,
  IconButton,
  Button,
  Flex,
  Menu,
  MenuButton,
  MenuList,
  MenuItem,
  Divider,
  useColorModeValue,
  Spinner,
  Alert,
  AlertIcon,
  Select
} from '@chakra-ui/react';
import { 
  FiTrash2, 
  FiMoreVertical, 
  FiCheck, 
  FiCheckCircle, 
  FiFilter 
} from 'react-icons/fi';
import AdminLayout from '../../components/layout/AdminLayout';
import { useNotifications } from '../../context/notificationContext';
import { formatDistance } from 'date-fns';

const NotificationsList = () => {
  const { 
    notifications, 
    loading, 
    fetchNotifications, 
    markAsRead, 
    markAllAsRead, 
    deleteNotification 
  } = useNotifications();
  
  const [typeFilter, setTypeFilter] = useState('');
  const [readFilter, setReadFilter] = useState('');
  
  // Get filtered notifications
  const filteredNotifications = notifications.filter(notification => {
    const matchesType = typeFilter ? notification.type === typeFilter : true;
    const matchesReadStatus = readFilter 
      ? (readFilter === 'read' ? notification.isRead : !notification.isRead)
      : true;
    
    return matchesType && matchesReadStatus;
  });
  
  // Fetch notifications on mount
  useEffect(() => {
    fetchNotifications(100); // Fetch up to 100 notifications
  }, [fetchNotifications]);
  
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
  
  // Get relative time
  const getRelativeTime = (dateString) => {
    try {
      return formatDistance(new Date(dateString), new Date(), { addSuffix: true });
    } catch (error) {
      return 'Unknown time';
    }
  };
  
  const cardBg = useColorModeValue('white', 'gray.700');
  const readBg = useColorModeValue('gray.50', 'gray.600');
  
  return (
    <AdminLayout>
      <Box>
        <Heading size="lg" mb={5}>Notifications</Heading>
        
        <Flex 
          justify="space-between" 
          mb={5} 
          direction={{ base: 'column', md: 'row' }}
          gap={4}
        >
          <HStack>
            <Select 
              placeholder="Filter by type" 
              onChange={(e) => setTypeFilter(e.target.value)}
              value={typeFilter}
              bg="white"
              minW="150px"
            >
              <option value="BOOKING">Bookings</option>
              <option value="PAYMENT">Payments</option>
              <option value="ISSUE">Issues</option>
              <option value="DOCUMENT">Documents</option>
              <option value="SYSTEM">System</option>
            </Select>
            
            <Select 
              placeholder="All notifications" 
              onChange={(e) => setReadFilter(e.target.value)}
              value={readFilter}
              bg="white"
              minW="150px"
            >
              <option value="read">Read</option>
              <option value="unread">Unread</option>
            </Select>
          </HStack>
          
          <Button 
            leftIcon={<FiCheckCircle />} 
            colorScheme="blue" 
            onClick={markAllAsRead}
            isDisabled={notifications.every(n => n.isRead)}
          >
            Mark all as read
          </Button>
        </Flex>
        
        {loading ? (
          <Flex justify="center" align="center" py={10}>
            <Spinner size="xl" />
          </Flex>
        ) : filteredNotifications.length > 0 ? (
          <VStack spacing={4} align="stretch">
            {filteredNotifications.map(notification => (
              <Box 
                key={notification.id}
                p={4}
                bg={notification.isRead ? readBg : cardBg}
                borderRadius="md"
                borderWidth="1px"
                borderLeftWidth="5px"
                borderLeftColor={notification.isRead ? 'gray.300' : 'blue.500'}
              >
                <Flex justify="space-between" align="flex-start">
                  <HStack align="flex-start" spacing={3}>
                    <Box fontSize="xl">
                      {getNotificationIcon(notification.type)}
                    </Box>
                    
                    <Box flex="1">
                      <HStack mb={1}>
                        <Text 
                          fontWeight={notification.isRead ? 'normal' : 'bold'}
                        >
                          {notification.title}
                        </Text>
                        <Badge colorScheme={notification.isRead ? 'gray' : 'blue'}>
                          {notification.isRead ? 'Read' : 'New'}
                        </Badge>
                      </HStack>
                      
                      <Text color="gray.600" mb={2}>
                        {notification.message}
                      </Text>
                      
                      <Text fontSize="sm" color="gray.500">
                        {getRelativeTime(notification.createdAt)}
                      </Text>
                    </Box>
                  </HStack>
                  
                  <Menu>
                    <MenuButton 
                      as={IconButton}
                      icon={<FiMoreVertical />} 
                      variant="ghost"
                      size="sm"
                    />
                    <MenuList>
                      {!notification.isRead && (
                        <MenuItem 
                          icon={<FiCheck />} 
                          onClick={() => markAsRead(notification.id)}
                        >
                          Mark as read
                        </MenuItem>
                      )}
                      <MenuItem 
                        icon={<FiTrash2 />} 
                        onClick={() => deleteNotification(notification.id)}
                      >
                        Delete
                      </MenuItem>
                    </MenuList>
                  </Menu>
                </Flex>
              </Box>
            ))}
          </VStack>
        ) : (
          <Alert status="info">
            <AlertIcon />
            No notifications found. {readFilter || typeFilter ? 'Try changing your filters.' : ''}
          </Alert>
        )}
      </Box>
    </AdminLayout>
  );
};

export default NotificationsList;
