import React from 'react';
import { Outlet, useLocation } from 'react-router-dom';
import { Box } from '@chakra-ui/react';
import TenantNavbar from './TenantNavbar';
import TenantSidebar from './TenantSidebar';
import Footer from '../layout/Footer';
import { useTenantAuth } from '../../utils/tenantAuthContext';

const TenantLayout = () => {
  const { isAuthenticated } = useTenantAuth();
  const location = useLocation();
  
  // Check if the current route is a public route
  const isPublicRoute = ['/tenant/login', '/tenant/register', '/tenant/forgot-password', '/tenant/reset-password'].includes(location.pathname);
  
  return (
    <Box>
      <TenantNavbar />
      
      {isAuthenticated && !isPublicRoute ? (
        <Box display="flex" minH="calc(100vh - 60px)">
          <TenantSidebar />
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

export default TenantLayout;
