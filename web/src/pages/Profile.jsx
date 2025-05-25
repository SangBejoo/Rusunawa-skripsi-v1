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
  useColorModeValue,
  Avatar,
  FormErrorMessage,
  useToast,
  Card,
  CardBody,
  Divider,
  Text
} from '@chakra-ui/react';
import { useAuth } from '../utils/authContext';

const Profile = () => {
  const { user } = useAuth();
  const [formData, setFormData] = useState({
    name: user?.name || '',
    email: user?.email || '',
    currentPassword: '',
    newPassword: '',
    confirmPassword: ''
  });
  const [errors, setErrors] = useState({});
  const [isUpdating, setIsUpdating] = useState(false);
  
  const toast = useToast();
  const cardBg = useColorModeValue('white', 'gray.700');
  
  const handleChange = (e) => {
    const { name, value } = e.target;
    setFormData(prev => ({
      ...prev,
      [name]: value
    }));
    
    // Clear error when typing
    if (errors[name]) {
      setErrors(prev => ({
        ...prev,
        [name]: ''
      }));
    }
  };
  
  const validateForm = () => {
    const newErrors = {};
    
    // Only validate password fields if user is trying to change password
    if (formData.currentPassword || formData.newPassword || formData.confirmPassword) {
      if (!formData.currentPassword) {
        newErrors.currentPassword = 'Current password is required to change password';
      }
      
      if (!formData.newPassword) {
        newErrors.newPassword = 'New password is required';
      } else if (formData.newPassword.length < 8) {
        newErrors.newPassword = 'Password must be at least 8 characters';
      }
      
      if (formData.newPassword !== formData.confirmPassword) {
        newErrors.confirmPassword = 'Passwords do not match';
      }
    }
    
    setErrors(newErrors);
    return Object.keys(newErrors).length === 0;
  };
  
  const handleSubmit = async (e) => {
    e.preventDefault();
    
    if (!validateForm()) {
      return;
    }
    
    setIsUpdating(true);
    
    // This would be a real API call in production
    try {
      // Simulating API call
      await new Promise(resolve => setTimeout(resolve, 1000));
      
      toast({
        title: 'Profile updated',
        description: 'Your profile has been updated successfully',
        status: 'success',
        duration: 5000,
        isClosable: true
      });
      
      // Reset password fields after successful update
      setFormData(prev => ({
        ...prev,
        currentPassword: '',
        newPassword: '',
        confirmPassword: ''
      }));
      
    } catch (error) {
      toast({
        title: 'Update failed',
        description: error.message || 'There was an error updating your profile',
        status: 'error',
        duration: 5000,
        isClosable: true
      });
    } finally {
      setIsUpdating(false);
    }
  };

  return (
    <Box p={4}>
      <Heading size="lg" mb={6}>My Profile</Heading>
      
      <Flex direction={{ base: 'column', md: 'row' }} gap={6}>
        <Card bg={cardBg} shadow="md" flex="1" maxW={{ md: '350px' }}>
          <CardBody>
            <Flex direction="column" alignItems="center" pb={4}>
              <Avatar 
                size="2xl" 
                name={user?.name} 
                mb={4}
                bg="brand.500"
              />
              <Heading size="md">{user?.name}</Heading>
              <Text color="gray.500">{user?.role}</Text>
            </Flex>
            <Divider my={4} />
            <Stack spacing={3}>
              <Text><strong>Email:</strong> {user?.email}</Text>
              <Text><strong>Member Since:</strong> {new Date(user?.created_at).toLocaleDateString()}</Text>
            </Stack>
          </CardBody>
        </Card>
        
        <Card bg={cardBg} shadow="md" flex="2">
          <CardBody>
            <Heading size="md" mb={6}>Edit Profile</Heading>
            <form onSubmit={handleSubmit}>
              <Stack spacing={4}>
                <FormControl id="name">
                  <FormLabel>Name</FormLabel>
                  <Input
                    name="name"
                    value={formData.name}
                    onChange={handleChange}
                  />
                </FormControl>
                
                <FormControl id="email">
                  <FormLabel>Email address</FormLabel>
                  <Input
                    name="email"
                    type="email"
                    value={formData.email}
                    onChange={handleChange}
                    isReadOnly
                  />
                </FormControl>
                
                <Divider my={4} />
                <Heading size="sm" mb={2}>Change Password</Heading>
                
                <FormControl id="currentPassword" isInvalid={!!errors.currentPassword}>
                  <FormLabel>Current Password</FormLabel>
                  <Input
                    name="currentPassword"
                    type="password"
                    value={formData.currentPassword}
                    onChange={handleChange}
                  />
                  <FormErrorMessage>{errors.currentPassword}</FormErrorMessage>
                </FormControl>
                
                <FormControl id="newPassword" isInvalid={!!errors.newPassword}>
                  <FormLabel>New Password</FormLabel>
                  <Input
                    name="newPassword"
                    type="password"
                    value={formData.newPassword}
                    onChange={handleChange}
                  />
                  <FormErrorMessage>{errors.newPassword}</FormErrorMessage>
                </FormControl>
                
                <FormControl id="confirmPassword" isInvalid={!!errors.confirmPassword}>
                  <FormLabel>Confirm New Password</FormLabel>
                  <Input
                    name="confirmPassword"
                    type="password"
                    value={formData.confirmPassword}
                    onChange={handleChange}
                  />
                  <FormErrorMessage>{errors.confirmPassword}</FormErrorMessage>
                </FormControl>
                
                <Button
                  mt={4}
                  colorScheme="brand"
                  isLoading={isUpdating}
                  type="submit"
                >
                  Update Profile
                </Button>
              </Stack>
            </form>
          </CardBody>
        </Card>
      </Flex>
    </Box>
  );
};

export default Profile;
