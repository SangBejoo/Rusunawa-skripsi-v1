import React from 'react';
import { Outlet, useLocation } from 'react-router-dom';
import { Box, useColorModeValue } from '@chakra-ui/react';
import { useAuth } from '../../utils/authContext';
import AdminHeader from './AdminHeader';
import AdminSidebar from './AdminSidebar';

const Layout = () => {
  const { isAuthenticated } = useAuth();
  const location = useLocation();
  const bgColor = useColorModeValue('gray.50', 'gray.900');

  // Check if the current route is a public route (login, register, etc.)
  const isPublicRoute = 
    location.pathname.includes('/login') ||
    location.pathname.includes('/register') ||
    location.pathname.includes('/forgot-password') ||
    location.pathname.includes('/reset-password');

  // If on a public route, only render the Outlet without header/sidebar
  if (isPublicRoute) {
    return (
      <Box minH="100vh" bg={bgColor}>
        <Outlet />
      </Box>
    );
  }

  return (
    <Box minH="100vh" bg={bgColor}>
      <AdminSidebar />
      <Box ml={{ base: 0, md: 60 }} transition="margin-left .3s ease">
        <AdminHeader />
        <Box 
          as="main" 
          p={4} 
          mt={16}
        >
          <Outlet />
        </Box>
      </Box>
    </Box>
  );
};

export default Layout;
