import React from 'react';
import {
  Box,
  Button,
  Heading,
  Text,
  Container,
  VStack,
  useColorModeValue,
} from '@chakra-ui/react';
import { Link as RouterLink } from 'react-router-dom';

const NotFound = () => {
  return (
    <Container maxW="container.md" py={20}>
      <VStack spacing={8} align="center" textAlign="center">
        <Heading
          size="4xl"
          bgGradient="linear(to-r, brand.400, brand.600)"
          backgroundClip="text"
        >
          404
        </Heading>
        
        <Heading size="xl">Page Not Found</Heading>
        
        <Text fontSize="lg" color={useColorModeValue('gray.600', 'gray.400')}>
          The page you're looking for does not seem to exist.
        </Text>
        
        <Box>
          <Button
            as={RouterLink}
            to="/"
            colorScheme="blue"
            size="lg"
            fontWeight="bold"
          >
            Go to Home
          </Button>
        </Box>
      </VStack>
    </Container>
  );
};

export default NotFound;
