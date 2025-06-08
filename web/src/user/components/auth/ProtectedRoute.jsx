import React, { useEffect } from 'react';
import { Navigate, useLocation } from 'react-router-dom';
import { Box, Spinner, Flex } from '@chakra-ui/react';
import { useAuth } from '../../context/authContext';

const ProtectedRoute = ({ children }) => {
  const { currentUser, loading, verifyToken } = useAuth();
  const location = useLocation();
  
  useEffect(() => {
    // Verify token on protected route access
    if (!loading && !currentUser) {
      verifyToken();
    }
  }, [verifyToken, loading, currentUser]);

  if (loading) {
    return (
      <Flex justify="center" align="center" h="100vh">
        <Spinner 
          thickness="4px"
          speed="0.65s"
          emptyColor="gray.200"
          color="brand.500"
          size="xl"
        />
      </Flex>
    );
  }
  
  if (!currentUser) {
    // Redirect to login
    return <Navigate to="/admin/login" state={{ from: location }} replace />;
  }
  
  return children;
};

export default ProtectedRoute;
