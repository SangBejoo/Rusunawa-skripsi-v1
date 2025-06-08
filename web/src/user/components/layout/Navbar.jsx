import React from 'react';
import {
  Box,
  Flex,
  Text,
  IconButton,
  Button,
  Stack,
  Collapse,
  Icon,
  Avatar,
  Menu,
  MenuButton,
  MenuList,
  MenuItem,
  MenuDivider,
  useColorModeValue,
  useBreakpointValue,
  useDisclosure,
  HStack,
  Badge,
} from '@chakra-ui/react';
import { 
  HamburgerIcon,
  CloseIcon,
  BellIcon,
} from '@chakra-ui/icons';
import { FiChevronDown } from 'react-icons/fi';
import { useNavigate } from 'react-router-dom';
import { useAuth } from '../../context/authContext';

const Navbar = ({ onSidebarOpen }) => {
  const { isOpen, onToggle } = useDisclosure();
  const { currentUser, logout } = useAuth();
  const navigate = useNavigate();

  // Notifications - this would normally come from your notifications system
  const notifications = [
    { id: 1, message: 'New booking: Room 101', isRead: false },
    { id: 2, message: 'Payment approved', isRead: true },
    { id: 3, message: 'New issue reported: #4392', isRead: false }
  ];

  const unreadCount = notifications.filter(n => !n.isRead).length;

  const handleLogout = () => {
    logout();
    navigate('/admin/login');
  };

  return (
    <Box>
      <Flex
        bg={useColorModeValue('white', 'gray.800')}
        color={useColorModeValue('gray.600', 'white')}
        minH={'60px'}
        py={{ base: 2 }}
        px={{ base: 4, md: 8 }}
        borderBottom={1}
        borderStyle={'solid'}
        borderColor={useColorModeValue('gray.200', 'gray.900')}
        align={'center'}
        justify="space-between"
      >
        <IconButton
          display={{ base: 'flex', md: 'none' }}
          onClick={onSidebarOpen}
          variant="outline"
          aria-label="open menu"
          icon={<HamburgerIcon w={5} h={5} />}
        />

        <Text
          textAlign={useBreakpointValue({ base: 'center', md: 'left' })}
          fontFamily={'heading'}
          color={useColorModeValue('gray.800', 'white')}
          fontWeight="bold"
          fontSize="xl"
          display={{ base: 'flex', md: 'none' }}
        >
          Rusunawa
        </Text>

        <HStack spacing={3} alignItems={'center'}>
          <Box position="relative" mr={2}>
            <Menu>
              <MenuButton
                as={IconButton}
                size="md"
                variant="ghost"
                aria-label="open notification"
                icon={
                  <>
                    <BellIcon w={5} h={5} />
                    {unreadCount > 0 && (
                      <Badge
                        position="absolute"
                        top="-2px"
                        right="-2px"
                        fontSize="xs"
                        colorScheme="red"
                        borderRadius="full"
                      >
                        {unreadCount}
                      </Badge>
                    )}
                  </>
                }
              />
              <MenuList>
                <MenuItem fontWeight="bold">Notifications</MenuItem>
                <MenuDivider />
                {notifications.map(notification => (
                  <MenuItem key={notification.id}>
                    <Flex align="center" width="full">
                      {!notification.isRead && (
                        <Box
                          h="8px"
                          w="8px"
                          borderRadius="full"
                          bg="brand.500"
                          mr={2}
                        />
                      )}
                      <Text flexGrow={1}>{notification.message}</Text>
                    </Flex>
                  </MenuItem>
                ))}
                <MenuDivider />
                <MenuItem>View all notifications</MenuItem>
              </MenuList>
            </Menu>
          </Box>

          <Menu>
            <MenuButton
              py={2}
              transition="all 0.3s"
              _focus={{ boxShadow: 'none' }}
            >
              <HStack>
                <Avatar
                  size={'sm'}
                  name={currentUser?.name || 'Admin User'}
                  bg="brand.500"
                  color="white"
                />
                <Box display={{ base: 'none', md: 'flex' }}>
                  <FiChevronDown />
                </Box>
              </HStack>
            </MenuButton>
            <MenuList
              bg={useColorModeValue('white', 'gray.900')}
              borderColor={useColorModeValue('gray.200', 'gray.700')}
            >
              <MenuItem>Profile</MenuItem>
              <MenuItem>Settings</MenuItem>
              <MenuItem>Help & Support</MenuItem>
              <MenuDivider />
              <MenuItem onClick={handleLogout}>Logout</MenuItem>
            </MenuList>
          </Menu>
        </HStack>
      </Flex>
    </Box>
  );
};

export default Navbar;
