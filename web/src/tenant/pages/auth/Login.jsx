import React, { useState } from 'react';
import { Link as RouterLink, useNavigate } from 'react-router-dom';
import {
  Box,
  Button,
  Container,
  FormControl,
  FormLabel,
  FormErrorMessage,
  Heading,
  Input,
  VStack,
  Text,
  InputGroup,
  InputRightElement,
  IconButton,
  Link,
  Flex,
  Divider,
  useColorModeValue,
  Alert,
  AlertIcon,
  AlertTitle,
  AlertDescription,
  Icon,
  useToast
} from '@chakra-ui/react';
import { ViewIcon, ViewOffIcon, InfoIcon } from '@chakra-ui/icons';
import { FaEnvelope, FaEnvelopeOpen } from 'react-icons/fa';
import { useTenantAuth } from '../../context/tenantAuthContext';
import tenantAuthService from '../../services/tenantAuthService';

const Login = () => {
  const [formData, setFormData] = useState({
    email: '',
    password: '',
  });
  const [error, setError] = useState('');
  const [isLoading, setIsLoading] = useState(false);
  const [showPassword, setShowPassword] = useState(false);
  const [verificationNeeded, setVerificationNeeded] = useState(false);
  const [loginEmail, setLoginEmail] = useState('');
  
  const navigate = useNavigate();
  const { login } = useTenantAuth();
  const toast = useToast();

  // Move all useColorModeValue hooks to the top level
  const pageBgColor = useColorModeValue('gray.50', 'gray.800');
  const boxBgColor = useColorModeValue('white', 'gray.700');
  const borderColor = useColorModeValue('gray.200', 'gray.600');
  const inputBgColor = useColorModeValue('white', 'gray.700');
  const logoColor = useColorModeValue('brand.500', 'brand.200');
  
  const handleChange = (e) => {
    const { name, value } = e.target;
    setFormData(prevState => ({ ...prevState, [name]: value }));
  };
  
  // Handle email verification error specifically
  const handleSubmit = async (e) => {
    e.preventDefault();
    setError('');
    setIsLoading(true);

    try {
      setLoginEmail(formData.email); // Store email for verification prompt
      
      // Ensure we're sending a proper object with email and password
      const credentials = {
        email: formData.email,
        password: formData.password
      };
      
      console.log('Attempting login with:', { email: credentials.email, passwordLength: credentials.password?.length });
      
      await login(credentials);
      navigate('/tenant'); // Or wherever you want to redirect after login
    } catch (err) {
      console.error('Login error:', err);
      
      // Check specifically for email verification error
      if (err.message && err.message.includes('email not verified')) {
        setVerificationNeeded(true);
      } else {
        setError(err.message || 'Login failed. Please check your credentials.');
      }
    } finally {
      setIsLoading(false);
    }
  };

  // Show verification needed UI if applicable
  if (verificationNeeded) {
    return (
      <Flex minH="100vh" align="center" justify="center" bg={pageBgColor}>
        <Container maxW="lg" py={{ base: '12', md: '24' }} px={{ base: '0', sm: '8' }}>
          <Box bg={boxBgColor} p={8} borderRadius="xl" boxShadow="lg">
            <VStack spacing={6} align="stretch">
              <Icon as={FaEnvelope} w={16} h={16} color="brand.500" mx="auto" />
              <Heading textAlign="center" size="xl">Email Verification Required</Heading>
              
              <Alert status="warning" borderRadius="md">
                <AlertIcon />
                <Box>
                  <AlertTitle>Your email is not verified</AlertTitle>
                  <AlertDescription>
                    Please check your inbox for the verification link, or request a new one.
                  </AlertDescription>
                </Box>
              </Alert>
              
              <Text>
                We've sent a verification link to <strong>{loginEmail}</strong>. 
                Please check your inbox and click the link to verify your email.
              </Text>
              
              <Button
                mt={4}
                colorScheme="brand"
                onClick={async () => {
                  try {
                    await tenantAuthService.resendVerification({ email: loginEmail });
                    toast({
                      title: "Verification Email Sent",
                      description: "Please check your inbox for the verification link",
                      status: "success",
                      duration: 5000,
                      isClosable: true,
                    });
                  } catch (err) {
                    toast({
                      title: "Failed to Resend Verification",
                      description: err.message || "Please try again later",
                      status: "error",
                      duration: 5000,
                      isClosable: true,
                    });
                  }
                }}
                isLoading={isLoading}
                loadingText="Sending..."
              >
                Resend Verification Email
              </Button>
              
              <Button 
                variant="outline" 
                leftIcon={<FaEnvelopeOpen />} 
                onClick={() => navigate('/tenant/verify-email')}
              >
                I Have a Verification Code
              </Button>
              
              <Divider />
              
              <Button 
                variant="ghost" 
                onClick={() => setVerificationNeeded(false)}
              >
                Back to Login
              </Button>
            </VStack>
          </Box>
        </Container>
      </Flex>
    );
  }
  
  return (
    <Flex minH="100vh" align="center" justify="center" bg={pageBgColor}>
      <Container maxW="md" py={{ base: '12', md: '24' }} px={{ base: '0', sm: '8' }}>
        <Box
          py="8"
          px={{ base: '4', sm: '10' }}
          bg={boxBgColor}
          boxShadow="lg"
          borderRadius="xl"
        >
          <VStack spacing="6" align="stretch">
            <Heading textAlign="center" size="xl">Sign In</Heading>
            <Text textAlign="center" color="gray.500">
              Enter your email and password to access your account
            </Text>
            
            {error && (
              <Alert status="error" borderRadius="md">
                <AlertIcon />
                {error}
              </Alert>
            )}
            
            <form onSubmit={handleSubmit}>
              <VStack spacing="5">
                <FormControl isRequired>
                  <FormLabel htmlFor="email">Email</FormLabel>
                  <Input
                    id="email"
                    name="email"
                    type="email"
                    autoComplete="email"
                    value={formData.email}
                    onChange={handleChange}
                    bg={inputBgColor}
                  />
                </FormControl>
                
                <FormControl isRequired>
                  <FormLabel htmlFor="password">Password</FormLabel>
                  <InputGroup>
                    <Input
                      id="password"
                      name="password"
                      type={showPassword ? 'text' : 'password'}
                      autoComplete="current-password"
                      value={formData.password}
                      onChange={handleChange}
                      bg={inputBgColor}
                    />
                    <InputRightElement h="full">
                      <IconButton
                        aria-label={showPassword ? "Hide password" : "Show password"}
                        variant="ghost"
                        onClick={() => setShowPassword(!showPassword)}
                        icon={showPassword ? <ViewOffIcon /> : <ViewIcon />}
                      />
                    </InputRightElement>
                  </InputGroup>
                </FormControl>
                
                <Flex width="100%" justify="flex-end">
                  <Link as={RouterLink} to="/tenant/forgot-password" color="brand.500">
                    Forgot password?
                  </Link>
                </Flex>
                
                <Button
                  type="submit"
                  colorScheme="brand"
                  width="100%"
                  mt={4}
                  isLoading={isLoading}
                  loadingText="Signing in..."
                >
                  Sign In
                </Button>
              </VStack>
            </form>
            
            <Divider my={4} />
            
            <Text align="center">
              Don't have an account?{' '}
              <Link as={RouterLink} to="/tenant/register" color="brand.500" fontWeight="semibold">
                Sign up
              </Link>
            </Text>
          </VStack>
        </Box>
      </Container>
    </Flex>
  );
};

export default Login;
