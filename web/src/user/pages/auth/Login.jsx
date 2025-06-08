import React, { useState } from 'react';
import {
  Box,
  Button,
  Flex,
  FormControl,
  FormLabel,
  Heading,
  Input,
  Stack,
  Image,
  Text,
  Link,
  FormErrorMessage,
  useToast,
  InputGroup,
  InputRightElement,
  IconButton,
  Alert,
  AlertIcon,
  Divider,
  useColorModeValue,
} from '@chakra-ui/react';
import { ViewIcon, ViewOffIcon } from '@chakra-ui/icons';
import { Link as RouterLink, useNavigate, useLocation } from 'react-router-dom';
import { useAuth } from '../../context/authContext';
import logo from '../../../assets/images/rusunawa-logo.png';

const Login = () => {
  const [formData, setFormData] = useState({
    email: '',
    password: ''
  });
  const [errors, setErrors] = useState({});
  const [isSubmitting, setIsSubmitting] = useState(false);
  const [showPassword, setShowPassword] = useState(false);
  const [loginError, setLoginError] = useState('');
  
  const { login } = useAuth();
  const toast = useToast();
  const navigate = useNavigate();
  const location = useLocation();
  const from = location.state?.from?.pathname || '/admin/dashboard';

  const handleChange = (e) => {
    const { name, value } = e.target;
    setFormData(prev => ({
      ...prev,
      [name]: value
    }));
  };

  const validateForm = () => {
    const newErrors = {};
    
    if (!formData.email) {
      newErrors.email = 'Email is required';
    } else if (!/\S+@\S+\.\S+/.test(formData.email)) {
      newErrors.email = 'Email address is invalid';
    }
    
    if (!formData.password) {
      newErrors.password = 'Password is required';
    }
    
    setErrors(newErrors);
    return Object.keys(newErrors).length === 0;
  };

  const handleSubmit = async (e) => {
    e.preventDefault();
    setLoginError('');
    
    if (!validateForm()) return;
    
    setIsSubmitting(true);
    
    try {
      const response = await login(formData.email, formData.password);
      
      toast({
        title: 'Login successful',
        description: response.status.message || 'Welcome to Rusunawa Admin Dashboard',
        status: 'success',
        duration: 3000,
        isClosable: true,
      });
      
      navigate(from, { replace: true });
    } catch (error) {
      const errorMessage = error.response?.data?.status?.message 
                       || error.message 
                       || 'Invalid email or password';
      
      setLoginError(errorMessage);
      toast({
        title: 'Login failed',
        description: errorMessage,
        status: 'error',
        duration: 5000,
        isClosable: true,
      });
    } finally {
      setIsSubmitting(false);
    }
  };

  return (
    <Flex
      minH={'100vh'}
      align={'center'}
      justify={'center'}
      bg={useColorModeValue('gray.50', 'gray.800')}
    >
      <Stack spacing={8} mx={'auto'} maxW={'lg'} py={12} px={6} w={{ base: "90%", md: "md" }}>
        <Stack align={'center'}>
          <Image src={logo} alt="Rusunawa Logo" boxSize="80px" />
          <Heading fontSize={'3xl'} color="brand.500">Admin Login</Heading>
          <Text fontSize={'lg'} color={'gray.600'}>
            Sign in to access the admin dashboard
          </Text>
        </Stack>
        <Box
          rounded={'lg'}
          bg={useColorModeValue('white', 'gray.700')}
          boxShadow={'lg'}
          p={8}
        >
          {loginError && (
            <Alert status="error" mb={4} borderRadius="md">
              <AlertIcon />
              {loginError}
            </Alert>
          )}
          
          <form onSubmit={handleSubmit}>
            <Stack spacing={4}>
              <FormControl id="email" isInvalid={errors.email}>
                <FormLabel>Email address</FormLabel>
                <Input 
                  type="email"
                  name="email"
                  value={formData.email}
                  onChange={handleChange}
                />
                <FormErrorMessage>{errors.email}</FormErrorMessage>
              </FormControl>
              <FormControl id="password" isInvalid={errors.password}>
                <FormLabel>Password</FormLabel>
                <InputGroup>
                  <Input
                    type={showPassword ? 'text' : 'password'}
                    name="password"
                    value={formData.password}
                    onChange={handleChange}
                  />
                  <InputRightElement>
                    <IconButton
                      size="sm"
                      variant="ghost"
                      aria-label={showPassword ? 'Hide password' : 'Show password'}
                      icon={showPassword ? <ViewOffIcon /> : <ViewIcon />}
                      onClick={() => setShowPassword(!showPassword)}
                    />
                  </InputRightElement>
                </InputGroup>
                <FormErrorMessage>{errors.password}</FormErrorMessage>
              </FormControl>
              <Stack spacing={5}>
                <Stack
                  direction={{ base: 'column', sm: 'row' }}
                  align={'start'}
                  justify={'space-between'}
                >
                  <Link as={RouterLink} to="/admin/forgot-password" color={'blue.400'}>
                    Forgot password?
                  </Link>
                </Stack>
                <Button
                  type="submit"
                  bg={'brand.400'}
                  color={'white'}
                  _hover={{
                    bg: 'brand.500',
                  }}
                  isLoading={isSubmitting}
                  loadingText="Signing in"
                >
                  Sign in
                </Button>
              </Stack>
            </Stack>
          </form>
          
          {/* Add registration section with divider */}
          <Box mt={6}>
            <Divider mb={6} />
            <Flex direction="column" align="center">
              <Text align="center" mb={2}>
                Don't have an admin account?
              </Text>
              <Button
                as={RouterLink}
                to="/admin/register"
                colorScheme="blue"
                variant="outline"
                width="full"
              >
                Register new admin
              </Button>
            </Flex>
          </Box>
        </Box>
      </Stack>
    </Flex>
  );
};

export default Login;
