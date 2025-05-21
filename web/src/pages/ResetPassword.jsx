import React, { useState, useEffect } from 'react';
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
  Alert,
  AlertIcon,
  AlertTitle,
} from '@chakra-ui/react';
import { ViewIcon, ViewOffIcon } from '@chakra-ui/icons';
import { Link as RouterLink, useNavigate, useLocation } from 'react-router-dom';
import authService from '../services/authService';

const ResetPassword = () => {
  const boxBg = useColorModeValue('white', 'gray.700');
  const errorBoxBg = useColorModeValue('white', 'gray.700');
  const formBoxBg = useColorModeValue('white', 'gray.700');
  
  const [newPassword, setNewPassword] = useState('');
  const [confirmPassword, setConfirmPassword] = useState('');
  const [showPassword, setShowPassword] = useState(false);
  const [loading, setLoading] = useState(false);
  const [verifying, setVerifying] = useState(true);
  const [tokenValid, setTokenValid] = useState(false);
  const [token, setToken] = useState('');
  const [error, setError] = useState({});
  const navigate = useNavigate();
  const location = useLocation();
  const toast = useToast();
  
  useEffect(() => {
    // Extract token from URL query parameters
    const queryParams = new URLSearchParams(location.search);
    const tokenFromQuery = queryParams.get('token');
    
    if (tokenFromQuery) {
      setToken(tokenFromQuery);
      verifyToken(tokenFromQuery);
    } else {
      setVerifying(false);
      setTokenValid(false);
    }
  }, [location]);
  
  const verifyToken = async (tokenToVerify) => {
    try {
      const response = await authService.verifyToken(tokenToVerify);
      
      if (response.valid) {
        setTokenValid(true);
      } else {
        setTokenValid(false);
      }
    } catch (err) {
      setTokenValid(false);
      console.error("Token verification error:", err);
    } finally {
      setVerifying(false);
    }
  };
  
  const validateForm = () => {
    const newError = {};
    let isValid = true;
    
    if (!newPassword) {
      newError.password = 'New password is required';
      isValid = false;
    } else if (newPassword.length < 6) {
      newError.password = 'Password must be at least 6 characters';
      isValid = false;
    }
    
    if (newPassword !== confirmPassword) {
      newError.confirmPassword = 'Passwords do not match';
      isValid = false;
    }
    
    setError(newError);
    return isValid;
  };
  
  const handleSubmit = async (e) => {
    e.preventDefault();
    
    if (!validateForm()) return;
    
    setLoading(true);
    try {
      const response = await authService.resetPassword(token, newPassword);
      
      toast({
        title: "Password Reset Successful",
        description: "Your password has been reset successfully. You can now log in with your new password.",
        status: "success",
        duration: 5000,
        isClosable: true,
      });
      
      navigate('/login');
    } catch (err) {
      const message = err.message || 'Failed to reset password. Please try again.';
      
      toast({
        title: "Reset Failed",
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
  
  if (verifying) {
    return (
      <Container maxW="md" py={12}>
        <Box
          bg={boxBg}
          borderRadius="lg"
          p={8}
          boxShadow={'lg'}
          textAlign="center"
        >
          <Heading size="md" mb={4}>Verifying Reset Link...</Heading>
          <Text>Please wait while we verify your password reset link.</Text>
        </Box>
      </Container>
    );
  }
  
  if (!tokenValid) {
    return (
      <Container maxW="md" py={12}>
        <Box
          bg={errorBoxBg}
          borderRadius="lg"
          p={8}
          boxShadow={'lg'}
          textAlign="center"
        >
          <Alert status="error" borderRadius="md" mb={4}>
            <AlertIcon />
            <AlertTitle>Invalid or Expired Link</AlertTitle>
          </Alert>
          <Text mb={4}>
            The password reset link is invalid or has expired.
          </Text>
          <Button as={RouterLink} to="/forgot-password" colorScheme="blue">
            Request New Reset Link
          </Button>
        </Box>
      </Container>
    );
  }
  
  return (
    <Container maxW="md" py={12}>
      <Box
        bg={formBoxBg}
        borderRadius="lg"
        p={8}
        boxShadow={'lg'}
      >
        <Box textAlign="center" mb={8}>
          <Heading size="lg" mb={2}>Reset Password</Heading>
          <Text color="gray.500">Enter your new password</Text>
        </Box>
        
        {error.general && (
          <Alert status="error" borderRadius="md" mb={4}>
            <AlertIcon />
            {error.general}
          </Alert>
        )}
        
        <form onSubmit={handleSubmit}>
          <Stack spacing={4}>
            <FormControl isInvalid={!!error.password}>
              <FormLabel>New Password</FormLabel>
              <InputGroup>
                <Input
                  type={showPassword ? 'text' : 'password'}
                  value={newPassword}
                  onChange={(e) => setNewPassword(e.target.value)}
                  placeholder="Enter new password"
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
            
            <FormControl isInvalid={!!error.confirmPassword}>
              <FormLabel>Confirm Password</FormLabel>
              <Input
                type="password"
                value={confirmPassword}
                onChange={(e) => setConfirmPassword(e.target.value)}
                placeholder="Confirm new password"
              />
              <FormErrorMessage>{error.confirmPassword}</FormErrorMessage>
            </FormControl>
            
            <Button
              type="submit"
              colorScheme="blue"
              size="lg"
              fontSize="md"
              isLoading={loading}
              loadingText="Resetting..."
            >
              Reset Password
            </Button>
          </Stack>
        </form>
      </Box>
    </Container>
  );
};

export default ResetPassword;
