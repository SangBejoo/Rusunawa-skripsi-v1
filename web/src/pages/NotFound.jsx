import React from 'react';
import {
  Box,
  Heading,
  Text,
  Button,
  Container,
  VStack,
  Icon
} from '@chakra-ui/react';
import { FiAlertTriangle } from 'react-icons/fi';
import { Link } from 'react-router-dom';

const NotFound = () => {
  return (
    <Container maxW="lg" py={20}>
      <VStack spacing={6} textAlign="center">
        <Icon as={FiAlertTriangle} boxSize="50px" color="red.500" />
        
        <Heading as="h1" size="2xl">
          404 - Page Not Found
        </Heading>
        
        <Text fontSize="xl" color="gray.600">
          The page you're looking for doesn't exist or has been moved.
        </Text>
        
        <Box pt={6}>
          <Button
            as={Link}
            to="/admin/dashboard"
            colorScheme="brand"
            size="lg"
          >
            Return to Dashboard
          </Button>
        </Box>
      </VStack>
    </Container>
  );
};

export default NotFound;
