import React, { useState } from 'react';
import { Link as RouterLink } from 'react-router-dom';
import {
  Box,
  FormControl,
  FormLabel,
  Input,
  Stack,
  Button,
  Heading,
  Text,
  useColorModeValue,
  FormErrorMessage,
  Alert,
  AlertIcon,
  Flex,
  Link
} from '@chakra-ui/react';
import { useAuth } from '../../context/authContext';

const ForgotPassword = () => {
  const [email, setEmail] = useState('');
  const [isSubmitting, setIsSubmitting] = useState(false);
  const [error, setError] = useState('');
  const [success, setSuccess] = useState(false);
  const { forgotPassword } = useAuth();

  const validateEmail = (email) => {
    const re = /^[^\s@]+@[^\s@]+\.[^\s@]+$/;
    return re.test(email);
  };

  const handleSubmit = async (e) => {
    e.preventDefault();
    setError('');
    
    if (!email) {
      setError('Email is required');
      return;
    }
    
    if (!validateEmail(email)) {
      setError('Invalid email address');
      return;
    }
    
    setIsSubmitting(true);
    
    try {
      await forgotPassword(email);
      setSuccess(true);
    } catch (err) {
      setError(err.message || 'An unexpected error occurred');
    } finally {
      setIsSubmitting(false);
    }
  };

  const bgColor = useColorModeValue('white', 'gray.700');
  
  return (
    <Flex minH="100vh" align="center" justify="center" bg={useColorModeValue('gray.50', 'gray.800')}>
      <Stack spacing={8} mx="auto" maxW="lg" py={12} px={6} w={{ base: "90%", md: "md" }}>
        <Stack align="center">
          <Heading fontSize="2xl">Reset your password</Heading>
          <Text fontSize="md" color="gray.600">
            Enter your email and we'll send you a password reset link
          </Text>
        </Stack>
        
        <Box rounded="lg" bg={bgColor} boxShadow="lg" p={8}>
          {error && (
            <Alert status="error" mb={4} borderRadius="md">
              <AlertIcon />
              {error}
            </Alert>
          )}
          
          {success ? (
            <Stack spacing={3}>
              <Alert status="success" mb={4}>
                <AlertIcon />
                Password reset email sent! Check your inbox for instructions.
              </Alert>
              <Button as={RouterLink} to="/admin/login" colorScheme="blue" mt={4}>
                Return to Login
              </Button>
            </Stack>
          ) : (
            <form onSubmit={handleSubmit}>
              <Stack spacing={4}>
                <FormControl id="email" isRequired>
                  <FormLabel>Email address</FormLabel>
                  <Input 
                    type="email"
                    value={email}
                    onChange={(e) => setEmail(e.target.value)}
                  />
                </FormControl>
                
                <Stack spacing={6}>
                  <Button
                    type="submit"
                    colorScheme="blue"
                    isLoading={isSubmitting}
                    loadingText="Submitting"
                  >
                    Request Password Reset
                  </Button>
                </Stack>
                
                <Stack pt={2}>
                  <Text align="center">
                    <Link as={RouterLink} to="/admin/login" color="blue.400">Back to login</Link>
                  </Text>
                </Stack>
              </Stack>
            </form>
          )}
        </Box>
      </Stack>
    </Flex>
  );
};

export default ForgotPassword;
