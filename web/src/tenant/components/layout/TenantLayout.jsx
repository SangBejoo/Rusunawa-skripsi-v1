import React from 'react';
import { Box } from '@chakra-ui/react';
import Navigation from './Navigation';
import Footer from './Footer';

const TenantLayout = ({ children, showHero = false }) => {
  return (
    <Box minH="100vh" display="flex" flexDirection="column">
      <Navigation />
      <Box as="main" flex="1">
        {showHero && <Hero />}
        {children}
      </Box>
      <Footer />
    </Box>
  );
};

// Hero component for homepage
const Hero = () => {
  return (
    <Box
      bgImage="url('https://images.unsplash.com/photo-1522708323590-d24dbb6b0267?ixlib=rb-4.0.3&ixid=M3wxMjA3fDB8MHxwaG90by1wYWdlfHx8fGVufDB8fHx8fA%3D%3D&auto=format&fit=crop&w=2670&q=80')"
      bgSize="cover"
      bgPosition="center"
      height="500px"
      position="relative"
      mb={8}
    >
      <Box
        position="absolute"
        top="0"
        left="0"
        width="100%"
        height="100%"
        bg="rgba(0, 0, 0, 0.5)"
        display="flex"
        flexDirection="column"
        justifyContent="center"
        alignItems="center"
        textAlign="center"
        color="white"
        padding={8}
      >
        <Box maxW="800px">
          <Box
            fontSize={{ base: "3xl", md: "5xl" }}
            fontWeight="bold"
            mb={4}
            lineHeight="shorter"
          >
            Find Your Perfect Rusunawa Accommodation
          </Box>
          <Box fontSize={{ base: "md", md: "xl" }} maxW="600px" mx="auto">
            Modern, comfortable rooms for students and professionals
            at affordable prices.
          </Box>
        </Box>
      </Box>
    </Box>
  );
};

export default TenantLayout;
