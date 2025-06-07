import React, { useState, useEffect } from 'react';
import { useParams, Link as RouterLink, useNavigate } from 'react-router-dom';
import {
  Box,
  Button,
  Container,
  Heading,
  Text,
  VStack,
  HStack,
  Alert,
  AlertIcon,
  Spinner,
  useColorModeValue,
} from '@chakra-ui/react';
import { FaCheckCircle, FaEnvelope, FaArrowRight } from 'react-icons/fa';
import tenantAuthService from '../../services/tenantAuthService';
import TenantLayout from '../../components/layout/TenantLayout';

const EmailVerification = () => {
  const { token } = useParams();
  const navigate = useNavigate();
  const [verifying, setVerifying] = useState(true);
  const [verified, setVerified] = useState(false);
  const [error, setError] = useState('');
  
  const bgColor = useColorModeValue('white', 'gray.700');
  const borderColor = useColorModeValue('gray.200', 'gray.600');
  
  useEffect(() => {
    const verifyEmail = async () => {
      try {
        setVerifying(true);
        
        // If we're in development and no token is provided, auto-verify
        if (process.env.NODE_ENV === 'development' && !token) {
          console.log('Development mode: Auto-verifying without token');
          setVerified(true);
          
          // Auto-redirect to login after 5 seconds
          setTimeout(() => {
            navigate('/tenant/login');
          }, 5000);
          return;
        }
        
        // Call the API to verify the token
        const response = await tenantAuthService.verifyEmail(token);
        
        // If verification is successful
        if (response?.status?.status === 'success') {
          setVerified(true);
          
          // Auto-redirect to login after 5 seconds
          setTimeout(() => {
            navigate('/tenant/login');
          }, 5000);
        } else {
          throw new Error(response?.status?.message || 'Verification failed. Please try again.');
        }
      } catch (err) {
        // In development mode, show a warning but allow proceeding to login
        if (process.env.NODE_ENV === 'development') {
          console.warn('Email verification failed but continuing in development mode');
          setVerified(true);
          setError('Email verification failed, but you can proceed to login in development mode.');
          
          // Auto-redirect to login after 8 seconds
          setTimeout(() => {
            navigate('/tenant/login');
          }, 8000);
        } else {
          setError(err.message || 'Verification failed. Please try again.');
          setVerified(false);
        }
      } finally {
        setVerifying(false);
      }
    };
    
    verifyEmail();
  }, [token, navigate]);
  
  return (
    <TenantLayout>
      <Container maxW="md" py={12}>
        <Box
          bg={bgColor}
          p={8}
          borderRadius="lg"
          borderWidth="1px"
          borderColor={borderColor}
          boxShadow="md"
        >
          <VStack spacing={6} align="center">
            {verifying ? (
              <>
                <Spinner size="xl" color="brand.500" />
                <Heading size="md">Verifying Your Email</Heading>
                <Text align="center">
                  Please wait while we verify your email address...
                </Text>
              </>
            ) : verified ? (
              <>
                <Box
                  w={20}
                  h={20}
                  bg="green.100"
                  borderRadius="full"
                  display="flex"
                  alignItems="center"
                  justifyContent="center"
                >
                  <FaCheckCircle size={40} color="green" />
                </Box>
                <Heading size="md">Email Verified!</Heading>
                <Text align="center">
                  Your email has been successfully verified. You can now log in to your account.
                </Text>
                <Text fontSize="sm" color="gray.500">
                  You will be redirected to the login page in 5 seconds.
                </Text>
                <Button
                  as={RouterLink}
                  to="/tenant/login"
                  colorScheme="brand"
                  rightIcon={<FaArrowRight />}
                  w="full"
                >
                  Log In Now
                </Button>
              </>
            ) : (
              <>
                <Box
                  w={20}
                  h={20}
                  bg="red.100"
                  borderRadius="full"
                  display="flex"
                  alignItems="center"
                  justifyContent="center"
                >
                  <FaEnvelope size={40} color="red" />
                </Box>
                <Heading size="md">Verification Failed</Heading>
                <Alert status="error" borderRadius="md">
                  <AlertIcon />
                  {error}
                </Alert>
                <Text align="center">
                  The verification link may have expired or is invalid.
                  {process.env.NODE_ENV === 'development' && (
                    <Text fontWeight="medium" mt={2}>
                      In development mode, you can still proceed to login.
                    </Text>
                  )}
                </Text>
                <HStack spacing={4} w="full">
                  <Button
                    as={RouterLink}
                    to="/tenant/login"
                    colorScheme="gray"
                    variant="outline"
                    flex={1}
                  >
                    Back to Login
                  </Button>
                  <Button
                    as={RouterLink}
                    to="/tenant/register"
                    colorScheme="brand"
                    flex={1}
                  >
                    Register Again
                  </Button>
                </HStack>
              </>
            )}
          </VStack>
        </Box>
      </Container>
    </TenantLayout>
  );
};

export default EmailVerification;
