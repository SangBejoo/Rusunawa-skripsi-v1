import React, { useState, useEffect } from 'react';
import {
  Box,
  Button,
  Container,
  Divider,
  Flex,
  FormControl,
  FormLabel,
  Heading,
  Input,
  Stack,
  Text,
  Avatar,
  useColorModeValue,
  FormErrorMessage,
  useToast,
  InputGroup,
  InputRightElement,
  Card,
  CardBody,
  CardHeader,
} from '@chakra-ui/react';
import { ViewIcon, ViewOffIcon } from '@chakra-ui/icons';
import { useAuth } from '../utils/authContext';
import userService from '../services/userService';

const Profile = () => {
  const { currentUser, login } = useAuth();
  const [userData, setUserData] = useState({
    name: '',
    email: '',
  });
  const [passwordData, setPasswordData] = useState({
    currentPassword: '',
    newPassword: '',
    confirmPassword: '',
  });
  const [showPassword, setShowPassword] = useState(false);
  const [loading, setLoading] = useState(false);
  const [passwordLoading, setPasswordLoading] = useState(false);
  const [errors, setErrors] = useState({});
  const [passwordErrors, setPasswordErrors] = useState({});
  const toast = useToast();
  
  useEffect(() => {
    if (currentUser) {
      setUserData({
        name: currentUser.name || '',
        email: currentUser.email || '',
      });
    }
  }, [currentUser]);
  
  const validateProfileForm = () => {
    const newErrors = {};
    let isValid = true;
    
    if (!userData.name.trim()) {
      newErrors.name = 'Name is required';
      isValid = false;
    }
    
    if (!userData.email.trim()) {
      newErrors.email = 'Email is required';
      isValid = false;
    } else if (!/\S+@\S+\.\S+/.test(userData.email)) {
      newErrors.email = 'Email is invalid';
      isValid = false;
    }
    
    setErrors(newErrors);
    return isValid;
  };
  
  const validatePasswordForm = () => {
    const newErrors = {};
    let isValid = true;
    
    if (!passwordData.currentPassword) {
      newErrors.currentPassword = 'Current password is required';
      isValid = false;
    }
    
    if (!passwordData.newPassword) {
      newErrors.newPassword = 'New password is required';
      isValid = false;
    } else if (passwordData.newPassword.length < 6) {
      newErrors.newPassword = 'Password must be at least 6 characters';
      isValid = false;
    }
    
    if (passwordData.newPassword !== passwordData.confirmPassword) {
      newErrors.confirmPassword = 'Passwords do not match';
      isValid = false;
    }
    
    setPasswordErrors(newErrors);
    return isValid;
  };
  
  const handleProfileUpdate = async (e) => {
    e.preventDefault();
    
    if (!validateProfileForm()) return;
    
    setLoading(true);
    try {
      const response = await userService.updateUser(currentUser.id, {
        name: userData.name,
        email: userData.email,
      });
      
      toast({
        title: "Profile Updated",
        description: "Your profile has been updated successfully",
        status: "success",
        duration: 5000,
        isClosable: true,
      });
      
      // Update the user in local storage and context
      const updatedUser = {...currentUser, ...response.user};
      login(updatedUser, localStorage.getItem('token'));
      
    } catch (err) {
      toast({
        title: "Update Failed",
        description: err.message || "Failed to update profile",
        status: "error",
        duration: 5000,
        isClosable: true,
      });
    } finally {
      setLoading(false);
    }
  };
  
  const handlePasswordChange = async (e) => {
    e.preventDefault();
    
    if (!validatePasswordForm()) return;
    
    setPasswordLoading(true);
    try {
      // Implement password change API call
      const response = await userService.updateUser(currentUser.id, {
        password: passwordData.newPassword,
        current_password: passwordData.currentPassword,
      });
      
      toast({
        title: "Password Updated",
        description: "Your password has been changed successfully",
        status: "success",
        duration: 5000,
        isClosable: true,
      });
      
      // Reset password fields
      setPasswordData({
        currentPassword: '',
        newPassword: '',
        confirmPassword: '',
      });
      
    } catch (err) {
      toast({
        title: "Password Change Failed",
        description: err.message || "Failed to change password",
        status: "error",
        duration: 5000,
        isClosable: true,
      });
    } finally {
      setPasswordLoading(false);
    }
  };
  
  const profileBg = useColorModeValue('white', 'gray.700');
  
  return (
    <Container maxW="container.md">
      <Box mb={8}>
        <Heading size="lg">My Profile</Heading>
        <Text color="gray.500">Manage your personal information</Text>
      </Box>
      
      <Flex 
        direction={{ base: 'column', md: 'row' }}
        justify="center"
        align="center"
        mb={8}
      >
        <Avatar 
          size="xl"
          name={currentUser?.name || "User"}
          mr={{ base: 0, md: 8 }}
          mb={{ base: 4, md: 0 }}
        />
        <Box>
          <Heading size="md">{currentUser?.name || "User"}</Heading>
          <Text>{currentUser?.email || "user@example.com"}</Text>
        </Box>
      </Flex>
      
      <Stack spacing={6}>
        <Card>
          <CardHeader>
            <Heading size="md">Profile Information</Heading>
          </CardHeader>
          <CardBody>
            <form onSubmit={handleProfileUpdate}>
              <Stack spacing={4}>
                <FormControl isInvalid={!!errors.name}>
                  <FormLabel>Full Name</FormLabel>
                  <Input
                    value={userData.name}
                    onChange={(e) => setUserData({...userData, name: e.target.value})}
                    placeholder="Enter your full name"
                  />
                  <FormErrorMessage>{errors.name}</FormErrorMessage>
                </FormControl>
                
                <FormControl isInvalid={!!errors.email}>
                  <FormLabel>Email</FormLabel>
                  <Input
                    type="email"
                    value={userData.email}
                    onChange={(e) => setUserData({...userData, email: e.target.value})}
                    placeholder="Enter your email"
                  />
                  <FormErrorMessage>{errors.email}</FormErrorMessage>
                </FormControl>
                
                <Button
                  type="submit"
                  colorScheme="blue"
                  isLoading={loading}
                  loadingText="Updating..."
                >
                  Update Profile
                </Button>
              </Stack>
            </form>
          </CardBody>
        </Card>
        
        <Card>
          <CardHeader>
            <Heading size="md">Change Password</Heading>
          </CardHeader>
          <CardBody>
            <form onSubmit={handlePasswordChange}>
              <Stack spacing={4}>
                <FormControl isInvalid={!!passwordErrors.currentPassword}>
                  <FormLabel>Current Password</FormLabel>
                  <Input
                    type="password"
                    value={passwordData.currentPassword}
                    onChange={(e) => setPasswordData({...passwordData, currentPassword: e.target.value})}
                    placeholder="Enter current password"
                  />
                  <FormErrorMessage>{passwordErrors.currentPassword}</FormErrorMessage>
                </FormControl>
                
                <FormControl isInvalid={!!passwordErrors.newPassword}>
                  <FormLabel>New Password</FormLabel>
                  <InputGroup>
                    <Input
                      type={showPassword ? 'text' : 'password'}
                      value={passwordData.newPassword}
                      onChange={(e) => setPasswordData({...passwordData, newPassword: e.target.value})}
                      placeholder="Enter new password"
                    />
                    <InputRightElement width="3rem">
                      <Button
                        h="1.5rem"
                        size="sm"
                        onClick={() => setShowPassword(!showPassword)}
                        bg="transparent"
                      >
                        {showPassword ? <ViewOffIcon /> : <ViewIcon />}
                      </Button>
                    </InputRightElement>
                  </InputGroup>
                  <FormErrorMessage>{passwordErrors.newPassword}</FormErrorMessage>
                </FormControl>
                
                <FormControl isInvalid={!!passwordErrors.confirmPassword}>
                  <FormLabel>Confirm New Password</FormLabel>
                  <Input
                    type="password"
                    value={passwordData.confirmPassword}
                    onChange={(e) => setPasswordData({...passwordData, confirmPassword: e.target.value})}
                    placeholder="Confirm new password"
                  />
                  <FormErrorMessage>{passwordErrors.confirmPassword}</FormErrorMessage>
                </FormControl>
                
                <Button
                  type="submit"
                  colorScheme="blue"
                  isLoading={passwordLoading}
                  loadingText="Updating..."
                >
                  Change Password
                </Button>
              </Stack>
            </form>
          </CardBody>
        </Card>
      </Stack>
    </Container>
  );
};

export default Profile;
