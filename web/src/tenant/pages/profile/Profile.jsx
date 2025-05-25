import React, { useState } from 'react';
import {
  Box,
  Button,
  Container,
  Flex,
  Heading,
  Text,
  VStack,
  HStack,
  FormControl,
  FormLabel,
  Input,
  InputGroup,
  InputRightElement,
  IconButton,
  useColorModeValue,
  Avatar,
  Tabs,
  TabList,
  TabPanels,
  Tab,
  TabPanel,
  Divider,
  useToast,
  Alert,
  AlertIcon
} from '@chakra-ui/react';
import { ViewIcon, ViewOffIcon, EditIcon } from '@chakra-ui/icons';
import TenantLayout from '../../components/layout/TenantLayout';
import { useTenantAuth } from '../../context/tenantAuthContext';
import tenantAuthService from '../../services/tenantAuthService';

const Profile = () => {
  const { tenant } = useTenantAuth();
  const [isEditing, setIsEditing] = useState(false);
  const [isSubmitting, setIsSubmitting] = useState(false);
  const [formError, setFormError] = useState('');
  const [showPassword, setShowPassword] = useState(false);
  const toast = useToast();
  
  // Move all useColorModeValue calls to top level
  const bgColor = useColorModeValue('white', 'gray.700');
  
  const [formData, setFormData] = useState({
    name: tenant?.name || '',
    email: tenant?.email || '',
    phone: tenant?.phone || '',
    address: tenant?.address || '',
    password: '',
    confirmPassword: ''
  });
  
  const handleChange = (e) => {
    const { name, value } = e.target;
    setFormData({ ...formData, [name]: value });
  };
  
  const handleSubmit = async (e) => {
    e.preventDefault();
    
    // Basic validation
    if (formData.password && formData.password !== formData.confirmPassword) {
      setFormError('Passwords do not match');
      return;
    }
    
    setIsSubmitting(true);
    setFormError('');
    
    try {
      // Call API to update profile
      // Note: This is placeholder - implement actual API call
      // Example: await tenantService.updateProfile(tenant.id, formData);
      
      toast({
        title: 'Profile updated',
        description: 'Your profile has been successfully updated',
        status: 'success',
        duration: 5000,
        isClosable: true,
      });
      
      setIsEditing(false);
    } catch (error) {
      setFormError('Failed to update profile. Please try again.');
      console.error(error);
    } finally {
      setIsSubmitting(false);
    }
  };
  
  return (
    <TenantLayout>
      <Container maxW="container.lg" py={8}>
        <Heading as="h1" size="xl" mb={6}>My Profile</Heading>
        
        <Flex direction={{ base: 'column', md: 'row' }} gap={8}>
          {/* Left side - Profile info */}
          <Box flex="1">
            <Box bg={bgColor} p={6} borderRadius="md" boxShadow="sm">
              <Flex direction={{ base: 'column', sm: 'row' }} align="center" mb={6}>
                <Avatar
                  size="xl"
                  name={tenant?.name}
                  src=""
                  mr={{ base: 0, sm: 4 }}
                  mb={{ base: 4, sm: 0 }}
                />
                
                <VStack align={{ base: 'center', sm: 'start' }} spacing={1}>
                  <Heading as="h2" size="md">{tenant?.name}</Heading>
                  <Text>{tenant?.email}</Text>
                  <HStack spacing={2} mt={2}>
                    <Button
                      size="sm"
                      leftIcon={<EditIcon />}
                      colorScheme="brand"
                      variant="outline"
                      onClick={() => setIsEditing(!isEditing)}
                    >
                      {isEditing ? 'Cancel' : 'Edit Profile'}
                    </Button>
                  </HStack>
                </VStack>
              </Flex>
              
              <Divider mb={6} />
              
              {isEditing ? (
                // Edit Profile Form
                <form onSubmit={handleSubmit}>
                  {formError && (
                    <Alert status="error" mb={4} borderRadius="md">
                      <AlertIcon />
                      {formError}
                    </Alert>
                  )}
                  
                  <VStack spacing={4} align="start">
                    <FormControl>
                      <FormLabel>Full Name</FormLabel>
                      <Input
                        name="name"
                        value={formData.name}
                        onChange={handleChange}
                      />
                    </FormControl>
                    
                    <FormControl>
                      <FormLabel>Email Address</FormLabel>
                      <Input
                        name="email"
                        type="email"
                        value={formData.email}
                        onChange={handleChange}
                        isReadOnly // Email usually can't be changed
                      />
                    </FormControl>
                    
                    <FormControl>
                      <FormLabel>Phone Number</FormLabel>
                      <Input
                        name="phone"
                        value={formData.phone}
                        onChange={handleChange}
                      />
                    </FormControl>
                    
                    <FormControl>
                      <FormLabel>Address</FormLabel>
                      <Input
                        name="address"
                        value={formData.address}
                        onChange={handleChange}
                      />
                    </FormControl>
                    
                    <Heading as="h3" size="sm" mt={2}>Change Password</Heading>
                    <Text fontSize="sm" color="gray.500">Leave blank to keep your current password</Text>
                    
                    <FormControl>
                      <FormLabel>New Password</FormLabel>
                      <InputGroup>
                        <Input
                          name="password"
                          type={showPassword ? 'text' : 'password'}
                          value={formData.password}
                          onChange={handleChange}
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
                    
                    <FormControl>
                      <FormLabel>Confirm Password</FormLabel>
                      <Input
                        name="confirmPassword"
                        type="password"
                        value={formData.confirmPassword}
                        onChange={handleChange}
                      />
                    </FormControl>
                    
                    <HStack spacing={4} width="100%" pt={4}>
                      <Button
                        colorScheme="gray"
                        onClick={() => setIsEditing(false)}
                      >
                        Cancel
                      </Button>
                      <Button
                        type="submit"
                        colorScheme="brand"
                        isLoading={isSubmitting}
                      >
                        Save Changes
                      </Button>
                    </HStack>
                  </VStack>
                </form>
              ) : (
                // Display Profile Information
                <VStack spacing={4} align="stretch">
                  <Box>
                    <Text fontWeight="bold" fontSize="sm" color="gray.500">Full Name</Text>
                    <Text>{tenant?.name}</Text>
                  </Box>
                  
                  <Box>
                    <Text fontWeight="bold" fontSize="sm" color="gray.500">Email Address</Text>
                    <Text>{tenant?.email}</Text>
                  </Box>
                  
                  <Box>
                    <Text fontWeight="bold" fontSize="sm" color="gray.500">Phone Number</Text>
                    <Text>{tenant?.phone || 'Not provided'}</Text>
                  </Box>
                  
                  <Box>
                    <Text fontWeight="bold" fontSize="sm" color="gray.500">Address</Text>
                    <Text>{tenant?.address || 'Not provided'}</Text>
                  </Box>
                  
                  <Box>
                    <Text fontWeight="bold" fontSize="sm" color="gray.500">Tenant Type</Text>
                    <Text>{tenant?.tenant_type === 'mahasiswa_putri' ? 'Female Student' : 
                           tenant?.tenant_type === 'mahasiswa_putra' ? 'Male Student' : 
                           'Non-Student'}</Text>
                  </Box>
                  
                  {tenant?.nim && (
                    <Box>
                      <Text fontWeight="bold" fontSize="sm" color="gray.500">Student ID (NIM)</Text>
                      <Text>{tenant.nim}</Text>
                    </Box>
                  )}
                </VStack>
              )}
            </Box>
          </Box>
        </Flex>
      </Container>
    </TenantLayout>
  );
};

export default Profile;
