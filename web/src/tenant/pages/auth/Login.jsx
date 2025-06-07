import React, { useState, useEffect } from 'react';
import {
  Box,
  Button,
  Container,
  FormControl,
  FormLabel,
  Heading,
  Input,
  VStack,
  Text,
  Alert,
  AlertIcon,
  InputGroup,
  InputRightElement,
  IconButton,
  Link as ChakraLink,
  useColorModeValue,
  Image,
  Flex,
  FormErrorMessage,
  Checkbox,
  useToast
} from '@chakra-ui/react';
import { ViewIcon, ViewOffIcon } from '@chakra-ui/icons';
import { Link, useNavigate, useLocation } from 'react-router-dom';
import { useTenantAuth } from '../../context/tenantAuthContext';

const Login = () => {
  const [email, setEmail] = useState('');
  const [password, setPassword] = useState('');
  const [error, setError] = useState('');
  const [isLoading, setIsLoading] = useState(false);
  const [showPassword, setShowPassword] = useState(false);
  const [rememberMe, setRememberMe] = useState(false);
  const [validationErrors, setValidationErrors] = useState({});
  const { login, loading: authLoading } = useTenantAuth();
  const navigate = useNavigate();
  const location = useLocation();
  const toast = useToast();
  
  // Get redirect URL from location state or default to homepage
  const from = location.state?.from?.pathname || "/tenant";
  
  // Check for stored email if user selected "remember me" previously
  useEffect(() => {
    const storedEmail = localStorage.getItem('rememberedEmail');
    if (storedEmail) {
      setEmail(storedEmail);
      setRememberMe(true);
    }
  }, []);

  const validateForm = () => {
    const errors = {};
    
    if (!email.trim()) {
      errors.email = 'Email is required';
    } else if (!/^[^\s@]+@[^\s@]+\.[^\s@]+$/.test(email)) {
      errors.email = 'Please enter a valid email address';
    }
    
    if (!password) {
      errors.password = 'Password is required';
    }
    
    setValidationErrors(errors);
    return Object.keys(errors).length === 0;
  };
  
  const handleSubmit = async (e) => {
    e.preventDefault();
    setError('');
    
    if (!validateForm()) {
      return;
    }
    
    setIsLoading(true);

    // Save email if remember me is checked
    if (rememberMe) {
      localStorage.setItem('rememberedEmail', email);
    } else {
      localStorage.removeItem('rememberedEmail');
    }

    try {
      const response = await login(email, password);
      
      // Show welcome toast - handle case where tenant might be missing or name is undefined
      const tenantName = response?.name || 'User';
      
      toast({
        title: `Welcome back, ${tenantName}!`,
        description: 'Login successful',
        status: 'success',
        duration: 4000,
        isClosable: true,
      });
      
      // Navigate to destination
      navigate(from, { replace: true });
    } catch (err) {
      console.error('Login error:', err);
      setError(
        err.message || 
        'Failed to login. Please check your credentials.'
      );
    } finally {
      setIsLoading(false);
    }
  };

  // Use combined loading state from both component and auth context
  const combinedLoading = isLoading || authLoading;

  const pageColorBg = useColorModeValue('gray.50', 'gray.800');
  const boxBg = useColorModeValue('white', 'gray.700');
  const inputBg = useColorModeValue('white', 'gray.700');

  return (
    <Flex
      minH={'100vh'}
      align={'center'}
      justify={'center'}
      bg={pageColorBg}
    >
      <Container maxW="lg" py={{ base: '12', md: '24' }} px={{ base: '0', sm: '8' }}>
        <Box
          py="8"
          px={{ base: '4', sm: '10' }}
          bg={boxBg}
          boxShadow={'lg'}
          borderRadius={'xl'}
        >
          <VStack spacing="6">
            <Image 
              src="/logo.png" 
              alt="Rusunawa Logo"
              boxSize="80px"
              fallbackSrc="/fallback-logo.png" // Use local fallback image instead of external service
            />
            
            <Heading as="h1" size="xl">Tenant Login</Heading>
            
            {/* If there was a pending booking, show info message */}
            {location.state?.pendingBooking && (
              <Alert status="info" borderRadius="md">
                <AlertIcon />
                Please login to continue with your room booking.
              </Alert>
            )}
            
            {error && (
              <Alert status="error" borderRadius="md">
                <AlertIcon />
                {error}
              </Alert>
            )}
            
            <form onSubmit={handleSubmit} style={{ width: '100%' }}>
              <VStack spacing="5" align="flex-start">
                <FormControl isRequired isInvalid={!!validationErrors.email}>
                  <FormLabel htmlFor="email">Email</FormLabel>
                  <Input
                    id="email"
                    type="email"
                    value={email}
                    onChange={(e) => setEmail(e.target.value)}
                    placeholder="your.email@example.com"
                    bg={inputBg}
                  />
                  <FormErrorMessage>{validationErrors.email}</FormErrorMessage>
                </FormControl>
                
                <FormControl isRequired isInvalid={!!validationErrors.password}>
                  <FormLabel htmlFor="password">Password</FormLabel>
                  <InputGroup>
                    <Input
                      id="password"
                      type={showPassword ? 'text' : 'password'}
                      value={password}
                      onChange={(e) => setPassword(e.target.value)}
                      bg={inputBg}
                    />
                    <InputRightElement>
                      <IconButton
                        aria-label={showPassword ? "Hide password" : "Show password"}
                        icon={showPassword ? <ViewOffIcon /> : <ViewIcon />}
                        onClick={() => setShowPassword(!showPassword)}
                        variant="ghost"
                      />
                    </InputRightElement>
                  </InputGroup>
                  <FormErrorMessage>{validationErrors.password}</FormErrorMessage>
                </FormControl>

                <Flex width="100%" justify="space-between" align="center">
                  <Checkbox 
                    colorScheme="brand"
                    isChecked={rememberMe}
                    onChange={(e) => setRememberMe(e.target.checked)}
                  >
                    Remember me
                  </Checkbox>
                  
                  <ChakraLink color="brand.500" as={Link} to="/tenant/forgot-password">
                    Forgot Password?
                  </ChakraLink>
                </Flex>
                
                <Button
                  type="submit"
                  colorScheme="brand"
                  size="lg"
                  fontSize="md"
                  isLoading={combinedLoading}
                  loadingText="Signing in..."
                  width="full"
                  mt={2}
                >
                  Sign in
                </Button>
              </VStack>
            </form>
            
            <Text align="center">
              Don't have an account?{' '}
              <ChakraLink as={Link} to="/tenant/register" color="brand.500">
                Register now
              </ChakraLink>
            </Text>
          </VStack>
        </Box>
      </Container>
    </Flex>
  );
};

export default Login;
