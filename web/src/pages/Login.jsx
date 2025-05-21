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
  InputGroup,
  InputRightElement,
  Icon
} from '@chakra-ui/react';
import { ViewIcon, ViewOffIcon } from '@chakra-ui/icons';
import { Link as RouterLink, useNavigate } from 'react-router-dom';
import { useAuth } from '../utils/authContext';
import authService from '../services/authService';

const Login = () => {
  const [email, setEmail] = useState('');
  const [password, setPassword] = useState('');
  const [showPassword, setShowPassword] = useState(false);
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState({});
  const navigate = useNavigate();
  const toast = useToast();
  const { login } = useAuth();
  
  const validateForm = () => {
    let errors = {};
    let isValid = true;
    
    if (!email) {
      errors.email = 'Email is required';
      isValid = false;
    }
    
    if (!password) {
      errors.password = 'Password is required';
      isValid = false;
    }
    
    setError(errors);
    return isValid;
  };
  
  const handleLogin = async (e) => {
    e.preventDefault();
    
    if (!validateForm()) return;
    
    setLoading(true);
    try {
      const response = await authService.login(email, password);
      
      if (response.token && response.user) {
        login(response.user, response.token);
        
        toast({
          title: "Login successful",
          description: "You have been logged in successfully",
          status: "success",
          duration: 5000,
          isClosable: true,
        });
        
        navigate('/admin/dashboard');
      } else {
        throw new Error('Invalid response from server');
      }
    } catch (err) {
      const message = err.message || 'Failed to login. Please check your credentials.';
      
      toast({
        title: "Login Failed",
        description: message,
        status: "error",
        duration: 5000,
        isClosable: true,
      });
      
      setError({ general: message });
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
          <Heading size="lg" mb={2}>Login to Rusunawa Admin</Heading>
          <Text color="gray.500">Enter your credentials to access your account</Text>
        </Box>
        
        {error.general && (
          <Text color="red.500" mb={4} textAlign="center">
            {error.general}
          </Text>
        )}
        
        <form onSubmit={handleLogin}>
          <Stack spacing={4}>
            <FormControl isInvalid={!!error.email}>
              <FormLabel>Email</FormLabel>
              <Input
                type="email"
                value={email}
                onChange={(e) => setEmail(e.target.value)}
                placeholder="Enter your email"
              />
              <FormErrorMessage>{error.email}</FormErrorMessage>
            </FormControl>
            
            <FormControl isInvalid={!!error.password}>
              <FormLabel>Password</FormLabel>
              <InputGroup>
                <Input
                  type={showPassword ? 'text' : 'password'}
                  value={password}
                  onChange={(e) => setPassword(e.target.value)}
                  placeholder="Enter your password"
                />
                <InputRightElement width="3rem">
                  <Button
                    h="1.5rem"
                    size="sm"
                    onClick={() => setShowPassword(!showPassword)}
                    bg="transparent"
                  >
                    {showPassword ? <ViewOffIcon /> : <ViewIcon />}
                  </Button>
                </InputRightElement>
              </InputGroup>
              <FormErrorMessage>{error.password}</FormErrorMessage>
            </FormControl>
            
            <Box textAlign="right">
              <Link as={RouterLink} to="/forgot-password" color="brand.500">
                Forgot Password?
              </Link>
            </Box>
            
            <Button
              type="submit"
              colorScheme="blue"
              size="lg"
              fontSize="md"
              isLoading={loading}
              loadingText="Logging in..."
            >
              Sign in
            </Button>
          </Stack>
        </form>
        
        <Text mt={6} textAlign="center">
          Don't have an account?{' '}
          <Link as={RouterLink} to="/admin/register" color="brand.500">
            Register
          </Link>
        </Text>
      </Box>
    </Container>
  );
};

export default Login;
