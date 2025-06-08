import React from 'react';
import { Box, Flex, Container } from '@chakra-ui/react';
import Navigation from './Navigation';
import Footer from './Footer';

/**
 * AdminLayout provides consistent layout structure for admin pages
 */
const AdminLayout = ({ children }) => {
  return (
    <Flex
      direction="column"
      minH="100vh"
      bg="gray.50"
    >
      <Navigation />
      <Container
        maxW="container.xl"
        flex="1"
        py={8}
        px={{ base: 4, md: 6 }}
      >
        <Box>{children}</Box>
      </Container>
      <Footer />
    </Flex>
  );
};

export default AdminLayout;
