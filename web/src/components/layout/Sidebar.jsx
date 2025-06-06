import React from 'react';
import {
  Box,
  Flex,
  Icon,
  Text,
  VStack,
  Divider,
  Link as ChakraLink,
  useColorModeValue
} from '@chakra-ui/react';
import { Link, useLocation } from 'react-router-dom';
import {
  FiHome,
  FiUsers,
  FiKey,
  FiCalendar,
  FiFileText,
  FiAlertCircle,
  FiLogOut,
  FiUser,
  FiDollarSign,
  FiBarChart2,
  FiSettings,
  FiCreditCard
} from 'react-icons/fi';

const NavItem = ({ icon, children, to, onClick }) => {
  const location = useLocation();
  const isActive = location.pathname === to || location.pathname.startsWith(`${to}/`);
  const activeBg = useColorModeValue('brand.50', 'whiteAlpha.200');
  const hoverBg = useColorModeValue('gray.100', 'whiteAlpha.100');
  
  return (
    <ChakraLink
      as={to ? Link : 'button'}
      to={to}
      onClick={onClick}
      style={{ textDecoration: 'none' }}
      _focus={{ boxShadow: 'none' }}
      width="full"
    >
      <Flex
        align="center"
        px="4"
        py="3"
        cursor="pointer"
        role="group"
        fontWeight={isActive ? "semibold" : "normal"}
        bg={isActive ? activeBg : 'transparent'}
        color={isActive ? 'brand.600' : 'inherit'}
        borderLeft={isActive ? "4px" : "0px"}
        borderColor="brand.500"
        _hover={{ bg: hoverBg }}
        borderRadius="md"
      >
        {icon && (
          <Icon
            mr="3"
            fontSize="16"
            as={icon}
          />
        )}
        {children}
      </Flex>
    </ChakraLink>
  );
};

const Sidebar = ({ onLogout }) => {
  // Add this for debugging
  console.log("Sidebar component rendering");
  
  return (
    <Box
      as="aside"
      bg={useColorModeValue('white', 'gray.800')}
      borderRight="1px"
      borderRightColor={useColorModeValue('gray.200', 'gray.700')}
      w={{ base: 'full', md: 60 }}
      h="full"
      overflowY="auto"
      boxShadow="sm"
    >
      <Flex h="20" alignItems="center" justifyContent="space-between" px="4">
        <Text fontSize="2xl" fontWeight="bold" color="brand.500">
          Rusunawa Admin
        </Text>
      </Flex>

      <VStack spacing="1" align="stretch" px="2">
        <NavItem icon={FiHome} to="/admin/dashboard">
          Dashboard
        </NavItem>
        <NavItem icon={FiBarChart2} to="/admin/analytics">
          Analytics
        </NavItem>
        <NavItem icon={FiUsers} to="/admin/users">
          Users
        </NavItem>
        <NavItem icon={FiUser} to="/admin/tenants">
          Tenants
        </NavItem>
        <NavItem icon={FiKey} to="/admin/rooms">
          Rooms
        </NavItem>
        <NavItem icon={FiCalendar} to="/admin/bookings">
          Bookings
        </NavItem>
        <NavItem icon={FiFileText} to="/admin/invoices">
          Invoices
        </NavItem>
        <NavItem icon={FiCreditCard} to="/admin/payments">
          Payments
        </NavItem>
        <NavItem icon={FiAlertCircle} to="/admin/issues">
          Issues
        </NavItem>
        <NavItem icon={FiSettings} to="/admin/settings">
          Settings
        </NavItem>

        <Divider my="4" />
        
        <NavItem icon={FiLogOut} onClick={onLogout}>
          Logout
        </NavItem>
      </VStack>
    </Box>
  );
};

export default Sidebar;
