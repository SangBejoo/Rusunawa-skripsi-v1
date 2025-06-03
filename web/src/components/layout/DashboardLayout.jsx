import React, { useState, useEffect } from 'react';
import {
  Box,
  Drawer,
  DrawerContent,
  useColorModeValue,
  useDisclosure
} from '@chakra-ui/react';
import { useNavigate } from 'react-router-dom';
import { useAuth } from '../../utils/authContext';
import Sidebar from './Sidebar';
import Header from './Header';

const DashboardLayout = ({ children }) => {
  const { isAuthenticated, loading, logout } = useAuth();
  const navigate = useNavigate();
  const { isOpen, onOpen, onClose } = useDisclosure();
  const bgColor = useColorModeValue('gray.50', 'gray.900');

  // Add this for debugging
  console.log("DashboardLayout rendering, isAuthenticated:", isAuthenticated);

  useEffect(() => {
    // If not authenticated and not loading, redirect to login
    if (!isAuthenticated && !loading) {
      navigate('/admin/login');
    }
  }, [isAuthenticated, loading, navigate]);

  // If still loading, don't render content yet
  if (loading) {
    return (
      <Box 
        display="flex" 
        justifyContent="center" 
        alignItems="center" 
        height="100vh"
      >
        Loading...
      </Box>
    );
  }

  // If not authenticated after loading, don't render content
  if (!isAuthenticated) {
    return null;
  }

  const handleLogout = () => {
    logout();
    navigate('/admin/login');
  };

  return (
    <Box minH="100vh" bg={bgColor}>
      {/* Mobile sidebar drawer */}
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
          <Sidebar onLogout={handleLogout} />
        </DrawerContent>
      </Drawer>

      {/* Desktop sidebar */}
      <Box 
        display={{ base: 'none', md: 'block' }} 
        position="fixed" 
        w="60" 
        h="full"
      >
        <Sidebar onLogout={handleLogout} />
      </Box>

      {/* Content area */}
      <Box ml={{ base: 0, md: 60 }}>
        <Header onOpenSidebar={onOpen} />
        <Box p="4">{children}</Box>
      </Box>
    </Box>
  );
};

export default DashboardLayout;
