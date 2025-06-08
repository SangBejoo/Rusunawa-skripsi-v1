import React from 'react';
import { Box, Flex, Container } from '@chakra-ui/react';
import NavBar from '../Navbar';
import Footer from '../Footer';

/**
 * TenantLayout provides a consistent layout for all tenant pages
 * @param {Object} props - Component props
 * @param {React.ReactNode} props.children - Child components to render
 * @param {boolean} props.hideFooter - Whether to hide the footer
 * @returns {React.ReactNode} Layout component with header, content, and footer
 */
const TenantLayout = ({ children, hideFooter = false }) => {
  return (
    <Flex 
      direction="column" 
      minHeight="100vh"
    >
      <NavBar />
      
      <Box 
        flex="1"
        width="100%"
        as="main"
      >
        {children}
      </Box>
      
      {!hideFooter && <Footer />}
    </Flex>
  );
};

export default TenantLayout;
