import React, { useState } from 'react';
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
  Select,
  useColorModeValue,
  Flex,
  Tabs,
  TabList,
  Tab,
  TabPanels,
  TabPanel,
  useToast,
  Divider
} from '@chakra-ui/react';
import { ViewIcon, ViewOffIcon } from '@chakra-ui/icons';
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
    tenant_type: '',
    home_latitude: 0,
    home_longitude: 0
  });
  const [error, setError] = useState('');
  const [isLoading, setIsLoading] = useState(false);
  const [showPassword, setShowPassword] = useState(false);
  
  // Move all hooks to the top
  const { register } = useTenantAuth();
  const navigate = useNavigate();
  const toast = useToast();
  
  // Move all useColorModeValue calls to the top level
  const pageBgColor = useColorModeValue('gray.50', 'gray.800');
  const boxBgColor = useColorModeValue('white', 'gray.700');
  const inputBgColor = useColorModeValue('white', 'gray.700');

  const handleTabChange = (index) => {
    setTabIndex(index);
    // Set tenant_type based on the tab
    if (index === 0) {
      // Student tab
      setFormData(prev => ({ 
        ...prev, 
        tenant_type: formData.gender === 'P' ? 'mahasiswa_putri' : 'mahasiswa_putra' 
      }));
    } else {
      // Non-student tab
      setFormData(prev => ({ ...prev, tenant_type: 'non_mahasiswa', nim: '' }));
    }
  };

  const handleChange = (e) => {
    const { name, value } = e.target;
    
    // Update gender and tenant_type accordingly
    if (name === 'gender' && tabIndex === 0) {
      setFormData(prev => ({ 
        ...prev, 
        [name]: value,
        tenant_type: value === 'P' ? 'mahasiswa_putri' : 'mahasiswa_putra'
      }));
    } else {
      setFormData(prev => ({ ...prev, [name]: value }));
    }
  };

  // Handle location change from LocationPicker
  const handleLocationChange = (location) => {
    setFormData(prev => ({ 
      ...prev, 
      home_latitude: location.lat,
      home_longitude: location.lng
    }));
  };

  const validateForm = () => {
    // Basic validation
    if (!formData.name.trim()) {
      setError('Name is required');
      return false;
    }
    
    if (!formData.email.trim()) {
      setError('Email is required');
      return false;
    }
    
    // Simple email validation
    const emailRegex = /^[^\s@]+@[^\s@]+\.[^\s@]+$/;
    if (!emailRegex.test(formData.email)) {
      setError('Please enter a valid email address');
      return false;
    }
    
    if (!formData.password) {
      setError('Password is required');
      return false;
    }
    
    if (formData.password.length < 6) {
      setError('Password must be at least 6 characters long');
      return false;
    }
    
    if (formData.password !== formData.confirmPassword) {
      setError('Passwords do not match');
      return false;
    }

    if (!formData.gender) {
      setError('Gender is required');
      return false;
    }

    if (tabIndex === 0 && !formData.nim) {
      setError('Student ID (NIM) is required');
      return false;
    }

    if (formData.home_latitude === 0 && formData.home_longitude === 0) {
      setError('Please select your home location on the map');
      return false;
    }
    
    return true;
  };

  const handleSubmit = async (e) => {
    e.preventDefault();
    setError('');
    
    if (!validateForm()) {
      return;
    }

    setIsLoading(true);

    // Create registration payload (excluding confirmPassword)
    const { confirmPassword, ...registrationData } = formData;

    try {
      await register(registrationData);
      
      toast({
        title: 'Account created.',
        description: "Registration successful! You can now login.",
        status: 'success',
        duration: 5000,
        isClosable: true,
      });
      
      navigate('/tenant/login');
    } catch (err) {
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
                <Tab>I'm a Student</Tab>
                <Tab>I'm not a Student</Tab>
              </TabList>
              <TabPanels>
                {/* Both tabs use the same form but different validation/fields */}
                <TabPanel>
                  <Text mb={4}>
                    Student accounts require a valid Student ID (NIM)
                  </Text>
                </TabPanel>
                <TabPanel>
                  <Text mb={4}>
                    Register as a non-student for general room booking
                  </Text>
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
                <FormControl isRequired>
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
                </FormControl>
                
                <FormControl isRequired>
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
                </FormControl>

                <Flex width="100%" gap={4} direction={{ base: 'column', md: 'row' }}>
                  <FormControl isRequired>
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
                  </FormControl>
                  
                  {tabIndex === 0 && (
                    <FormControl isRequired>
                      <FormLabel htmlFor="nim">Student ID (NIM)</FormLabel>
                      <Input
                        id="nim"
                        name="nim"
                        type="text"
                        value={formData.nim}
                        onChange={handleChange}
                        placeholder="Enter your NIM"
                        bg={inputBgColor}
                      />
                    </FormControl>
                  )}
                </Flex>
                
                <FormControl>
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
                
                <FormControl isRequired>
                  <FormLabel>Your Home Location</FormLabel>
                  <LocationPicker 
                    value={{
                      lat: formData.home_latitude || 0,
                      lng: formData.home_longitude || 0
                    }}
                    onChange={handleLocationChange}
                  />
                </FormControl>
                
                <Divider my={2} />
                
                <FormControl isRequired>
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
                </FormControl>

                <FormControl isRequired>
                  <FormLabel htmlFor="confirmPassword">Confirm Password</FormLabel>
                  <Input
                    id="confirmPassword"
                    name="confirmPassword"
                    type="password"
                    value={formData.confirmPassword}
                    onChange={handleChange}
                    bg={inputBgColor}
                  />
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
                  Create Account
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
