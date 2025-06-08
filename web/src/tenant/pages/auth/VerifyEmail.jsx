import React, { useState, useEffect } from 'react';
import { useLocation, useNavigate, Link as RouterLink } from 'react-router-dom';
import {
  Box,
  Button,
  Container,
  Heading,
  Text,
  VStack,
  Icon,
  Alert,
  AlertIcon,
  AlertTitle,
  AlertDescription,
  Spinner,
  useColorModeValue,
  Flex,
  Input,
  FormControl,
  FormLabel,
  FormErrorMessage,
  useToast
} from '@chakra-ui/react';
import { FaCheckCircle, FaTimesCircle, FaArrowLeft, FaHome, FaRedo } from 'react-icons/fa';
import TenantLayout from '../../components/layout/TenantLayout';
import tenantAuthService from '../../services/tenantAuthService';

const VerifyEmail = () => {
  const [isVerifying, setIsVerifying] = useState(false);
  const [isVerified, setIsVerified] = useState(false);
  const [error, setError] = useState('');
  const [token, setToken] = useState('');
  const [networkError, setNetworkError] = useState(false);
  
  const navigate = useNavigate();
  const location = useLocation();
  const toast = useToast();
  const bgColor = useColorModeValue('white', 'gray.700');
  
  useEffect(() => {
    // Extract token from URL query parameters
    const queryParams = new URLSearchParams(location.search);
    const tokenFromUrl = queryParams.get('token');
    
    if (tokenFromUrl) {
      setToken(tokenFromUrl);
      verifyToken(tokenFromUrl);
    }
  }, [location]);
  
  // Allow manual retry for network errors
  const handleRetry = () => {
    if (token) {
      setNetworkError(false);
      verifyToken(token);
    } else {
      setError('No verification token available to retry');
    }
  };
  
  const verifyToken = async (verificationToken) => {
    setIsVerifying(true);
    setError('');
    setNetworkError(false);
    
    try {
      console.log("Verifying token:", verificationToken);
      const response = await tenantAuthService.verifyEmail({ token: verificationToken });
      
      // Check if this is a mock response (for development)
      if (response.mock && process.env.NODE_ENV === 'development') {
        toast({
          title: 'Development Mode',
          description: 'Using mock verification response - actual API server is unreachable',
          status: 'warning',
          duration: 5000,
          isClosable: true
        });
      }
      
      setIsVerified(true);
      
      // Show success toast
      toast({
        title: 'Email Verified!',
        description: 'Your account has been successfully verified.',
        status: 'success',
        duration: 5000,
        isClosable: true
      });
      
      // Store verification success in local storage to help with login flow
      localStorage.setItem('email_verified', 'true');
      
    } catch (err) {
      console.error('Verification error:', err);
      
      // Handle network errors specifically
      if (err.code === 'ERR_NETWORK') {
        setNetworkError(true);
        setError('Cannot connect to verification server. Please try again later or contact support.');
      } else {
        setError(err.message || 'Verification failed. Please try again or request a new link.');
      }
    } finally {
      setIsVerifying(false);
    }
  };
  
  const handleSubmit = (e) => {
    e.preventDefault();
    if (!token.trim()) {
      setError('Please enter the verification token');
      return;
    }
    
    verifyToken(token);
  };
  
  // If network error, show a specialized error UI with retry option
  if (networkError) {
    return (
      <TenantLayout>
        <Container maxW="xl" py={12}>
          <Box 
            bg={bgColor} 
            p={8} 
            borderRadius="xl" 
            boxShadow="lg" 
            textAlign="center"
          >
            <Icon as={FaTimesCircle} w={20} h={20} color="red.500" mb={6} />
            <Heading size="xl" mb={4}>Connection Error</Heading>
            <Text fontSize="lg" mb={6}>
              We're having trouble connecting to our servers. This could be due to:
            </Text>
            <VStack spacing={4} align="stretch" mb={8}>
              <Alert status="error" borderRadius="md">
                <AlertIcon />
                <Box>
                  <AlertTitle>Server Unavailable</AlertTitle>
                  <AlertDescription>
                    The verification server might be temporarily down.
                  </AlertDescription>
                </Box>
              </Alert>
              <Alert status="warning" borderRadius="md">
                <AlertIcon />
                <Box>
                  <AlertTitle>Network Issues</AlertTitle>
                  <AlertDescription>
                    There might be issues with your internet connection.
                  </AlertDescription>
                </Box>
              </Alert>
            </VStack>
            
            <Box mb={6}>
              <Text fontWeight="bold" mb={2}>Your Verification Token:</Text>
              <Text fontFamily="monospace" bg="gray.100" p={2} borderRadius="md">{token}</Text>
              <Text fontSize="sm" mt={2} color="gray.500">
                You may need to provide this token to customer support if the issue persists.
              </Text>
            </Box>
            
            <VStack spacing={4}>
              <Button 
                colorScheme="blue" 
                leftIcon={<FaRedo />} 
                onClick={handleRetry} 
                size="lg"
                width="full"
              >
                Try Again
              </Button>
              <Button 
                as={RouterLink} 
                to="/tenant" 
                variant="ghost"
              >
                Return to Homepage
              </Button>
            </VStack>
          </Box>
        </Container>
      </TenantLayout>
    );
  }
  
  if (isVerifying) {
    return (
      <TenantLayout>
        <Container maxW="xl" py={12}>
          <Flex direction="column" align="center" justify="center">
            <Spinner size="xl" color="brand.500" thickness="4px" my={10} />
            <Text fontSize="lg">Verifying your email...</Text>
          </Flex>
        </Container>
      </TenantLayout>
    );
  }
  
  if (isVerified) {
    return (
      <TenantLayout>
        <Container maxW="xl" py={12}>
          <Box 
            bg={bgColor} 
            p={8} 
            borderRadius="xl" 
            boxShadow="lg" 
            textAlign="center"
          >
            <Icon as={FaCheckCircle} w={20} h={20} color="green.500" mb={6} />
            <Heading size="xl" mb={4}>Email Verified!</Heading>
            <Text fontSize="lg" mb={4}>
              Your email has been successfully verified. Your account is now active.
            </Text>
            
            {/* Add guidance about potential delay */}
            <Alert status="info" borderRadius="md" mb={6}>
              <AlertIcon />
              <Box>
                <AlertTitle>Important Login Information</AlertTitle>
                <AlertDescription>
                  If you're unable to login immediately, please wait 1-2 minutes for the verification to be fully processed, then try again.
                </AlertDescription>
              </Box>
            </Alert>
            
            <VStack spacing={4}>
              <Button 
                as={RouterLink} 
                to="/tenant/login" 
                colorScheme="brand" 
                size="lg" 
                width="full"
              >
                Log In to Your Account
              </Button>
              <Button 
                as={RouterLink} 
                to="/tenant" 
                variant="outline"
                leftIcon={<FaHome />}
              >
                Go to Homepage
              </Button>
            </VStack>
          </Box>
        </Container>
      </TenantLayout>
    );
  }
  
  return (
    <TenantLayout>
      <Container maxW="xl" py={12}>
        <Box 
          bg={bgColor} 
          p={8} 
          borderRadius="xl" 
          boxShadow="lg" 
          textAlign="center"
        >
          {error ? (
            <>
              <Icon as={FaTimesCircle} w={20} h={20} color="red.500" mb={6} />
              <Heading size="xl" mb={4}>Verification Failed</Heading>
              <Text fontSize="lg" mb={6}>{error}</Text>
              
              <form onSubmit={handleSubmit}>
                <VStack spacing={6} alignItems="stretch">
                  <FormControl isInvalid={!!error}>
                    <FormLabel>Verification Token</FormLabel>
                    <Input
                      value={token}
                      onChange={(e) => setToken(e.target.value)}
                      placeholder="Enter the token from your email"
                      size="lg"
                      fontFamily="monospace"
                    />
                    <FormErrorMessage>{error}</FormErrorMessage>
                  </FormControl>
                  
                  <Button type="submit" colorScheme="brand" size="lg">
                    Verify Email
                  </Button>
                </VStack>
              </form>
              
              <Flex justify="space-between" mt={8}>
                <Button 
                  as={RouterLink} 
                  to="/tenant/login" 
                  leftIcon={<FaArrowLeft />}
                >
                  Back to Login
                </Button>
                <Button
                  as={RouterLink}
                  to="/tenant"
                  leftIcon={<FaHome />}
                  variant="ghost" 
                >
                  Go to Homepage
                </Button>
              </Flex>
            </>
          ) : (
            <>
              <Icon as={FaTimesCircle} w={20} h={20} color="gray.400" mb={6} />
              <Heading size="xl" mb={4}>Verification Token Required</Heading>
              <Text fontSize="lg" mb={6}>
                Please enter the verification token sent to your email address.
              </Text>
              <form onSubmit={handleSubmit}>
                <VStack spacing={6} alignItems="stretch">
                  <FormControl>
                    <FormLabel>Verification Token</FormLabel>
                    <Input
                      value={token}
                      onChange={(e) => setToken(e.target.value)}
                      placeholder="Enter the token from your email"
                      size="lg"
                      fontFamily="monospace"
                    />
                  </FormControl>
                  
                  <Button type="submit" colorScheme="brand" size="lg">
                    Verify Email
                  </Button>
                </VStack>
              </form>
            </>
          )}
        </Box>
      </Container>
    </TenantLayout>
  );
};

export default VerifyEmail;
