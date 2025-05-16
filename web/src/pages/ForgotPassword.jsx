import React, { useState } from 'react';
import {
  Box,
  Button,
  Container,
  FormControl,
  FormLabel,
  Heading,
  Input,
  Stack,
  Text,
  Link,
  useColorModeValue,
  FormErrorMessage,
  useToast,
  Alert,
  AlertIcon,
} from '@chakra-ui/react';
import { Link as RouterLink } from 'react-router-dom';
import authService from '../services/authService';

const ForgotPassword = () => {
  const [email, setEmail] = useState('');
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState('');
  const [isSubmitted, setIsSubmitted] = useState(false);
  const toast = useToast();
  
  const validateForm = () => {
    let isValid = true;
    
    if (!email) {
      setError('Email is required');
      isValid = false;
    } else if (!/\S+@\S+\.\S+/.test(email)) {
      setError('Email is invalid');
      isValid = false;
    } else {
      setError('');
    }
    
    return isValid;
  };
  
  const handleSubmit = async (e) => {
    e.preventDefault();
    
    if (!validateForm()) return;
    
    setLoading(true);
    try {
      const response = await authService.forgotPassword(email);
      
      setIsSubmitted(true);
      
      toast({
        title: "Request Submitted",
        description: "If your email exists in our system, you will receive password reset instructions.",
        status: "success",
        duration: 5000,
        isClosable: true,
      });
    } catch (err) {
      // We don't want to reveal if an email exists in our system or not
      // So we show the same success message even if the request fails
      setIsSubmitted(true);
      
      toast({
        title: "Request Submitted",
        description: "If your email exists in our system, you will receive password reset instructions.",
        status: "success",
        duration: 5000,
        isClosable: true,
      });
      
      console.error("Error:", err);
    } finally {
      setLoading(false);
    }
  };
  
  return (
    <Container maxW="md" py={12}>
      <Box
        bg={useColorModeValue('white', 'gray.700')}
        borderRadius="lg"
        p={8}
        boxShadow={'lg'}
      >
        <Box textAlign="center" mb={8}>
          <Heading size="lg" mb={2}>Forgot Password</Heading>
          <Text color="gray.500">
            Enter your email address and we'll send you instructions to reset your password.
          </Text>
        </Box>
        
        {isSubmitted ? (
          <Box textAlign="center">
            <Alert status="success" borderRadius="md" mb={4}>
              <AlertIcon />
              Check your email for reset instructions.
            </Alert>
            <Text mt={4}>
              <Link as={RouterLink} to="/login" color="brand.500">
                Return to Login
              </Link>
            </Text>
          </Box>
        ) : (
          <form onSubmit={handleSubmit}>
            <Stack spacing={4}>
              <FormControl isInvalid={!!error}>
                <FormLabel>Email</FormLabel>
                <Input
                  type="email"
                  value={email}
                  onChange={(e) => setEmail(e.target.value)}
                  placeholder="Enter your email"
                />
                <FormErrorMessage>{error}</FormErrorMessage>
              </FormControl>
              
              <Button
                type="submit"
                colorScheme="blue"
                size="lg"
                fontSize="md"
                isLoading={loading}
                loadingText="Submitting..."
              >
                Submit
              </Button>
            </Stack>
            
            <Text mt={6} textAlign="center">
              <Link as={RouterLink} to="/login" color="brand.500">
                Back to Login
              </Link>
            </Text>
          </form>
        )}
      </Box>
    </Container>
  );
};

export default ForgotPassword;
