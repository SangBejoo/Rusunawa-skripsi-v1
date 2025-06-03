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
  const nonStudentBadgeBg = useColorModeValue('gray.100', 'gray.700');

  const handleTabChange = (index) => {
    setTabIndex(index);
    // Set tenant_type based on the tab
    if (index === 0) {
      // Student tab
      setFormData(prev => ({ 
        ...prev, 
        tenant_type: 'mahasiswa' 
      }));
    } else {
      // Non-student tab
      setFormData(prev => ({ ...prev, tenant_type: 'non_mahasiswa', nim: '' }));
    }
    // Clear any validation errors when switching tabs
    setValidationErrors({});
  };

  const handleChange = (e) => {
    const { name, value } = e.target;
    
    // Just update the field value without changing tenant_type based on gender
    setFormData(prev => ({ ...prev, [name]: value }));

    // Clear validation error for this field when the user makes changes
    if (validationErrors[name]) {
      setValidationErrors(prev => {
        const newErrors = {...prev};
        delete newErrors[name];
        return newErrors;
      });
    }
  };

  // Handle location change from LocationPicker
  const handleLocationChange = (location) => {
    setFormData(prev => ({ 
      ...prev, 
      home_latitude: location.lat,
      home_longitude: location.lng
    }));
    setLocationSelected(true);
    
    // Clear location validation error
    if (validationErrors.location) {
      setValidationErrors(prev => {
        const newErrors = {...prev};
        delete newErrors.location;
        return newErrors;
      });
    }
  };

  const validateForm = () => {
    const errors = {};
    
    // Basic validation
    if (!formData.name.trim()) {
      errors.name = 'Name is required';
    }
    
    if (!formData.email.trim()) {
      errors.email = 'Email is required';
    } else {
      // Simple email validation
      const emailRegex = /^[^\s@]+@[^\s@]+\.[^\s@]+$/;
      if (!emailRegex.test(formData.email)) {
        errors.email = 'Please enter a valid email address';
      }
    }
    
    if (!formData.password) {
      errors.password = 'Password is required';
    } else if (formData.password.length < 6) {
      errors.password = 'Password must be at least 6 characters long';
    }
    
    if (formData.password !== formData.confirmPassword) {
      errors.confirmPassword = 'Passwords do not match';
    }

    if (!formData.gender) {
      errors.gender = 'Gender is required';
    }

    if (formData.tenant_type === 'mahasiswa' && !formData.nim) {
      errors.nim = 'Student ID (NIM) is required for student accounts';
    }

    if (formData.home_latitude === 0 && formData.home_longitude === 0) {
      errors.location = 'Please select your home location on the map';
    }

    // Validate phone number (optional field but must be valid if provided)
    if (formData.phone && !/^[0-9+\-\s()]*$/.test(formData.phone)) {
      errors.phone = 'Please enter a valid phone number';
    }
    
    setValidationErrors(errors);
    return Object.keys(errors).length === 0;
  };

  const handleSubmit = async (e) => {
    e.preventDefault();
    setError('');
    
    if (!validateForm()) {
      // Show a toast for validation errors
      toast({
        title: 'Form has errors',
        description: 'Please fix the highlighted fields and try again.',
        status: 'error',
        duration: 3000,
        isClosable: true,
      });
      return;
    }

    setIsLoading(true);

    // Create registration payload (excluding confirmPassword)
    const { confirmPassword, ...registrationData } = formData;

    try {
      await register(registrationData);
      
      toast({
        title: 'Account created!',
        description: formData.tenant_type === 'mahasiswa' 
          ? "Student account registered successfully. You can now login." 
          : "Account registered successfully. You can now login.",
        status: 'success',
        duration: 5000,
        isClosable: true,
      });
      
      navigate('/tenant/login');
    } catch (err) {
      console.error('Registration error:', err);
      setError(err.response?.data?.message || err.message || 'Registration failed. Please try again.');
    } finally {
      setIsLoading(false);
    }
  };

  return (
    <Flex
      minH={'100vh'}
      align={'center'}
      justify={'center'}
      bg={pageBgColor}
      py={10}
    >
      <Container maxW="lg" py={{ base: '6', md: '12' }} px={{ base: '0', sm: '8' }}>
        <Box
          py="8"
          px={{ base: '4', sm: '10' }}
          bg={boxBgColor}
          boxShadow={'lg'}
          borderRadius={'xl'}
        >
          <VStack spacing="6">
            <Heading as="h1" size="xl">Create an Account</Heading>
            
            <Tabs 
              isFitted 
              variant="enclosed" 
              width="100%" 
              index={tabIndex} 
              onChange={handleTabChange}
              colorScheme="brand"
            >
              <TabList mb="1em">
                <Tab>
                  <Flex align="center">
                    <Icon as={FaGraduationCap} mr={2} />
                    <Text>Student</Text>
                  </Flex>
                </Tab>
                <Tab>
                  <Flex align="center">
                    <Icon as={FaUserTie} mr={2} />
                    <Text>Non-Student</Text>
                  </Flex>
                </Tab>
              </TabList>
              <TabPanels>
                <TabPanel>
                  <VStack spacing={1} align="start">
                    <Badge colorScheme="brand" px={2} py={1} borderRadius="md" bg={studentBadgeBg}>
                      Student Account
                    </Badge>
                    <Text mt={2} fontSize="sm">
                      Student accounts require a valid Student ID (NIM) and grant access to student-specific rooms and rates.
                    </Text>
                  </VStack>
                </TabPanel>
                <TabPanel>
                  <VStack spacing={1} align="start">
                    <Badge colorScheme="gray" px={2} py={1} borderRadius="md" bg={nonStudentBadgeBg}>
                      Non-Student Account
                    </Badge>
                    <Text mt={2} fontSize="sm">
                      Non-student accounts are for general users who don't qualify for student-specific rooms.
                    </Text>
                  </VStack>
                </TabPanel>
              </TabPanels>
            </Tabs>
            
            {error && (
              <Alert status="error" borderRadius="md">
                <AlertIcon />
                {error}
              </Alert>
            )}
            
            <form onSubmit={handleSubmit} style={{ width: '100%' }}>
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
                    onChange={handleLocationChange}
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
                  fontSize="md"
                  isLoading={isLoading}
                  width="full"
                  mt={4}
                >
                  Create {formData.tenant_type === 'mahasiswa' ? 'Student' : ''} Account
                </Button>
              </VStack>
            </form>
            
            <Text align="center">
              Already have an account?{' '}
              <ChakraLink as={Link} to="/tenant/login" color="brand.500">
                Sign in
              </ChakraLink>
            </Text>
          </VStack>
        </Box>
      </Container>
    </Flex>
  );
};

export default Register;
