import React from 'react';
import { Box, Flex, Container } from '@chakra-ui/react';
import { Sidebar, MobileSidebar } from './Sidebar';
import Navbar from './Navbar';
import Footer from './Footer';
import { useDisclosure } from '@chakra-ui/react';
import AdminNotificationHandler from '../notifications/AdminNotificationHandler';

/**
 * AdminLayout provides consistent layout structure for admin pages
 */
const AdminLayout = ({ children }) => {
  const { isOpen, onOpen, onClose } = useDisclosure();

  return (
    <Flex
      minH="100vh"
      bg="gray.50"
    >
      {/* Sidebar - visible on desktop */}
      <Box display={{ base: 'none', md: 'block' }}>
        <Sidebar onClose={() => onClose} />
      </Box>

      {/* Mobile navigation drawer */}
      <MobileSidebar 
        isOpen={isOpen} 
        onClose={onClose} 
      />

      {/* Real-time notification handler (no UI) */}
      <AdminNotificationHandler />

      {/* Content area */}
      <Flex 
        flexDirection="column"
        flex={1}
        ml={{ base: 0, md: 60 }}
      >
        <Navbar onSidebarOpen={onOpen} />
        <Box 
          flex={1}
          p={{ base: 4, md: 8 }}
        >
          {children}
        </Box>
        <Footer />
      </Flex>
    </Flex>
  );
};

export default AdminLayout;
