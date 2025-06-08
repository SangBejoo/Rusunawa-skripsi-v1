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
  Tooltip,
  Step,
  StepDescription,
  StepIcon,
  StepIndicator,
  StepNumber,
  StepSeparator,
  StepStatus,
  StepTitle,
  Stepper
} from '@chakra-ui/react';
import { ViewIcon, ViewOffIcon, InfoIcon, CheckIcon } from '@chakra-ui/icons';
import { FaGraduationCap, FaUserTie } from 'react-icons/fa';
import { Link, useNavigate } from 'react-router-dom';
import { useTenantAuth } from '../../context/tenantAuthContext';
import LocationPicker from '../../components/map/LocationPicker';
import { getTenantTypeId } from '../../utils/validationUtils';

const Register = () => {
  const [activeStep, setActiveStep] = useState(0);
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
    homeLatitude: null,
    homeLongitude: null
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

  const steps = [
    { title: 'Account Info', description: 'Create account' },
    { title: 'Personal Details', description: 'Add your information' },
    { title: 'Location', description: 'Where you live' }
  ];

  // Handle next step
  const handleNextStep = () => {
    const stepErrors = validateStep(activeStep);
    
    if (Object.keys(stepErrors).length > 0) {
      setValidationErrors(stepErrors);
      return;
    }
    
    setActiveStep((prev) => Math.min(prev + 1, steps.length - 1));
  };

  // Handle previous step
  const handlePrevStep = () => {
    setActiveStep((prev) => Math.max(prev - 1, 0));
  };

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
  const handleLocationSelect = (position) => {
    if (position && typeof position === 'object') {
      // Extract lat and lng from the position object
      const { lat, lng } = position;
      
      // Format these as numbers with proper precision
      const latitude = parseFloat(parseFloat(lat).toFixed(7));
      const longitude = parseFloat(parseFloat(lng).toFixed(7));
      
      console.log("Location selected:", { latitude, longitude });
      
      // Update the form data
      setFormData(prev => ({
        ...prev,
        homeLatitude: latitude,
        homeLongitude: longitude
      }));
      setLocationSelected(true);
    }
  };
  
  // Validate current step
  const validateStep = (step) => {
    const errors = {};
    
    // Step 0 - Account Info
    if (step === 0) {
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
    }
    
    // Step 1 - Personal Details
    if (step === 1) {
      if (!formData.name.trim()) {
        errors.name = 'Full name is required';
      }
      
      if (!formData.gender) {
        errors.gender = 'Please select your gender';
      }
      
      // Validate NIM for students
      if (formData.tenant_type === 'mahasiswa' && !formData.nim.trim()) {
        errors.nim = 'Student ID (NIM) is required for students';
      }
      
      if (formData.phone && !/^\d{10,15}$/.test(formData.phone.replace(/\D/g, ''))) {
        errors.phone = 'Please enter a valid phone number';
      }
    }
    
    // Step 2 - Location
    if (step === 2) {
      if (!locationSelected && (!formData.homeLatitude || !formData.homeLongitude)) {
        errors.location = 'Please select your home location on the map';
      }
    }
    
    return errors;
  };
  
  // Submit the form
  const handleSubmit = async (e) => {
    e.preventDefault();
    
    // Reset error state
    setError('');
    
    // Validate all steps
    const allErrors = {
      ...validateStep(0),
      ...validateStep(1),
      ...validateStep(2)
    };
    
    if (Object.keys(allErrors).length > 0) {
      setValidationErrors(allErrors);
      
      // Find which step has errors and go to it
      if (Object.keys(validateStep(0)).length > 0) {
        setActiveStep(0);
      } else if (Object.keys(validateStep(1)).length > 0) {
        setActiveStep(1);
      } else if (Object.keys(validateStep(2)).length > 0) {
        setActiveStep(2);
      }
      
      return;
    }
    
    setIsLoading(true);
    
    try {
      // Convert tenant_type to type_id for API
      // 1 = mahasiswa, 2 = non_mahasiswa
      const type_id = getTenantTypeId(formData.tenant_type);
      
      // Prepare the data for API
      const registrationData = {
        name: formData.name,
        email: formData.email,
        password: formData.password,
        gender: formData.gender,
        phone: formData.phone || '',
        address: formData.address || '',
        homeLatitude: formData.homeLatitude !== null ? 
          parseFloat(formData.homeLatitude) : null,
        homeLongitude: formData.homeLongitude !== null ? 
          parseFloat(formData.homeLongitude) : null,
        nim: formData.nim || '',
        tenant_type: formData.tenant_type,
        type_id: type_id
      };
      
      // Debugging logs
      console.log("Form data before submission:", {
        lat: formData.homeLatitude,
        lng: formData.homeLongitude
      });
      console.log("Registration data being sent:", registrationData);
      
      // Call the register function from auth context
      const response = await register(registrationData);
      
      // Show success message
      toast({
        title: 'Account created!',
        description: 'Please check your email to complete verification.',
        status: 'success',
        duration: 5000,
        isClosable: true,
      });
      
      // Redirect to verify email page instead of verification-prompt
      navigate('/tenant/verify-email', { 
        state: { email: formData.email } 
      });
    } catch (err) {
      console.error('Registration error:', err);
      setError(err.message || 'Failed to register. Please try again.');
      setActiveStep(0); // Go back to first step if there's an error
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
            
            <Stepper colorScheme="brand" index={activeStep} mb={6}>
              {steps.map((step, index) => (
                <Step key={index}>
                  <StepIndicator>
                    <StepStatus
                      complete={<StepIcon />}
                      incomplete={<StepNumber />}
                      active={<StepNumber />}
                    />
                  </StepIndicator>

                  <Box flexShrink='0'>
                    <StepTitle>{step.title}</StepTitle>
                    <StepDescription>{step.description}</StepDescription>
                  </Box>

                  {index < steps.length - 1 && <StepSeparator />}
                </Step>
              ))}
            </Stepper>
            
            {/* Display form error if any */}
            {error && (
              <Alert status="error" borderRadius="md">
                <AlertIcon />
                {error}
              </Alert>
            )}
            
            <form onSubmit={handleSubmit}>
              {/* Step 0 - Account Info */}
              {activeStep === 0 && (
                <VStack spacing="4" align="flex-start">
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
                  
                  <Tabs isFitted variant="enclosed" width="full" colorScheme="brand">
                    <TabList mb="1em">
                      <Tab 
                        _selected={{ bg: 'brand.50', color: 'brand.600' }}
                        onClick={() => setFormData(prev => ({ ...prev, tenant_type: 'mahasiswa' }))
                      }>
                        <Icon as={FaGraduationCap} mr={2} />
                        Student
                      </Tab>
                      <Tab 
                        _selected={{ bg: 'brand.50', color: 'brand.600' }}
                        onClick={() => setFormData(prev => ({ ...prev, tenant_type: 'non_mahasiswa', nim: '' }))
                      }>
                        <Icon as={FaUserTie} mr={2} />
                        Non-Student
                      </Tab>
                    </TabList>
                    <TabPanels>
                      <TabPanel px={0}>
                        <Alert status="info" borderRadius="md">
                          <AlertIcon />
                          Student accounts require a valid student ID (NIM) and can access student-specific rooms.
                        </Alert>
                      </TabPanel>
                      <TabPanel px={0}>
                        <Alert status="info" borderRadius="md">
                          <AlertIcon />
                          Non-student accounts can book general and VIP rooms but not student-specific accommodations.
                        </Alert>
                      </TabPanel>
                    </TabPanels>
                  </Tabs>
                </VStack>
              )}
              
              {/* Step 1 - Personal Details */}
              {activeStep === 1 && (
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
                    
                    {formData.tenant_type === 'mahasiswa' && (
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
                </VStack>
              )}
              
              {/* Step 2 - Location */}
              {activeStep === 2 && (
                <VStack spacing="4" align="flex-start">
                  <FormControl isRequired isInvalid={!!validationErrors.location}>
                    <FormLabel>
                      Your Home Location
                      <Tooltip label="Used to calculate distance to campus for room assignment priority">
                        <InfoIcon ml={1} color="gray.400" />
                      </Tooltip>
                    </FormLabel>
                    <LocationPicker 
                      value={{
                        lat: formData.homeLatitude || 0,
                        lng: formData.homeLongitude || 0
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
                </VStack>
              )}
              
              <Flex mt={8} justify="space-between">
                {activeStep > 0 && (
                  <Button onClick={handlePrevStep} variant="outline">
                    Previous
                  </Button>
                )}
                <Box flex="1" />
                {activeStep < steps.length - 1 ? (
                  <Button colorScheme="brand" onClick={handleNextStep}>
                    Next
                  </Button>
                ) : (
                  <Button
                    type="submit"
                    colorScheme="brand"
                    isLoading={isLoading}
                    loadingText="Creating account..."
                  >
                    Create Account
                  </Button>
                )}
              </Flex>
            </form>
            <Divider my={2} />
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
