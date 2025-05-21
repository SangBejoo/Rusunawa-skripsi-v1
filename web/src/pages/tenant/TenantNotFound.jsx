import React from 'react';
import {
  Box,
  Heading,
  Text,
  Button,
  Container,
  Stack,
  Image,
  useColorModeValue
} from '@chakra-ui/react';
import { Link as RouterLink } from 'react-router-dom';

const TenantNotFound = () => {
  return (
    <Container maxW="container.md" py={10}>
      <Stack spacing={8} align="center" textAlign="center">
        <Image
          src="https://illustrations.popsy.co/amber/crashed-error.svg"
          alt="404 Illustration"
          boxSize="300px"
        />
        
        <Box>
          <Heading
            fontSize="4xl"
            bgGradient="linear(to-r, orange.400, orange.600)"
            bgClip="text"
          >
            404 | Page Not Found
          </Heading>
          <Text fontSize="xl" mt={3} mb={6} color={useColorModeValue('gray.600', 'gray.400')}>
            We couldn't find the tenant page you were looking for.
          </Text>
          
          <Stack direction={{ base: 'column', md: 'row' }} spacing={4} justifyContent="center">
            <Button
              as={RouterLink}
              to="/tenant/dashboard"
              colorScheme="orange"
              size="lg"
            >
              Go to Tenant Dashboard
            </Button>
            <Button
              as={RouterLink}
              to="/tenant"
              variant="outline"
              size="lg"
            >
              Back to Home
            </Button>
          </Stack>
        </Box>
      </Stack>
    </Container>
  );
};

export default TenantNotFound;
