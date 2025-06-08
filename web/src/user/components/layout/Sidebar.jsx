import React from 'react';
import { NavLink as RouterLink, useLocation } from 'react-router-dom';
import {
  Box,
  CloseButton,
  Flex,
  Icon,
  useColorModeValue,
  Link,
  Drawer,
  DrawerContent,
  Text,
  useDisclosure,
  BoxProps,
  FlexProps,
  Image,
} from '@chakra-ui/react';
import {
  FiHome,
  FiTrendingUp,
  FiUsers,
  FiSettings,
  FiCalendar,
  FiDollarSign,
  FiFolder,
  FiAlertCircle,
  FiList,
} from 'react-icons/fi';
import { IconType } from 'react-icons';
import logo from '../../../assets/images/rusunawa-logo.png';

/**
 * @typedef {Object} LinkItemProps
 * @property {string} name
 * @property {IconType} icon
 * @property {string} path
 */

const LinkItems = [
  { name: 'Dashboard', icon: FiHome, path: '/admin/dashboard' },
  { name: 'Tenants', icon: FiUsers, path: '/admin/tenants' },
  { name: 'Rooms', icon: FiList, path: '/admin/rooms' },
  { name: 'Bookings', icon: FiCalendar, path: '/admin/bookings' },
  { name: 'Payments', icon: FiDollarSign, path: '/admin/payments' },
  { name: 'Documents', icon: FiFolder, path: '/admin/documents' },
  { name: 'Issues', icon: FiAlertCircle, path: '/admin/issues' },
  { name: 'Analytics', icon: FiTrendingUp, path: '/admin/analytics' },
  { name: 'Settings', icon: FiSettings, path: '/admin/settings' },
];

const Sidebar = ({ onClose, ...rest }) => {
  const location = useLocation();
  
  return (
    <Box
      transition="3s ease"
      bg={useColorModeValue('white', 'gray.900')}
      borderRight="1px"
      borderRightColor={useColorModeValue('gray.200', 'gray.700')}
      w={{ base: 'full', md: 60 }}
      pos="fixed"
      h="full"
      {...rest}
    >
      <Flex h="20" alignItems="center" mx="8" justifyContent="space-between">
        <Flex alignItems="center">
          <Image src={logo} h="40px" mr={2} />
          <Text fontSize="lg" fontWeight="bold" color="brand.500">
            Rusunawa Admin
          </Text>
        </Flex>
        <CloseButton display={{ base: 'flex', md: 'none' }} onClick={onClose} />
      </Flex>
      
      {LinkItems.map((link) => (
        <NavItem 
          key={link.name} 
          icon={link.icon} 
          path={link.path}
          isActive={location.pathname === link.path}
        >
          {link.name}
        </NavItem>
      ))}
    </Box>
  );
};

const NavItem = ({ icon, children, path, isActive, ...rest }) => {
  return (
    <Link
      as={RouterLink}
      to={path}
      style={{ textDecoration: 'none' }}
      _focus={{ boxShadow: 'none' }}
    >
      <Flex
        align="center"
        p="4"
        mx="4"
        borderRadius="lg"
        role="group"
        cursor="pointer"
        bg={isActive ? 'brand.500' : 'transparent'}
        color={isActive ? 'white' : 'inherit'}
        _hover={{
          bg: 'brand.400',
          color: 'white',
        }}
        {...rest}
      >
        {icon && (
          <Icon
            mr="4"
            fontSize="16"
            as={icon}
          />
        )}
        {children}
      </Flex>
    </Link>
  );
};

const MobileSidebar = ({ isOpen, onClose }) => {
  return (
    <Drawer
      autoFocus={false}
      isOpen={isOpen}
      placement="left"
      onClose={onClose}
      returnFocusOnClose={false}
      onOverlayClick={onClose}
      size="full"
    >
      <DrawerContent>
        <Sidebar onClose={onClose} />
      </DrawerContent>
    </Drawer>
  );
};

export { Sidebar, MobileSidebar };
