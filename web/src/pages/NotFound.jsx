import React from 'react';
import { Box, Heading, Text, Button, VStack } from '@chakra-ui/react';
import { Link as RouterLink } from 'react-router-dom';

const NotFound = () => {
  return (
    <Box textAlign="center" py={10} px={6}>
      <Heading
        display="inline-block"
        as="h1"
        size="4xl"
        bgGradient="linear(to-r, brand.500, brand.600)"
        backgroundClip="text"
        py={10}
      >
        404
      </Heading>
      <Text fontSize="xl" mb={6}>
        Page Not Found
      </Text>
      <Text color={'gray.500'} mb={6}>
        The page you're looking for doesn't seem to exist.
      </Text>

      <Button
        as={RouterLink}
        to="/admin"
        colorScheme="brand"
        variant="solid"
      >
        Go to Dashboard
      </Button>
    </Box>
  );
};

export default NotFound;
