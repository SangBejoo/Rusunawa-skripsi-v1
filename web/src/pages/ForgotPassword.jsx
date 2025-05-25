import React, { useState } from 'react';
import {
  Box,
  Button,
  FormControl,
  FormLabel,
  Input,
  Stack,
  Heading,
  Text,
  useToast,
  FormErrorMessage,
  Link,
  Flex,
} from '@chakra-ui/react';
import { Link as RouterLink } from 'react-router-dom';
import { useAuth } from '../utils/authContext';

const ForgotPassword = () => {
  const [email, setEmail] = useState('');
  const [isSubmitting, setIsSubmitting] = useState(false);
  const [error, setError] = useState('');
  const [success, setSuccess] = useState(false);
  const toast = useToast();
  const { forgotPassword } = useAuth();

  const handleSubmit = async (e) => {
    e.preventDefault();
    
    if (!email) {
      setError('Email is required');
      return;
    }
    
    setIsSubmitting(true);
    setError('');
    
    try {
      await forgotPassword(email);
      setSuccess(true);
      toast({
        title: 'Reset link sent',
        description: 'Please check your email for password reset instructions',
        status: 'success',
        duration: 5000,
        isClosable: true,
      });
    } catch (err) {
      // We don't want to reveal if an email exists in our system or not
      // Just show a general success message even if the email doesn't exist
      setSuccess(true);
      toast({
        title: 'Reset link sent',
        description: 'If the email exists in our system, you will receive password reset instructions',
        status: 'success',
        duration: 5000,
        isClosable: true,
      });
    } finally {
      setIsSubmitting(false);
    }
  };

  return (
    <Flex minH={'100vh'} align={'center'} justify={'center'} bg="gray.50">
      <Stack spacing={8} mx={'auto'} maxW={'lg'} py={12} px={6}>
        <Stack align={'center'}>
          <Heading fontSize={'4xl'}>Forgot your password?</Heading>
          <Text fontSize={'lg'} color={'gray.600'}>
            Enter your email to receive a password reset link
          </Text>
        </Stack>
        <Box rounded={'lg'} bg={'white'} boxShadow={'lg'} p={8}>
          {success ? (
            <Stack spacing={3}>
              <Heading size="md">Check your inbox</Heading>
              <Text>
                We've sent a password reset link to your email address if it exists in our system.
              </Text>
              <Link as={RouterLink} to="/admin/login" color="brand.500">
                Return to login
              </Link>
            </Stack>
          ) : (
            <form onSubmit={handleSubmit}>
              <Stack spacing={4}>
                <FormControl id="email" isInvalid={!!error}>
                  <FormLabel>Email address</FormLabel>
                  <Input 
                    type="email" 
                    value={email}
                    onChange={(e) => setEmail(e.target.value)}
                  />
                  <FormErrorMessage>{error}</FormErrorMessage>
                </FormControl>
                <Stack spacing={10}>
                  <Button
                    type="submit"
                    colorScheme="brand"
                    isLoading={isSubmitting}
                    loadingText="Sending"
                  >
                    Send Reset Link
                  </Button>
                </Stack>
                <Stack pt={2}>
                  <Text align={'center'}>
                    Remember your password?{' '}
                    <Link as={RouterLink} to="/admin/login" color={'brand.500'}>
                      Login
                    </Link>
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
