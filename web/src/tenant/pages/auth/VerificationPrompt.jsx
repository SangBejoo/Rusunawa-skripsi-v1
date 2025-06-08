import React, { useState } from 'react';
import { useLocation, Link as RouterLink, useNavigate } from 'react-router-dom';
import {
  Box,
  Container,
  Heading,
  Text,
  VStack,
  Button,
  Icon,
  Alert,
  AlertIcon,
  useColorModeValue,
  Flex,
  Divider,
  Input,
  FormControl,
  FormLabel,
  FormErrorMessage,
  useToast
} from '@chakra-ui/react';
import { FaEnvelope, FaHome, FaRedo, FaCheck } from 'react-icons/fa';
import TenantLayout from '../../components/layout/TenantLayout';
import tenantAuthService from '../../services/tenantAuthService';

const VerificationPrompt = () => {
  const location = useLocation();
  const navigate = useNavigate();
  const toast = useToast();
  const email = location.state?.email || '';
  
  const [token, setToken] = useState('');
  const [isSubmitting, setIsSubmitting] = useState(false);
  const [error, setError] = useState('');
  const [showTokenForm, setShowTokenForm] = useState(false);
  
  const bgColor = useColorModeValue('white', 'gray.700');
  
  const handleResendEmail = async () => {
    if (!email) {
      toast({
        title: 'Email Required',
        description: 'We need your email to resend verification link.',
        status: 'error',
        duration: 3000,
        isClosable: true
      });
      return;
    }
    
    try {
      await tenantAuthService.resendVerification({ email });
      toast({
        title: 'Verification Email Sent',
        description: 'Please check your inbox for a new verification link.',
        status: 'success',
        duration: 5000,
        isClosable: true
      });
    } catch (error) {
      toast({
        title: 'Failed to Resend',
        description: error.message || 'Unable to resend verification email.',
        status: 'error',
        duration: 5000,
        isClosable: true
      });
    }
  };
  
  const handleVerifyToken = async (e) => {
    e.preventDefault();
    setError('');
    
    if (!token.trim()) {
      setError('Please enter the verification token');
      return;
    }
    
    setIsSubmitting(true);
    
    try {
      // Call API to verify token
      const response = await tenantAuthService.verifyEmail({ token });
      
      toast({
        title: 'Email Verified!',
        description: 'Your account has been successfully verified.',
        status: 'success',
        duration: 5000,
        isClosable: true
      });
      
      // Redirect to login page
      navigate('/tenant/login');
    } catch (err) {
      setError(err.message || 'Invalid or expired token. Please try again.');
    } finally {
      setIsSubmitting(false);
    }
  };
  
  return (
    <TenantLayout>
      <Container maxW="lg" py={12}>
        <Box 
          bg={bgColor} 
          p={8} 
          borderRadius="xl" 
          boxShadow="lg" 
          textAlign="center"
        >
          <Icon as={FaEnvelope} w={12} h={12} color="brand.500" mb={4} />
          
          <Heading size="xl" mb={4}>Verify Your Email</Heading>
          
          <Text fontSize="lg" mb={6}>
            We've sent a verification link to:
            <Text fontWeight="bold" my={2} fontSize="xl">
              {email || 'your email address'}
            </Text>
            Please check your inbox and click the link to activate your account.
          </Text>
          
          <Alert status="info" borderRadius="md" mb={6}>
            <AlertIcon />
            If you don't see the email, please check your spam folder.
          </Alert>
          
          {showTokenForm ? (
            <form onSubmit={handleVerifyToken}>
              <VStack spacing={4}>
                <FormControl isInvalid={!!error}>
                  <FormLabel>Verification Token</FormLabel>
                  <Input 
                    value={token}
                    onChange={(e) => setToken(e.target.value)}
                    placeholder="Enter the token from your email"
                  />
                  {error && <FormErrorMessage>{error}</FormErrorMessage>}
                </FormControl>
                
                <Button 
                  type="submit"
                  colorScheme="brand"
                  isLoading={isSubmitting}
                  loadingText="Verifying..."
                  leftIcon={<FaCheck />}
                  width="full"
                >
                  Verify Token
                </Button>
                
                <Button 
                  variant="outline" 
                  onClick={() => setShowTokenForm(false)}
                  width="full"
                >
                  Cancel
                </Button>
              </VStack>
            </form>
          ) : (
            <VStack spacing={4}>
              <Button
                as={RouterLink}
                to="/tenant/login"
                colorScheme="brand"
                size="lg"
                width="full"
              >
                Go to Login
              </Button>
              
              <Button
                onClick={() => setShowTokenForm(true)}
                colorScheme="blue"
                size="lg"
                width="full"
              >
                Enter Verification Token
              </Button>
              
              <Divider />
              
              <Flex justify="space-between" width="100%">
                <Button
                  leftIcon={<FaRedo />}
                  variant="outline"
                  onClick={handleResendEmail}
                >
                  Resend Email
                </Button>
                
                <Button
                  as={RouterLink}
                  to="/tenant"
                  leftIcon={<FaHome />}
                  variant="ghost"
                >
                  Back to Home
                </Button>
              </Flex>
            </VStack>
          )}
        </Box>
      </Container>
    </TenantLayout>
  );
};

export default VerificationPrompt;
