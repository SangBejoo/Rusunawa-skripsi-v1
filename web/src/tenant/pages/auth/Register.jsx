import React, { useState } from 'react';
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
  Alert,
  AlertIcon,
  InputGroup,
  InputRightElement,
  IconButton,
  Link as ChakraLink,
  Select,
  useColorModeValue,
  Flex,
  Tabs,
  TabList,
  Tab,
  TabPanels,
  TabPanel,
  useToast,
  Divider,
  Badge,
  Icon,
  Tooltip
} from '@chakra-ui/react';
import { ViewIcon, ViewOffIcon, InfoIcon } from '@chakra-ui/icons';
import { FaGraduationCap, FaUserTie } from 'react-icons/fa';
import { Link, useNavigate } from 'react-router-dom';
import { useTenantAuth } from '../../context/tenantAuthContext';
import LocationPicker from '../../components/map/LocationPicker';

const Register = () => {
  const [tabIndex, setTabIndex] = useState(0);
  const [formData, setFormData] = useState({
    name: '',
    email: '',
    password: '',
    confirmPassword: '',
    phone: '',
    address: '',
    gender: '',
    nim: '',
    tenant_type: 'mahasiswa', // Default to student
    home_latitude: 0,
    home_longitude: 0
  });
  const [error, setError] = useState('');
  const [isLoading, setIsLoading] = useState(false);
  const [showPassword, setShowPassword] = useState(false);
  const [validationErrors, setValidationErrors] = useState({});
  const [locationSelected, setLocationSelected] = useState(false);
  
  // Move all hooks to the top
  const { register } = useTenantAuth();
  const navigate = useNavigate();
  const toast = useToast();
  
  // Move all useColorModeValue calls to the top level
  const pageBgColor = useColorModeValue('gray.50', 'gray.800');
  const boxBgColor = useColorModeValue('white', 'gray.700');
  const inputBgColor = useColorModeValue('white', 'gray.700');
  const studentBadgeBg = useColorModeValue('brand.100', 'brand.800');

  // Handle form field changes
  const handleChange = (e) => {
    const { name, value } = e.target;
    
    // If changing tenant type, clear NIM if switching to non-student
    if (name === "tenant_type" && value === "non_mahasiswa") {
      setFormData(prev => ({ ...prev, [name]: value, nim: '' }));
    } else {
      setFormData(prev => ({ ...prev, [name]: value }));
    }
  };
  
  // Handle location selection from map component
  const handleLocationSelect = (lat, lng) => {
    setFormData(prev => ({
      ...prev,
      home_latitude: lat,
      home_longitude: lng
    }));
    setLocationSelected(true);
  };
  
  // Validate form before submission
  const validateForm = () => {
    const errors = {};
    
    if (!formData.name.trim()) {
      errors.name = 'Name is required';
    }
    
    if (!formData.email.trim()) {
      errors.email = 'Email is required';
    } else if (!/^[^\s@]+@[^\s@]+\.[^\s@]+$/.test(formData.email)) {
      errors.email = 'Please enter a valid email address';
    }
    
    if (!formData.password) {
      errors.password = 'Password is required';
    } else if (formData.password.length < 8) {
      errors.password = 'Password must be at least 8 characters';
    }
    
    if (formData.password !== formData.confirmPassword) {
      errors.confirmPassword = 'Passwords do not match';
    }
    
    if (!formData.gender) {
      errors.gender = 'Please select your gender';
    }
    
    // Validate NIM for students
    if (formData.tenant_type === 'mahasiswa' && !formData.nim.trim()) {
      errors.nim = 'Student ID (NIM) is required for students';
    }
    
    setValidationErrors(errors);
    return Object.keys(errors).length === 0;
  };
  
  // Handle form submission
  const handleSubmit = async (e) => {
    e.preventDefault();
    
    // Reset error state
    setError('');
    
    // Validate form
    if (!validateForm()) {
      return;
    }
    
    setIsLoading(true);
    
    try {
      // Convert tenant_type to type_id for API
      // 1 = mahasiswa, 2 = non_mahasiswa
      const type_id = formData.tenant_type === 'mahasiswa' ? 1 : 2;
      
      // Prepare the data for API
      const registrationData = {
        name: formData.name,
        email: formData.email,
        password: formData.password,
        gender: formData.gender,
        phone: formData.phone || '',
        address: formData.address || '',
        home_latitude: formData.home_latitude,
        home_longitude: formData.home_longitude,
        nim: formData.nim || '',
        tenant_type: formData.tenant_type,
        type_id: type_id
      };
      
      // Call the register function from auth context
      const response = await register(registrationData);
      
      // Show appropriate message based on environment
      let message;
      
      if (process.env.NODE_ENV === 'development') {
        message = 'Registration successful! You can now log in (verification bypassed in development).';
        
        // In development mode we can redirect directly to login since verification is bypassed
        setTimeout(() => {
          navigate('/tenant/login');
        }, 3000);
      } else {
        message = 'Registration successful! Please check your email to complete verification.';
      }
      
      toast({
        title: 'Account created!',
        description: message,
        status: 'success',
        duration: 5000,
        isClosable: true,
      });
      
      // If we're in production, show a link to manually check email
      if (process.env.NODE_ENV !== 'development') {
        // Wait 2 seconds then navigate to a page asking to check email
        setTimeout(() => {
          // In a real app, you might want to navigate to a "check your email" page
          // For now, we'll just stay on the page
          setIsLoading(false);
        }, 2000);
      }
    } catch (err) {
      console.error('Registration error:', err);
      setError(err.message || 'Failed to register. Please try again.');
    } finally {
      setIsLoading(false);
    }
  };
  
  return (
    <Flex minH="100vh" align="center" justify="center" bg={pageBgColor}>
      <Container maxW="lg" py={{ base: '12', md: '24' }} px={{ base: '0', sm: '8' }}>
        <Box py="8" px={{ base: '4', sm: '10' }} bg={boxBgColor} boxShadow="lg" borderRadius="xl">
          <VStack spacing="6" align="stretch">
            <Heading textAlign="center" size="xl">Create Your Account</Heading>
            
            {/* Display form error if any */}
            {error && (
              <Alert status="error" borderRadius="md">
                <AlertIcon />
                {error}
              </Alert>
            )}
            
            <form onSubmit={handleSubmit}>
              <VStack spacing="4" align="flex-start">
                <FormControl isRequired isInvalid={!!validationErrors.name}>
                  <FormLabel htmlFor="name">Full Name</FormLabel>
                  <Input
                    id="name"
                    name="name"
                    type="text"
                    value={formData.name}
                    onChange={handleChange}
                    placeholder="Full Name"
                    bg={inputBgColor}
                  />
                  <FormErrorMessage>{validationErrors.name}</FormErrorMessage>
                </FormControl>
                
                <FormControl isRequired isInvalid={!!validationErrors.email}>
                  <FormLabel htmlFor="email">Email</FormLabel>
                  <Input
                    id="email"
                    name="email"
                    type="email"
                    value={formData.email}
                    onChange={handleChange}
                    placeholder="your.email@example.com"
                    bg={inputBgColor}
                  />
                  <FormErrorMessage>{validationErrors.email}</FormErrorMessage>
                </FormControl>

                <Flex width="100%" gap={4} direction={{ base: 'column', md: 'row' }}>
                  <FormControl isRequired isInvalid={!!validationErrors.gender}>
                    <FormLabel htmlFor="gender">Gender</FormLabel>
                    <Select
                      id="gender"
                      name="gender"
                      placeholder="Select gender"
                      value={formData.gender}
                      onChange={handleChange}
                      bg={inputBgColor}
                    >
                      <option value="P">Female</option>
                      <option value="L">Male</option>
                    </Select>
                    <FormErrorMessage>{validationErrors.gender}</FormErrorMessage>
                  </FormControl>
                  
                  {tabIndex === 0 && (
                    <FormControl isRequired isInvalid={!!validationErrors.nim}>
                      <FormLabel htmlFor="nim">
                        Student ID (NIM)
                        <Tooltip label="Required for student accounts to access student-specific rooms">
                          <InfoIcon ml={1} color="gray.400" />
                        </Tooltip>
                      </FormLabel>
                      <Input
                        id="nim"
                        name="nim"
                        type="text"
                        value={formData.nim}
                        onChange={handleChange}
                        placeholder="Enter your NIM"
                        bg={inputBgColor}
                      />
                      <FormErrorMessage>{validationErrors.nim}</FormErrorMessage>
                    </FormControl>
                  )}
                </Flex>
                
                <FormControl isInvalid={!!validationErrors.phone}>
                  <FormLabel htmlFor="phone">Phone Number</FormLabel>
                  <Input
                    id="phone"
                    name="phone"
                    type="tel"
                    value={formData.phone}
                    onChange={handleChange}
                    placeholder="Phone number"
                    bg={inputBgColor}
                  />
                  <FormErrorMessage>{validationErrors.phone}</FormErrorMessage>
                </FormControl>
                
                <FormControl>
                  <FormLabel htmlFor="address">Address</FormLabel>
                  <Input
                    id="address"
                    name="address"
                    type="text"
                    value={formData.address}
                    onChange={handleChange}
                    placeholder="Your address"
                    bg={inputBgColor}
                  />
                </FormControl>

                <Divider my={2} />
                
                <FormControl isRequired isInvalid={!!validationErrors.location}>
                  <FormLabel>
                    Your Home Location
                    <Tooltip label="Used to calculate distance to campus for room assignment priority">
                      <InfoIcon ml={1} color="gray.400" />
                    </Tooltip>
                  </FormLabel>
                  <LocationPicker 
                    value={{
                      lat: formData.home_latitude || 0,
                      lng: formData.home_longitude || 0
                    }}
                    onChange={handleLocationSelect}
                  />
                  {!locationSelected && !validationErrors.location && (
                    <Text fontSize="xs" color="gray.500" mt={1}>
                      Click on the map to select your home location
                    </Text>
                  )}
                  <FormErrorMessage>{validationErrors.location}</FormErrorMessage>
                </FormControl>
                
                <Divider my={2} />
                
                <FormControl isRequired isInvalid={!!validationErrors.password}>
                  <FormLabel htmlFor="password">Password</FormLabel>
                  <InputGroup>
                    <Input
                      id="password"
                      name="password"
                      type={showPassword ? 'text' : 'password'}
                      value={formData.password}
                      onChange={handleChange}
                      bg={inputBgColor}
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

                <FormControl isRequired isInvalid={!!validationErrors.confirmPassword}>
                  <FormLabel htmlFor="confirmPassword">Confirm Password</FormLabel>
                  <Input
                    id="confirmPassword"
                    name="confirmPassword"
                    type="password"
                    value={formData.confirmPassword}
                    onChange={handleChange}
                    bg={inputBgColor}
                  />
                  <FormErrorMessage>{validationErrors.confirmPassword}</FormErrorMessage>
                </FormControl>
                
                <Button
                  type="submit"
                  colorScheme="brand"
                  size="lg"
                  isLoading={isLoading}
                  loadingText="Creating account..."
                  width="full"
                >
                  Create Account
                </Button>
              </VStack>
            </form>
            
            <Flex justify="center" mt={4}>
              <Text>
                Already have an account?{' '}
                <ChakraLink as={Link} to="/tenant/login" color="brand.500">
                  Sign in
                </ChakraLink>
              </Text>
            </Flex>
          </VStack>
        </Box>
      </Container>
    </Flex>
  );
};

export default Register;
