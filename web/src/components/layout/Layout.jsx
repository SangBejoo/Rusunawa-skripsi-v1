import React from 'react';
import { Outlet, useLocation } from 'react-router-dom';
import { Box } from '@chakra-ui/react';
import Navbar from './Navbar';
import Sidebar from './Sidebar';
import Footer from './Footer';
import { useAuth } from '../../utils/authContext';

const Layout = () => {
  const { isAuthenticated } = useAuth();
  const location = useLocation();
  
  // Check if the current route is a public route
  const isPublicRoute = ['/login', '/register', '/forgot-password', '/reset-password'].includes(location.pathname);
  
  // Simple layout for public routes, full layout for authenticated routes
  return (
    <Box>
      <Navbar />
      
      {isAuthenticated && !isPublicRoute ? (
        <Box display="flex" minH="calc(100vh - 60px)">
          <Sidebar />
          <Box flex="1" p={4} ml={{ base: 0, md: "250px" }} transition="margin-left 0.5s">
            <Outlet />
          </Box>
        </Box>
      ) : (
        <Box py={8}>
          <Outlet />
        </Box>
      )}
      
      <Footer />
    </Box>
  );
};

export default Layout;
