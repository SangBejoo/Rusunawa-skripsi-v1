import React, { useState } from 'react';
import {
  Box,
  Button,
  Divider,
  Flex,
  FormControl,
  FormLabel,
  Heading,
  Input,
  Switch,
  Text,
  useToast,
  VStack,
  HStack,
  Tabs,
  TabList,
  TabPanels,
  Tab,
  TabPanel,
  Card,
  CardBody,
  FormErrorMessage,
  Select,
} from '@chakra-ui/react';
import AdminLayout from '../../components/layout/AdminLayout';
import { useAuth } from '../../context/authContext';

const Settings = () => {
  const toast = useToast();
  const { currentUser } = useAuth();
  
  // Profile settings
  const [profileData, setProfileData] = useState({
    name: currentUser?.name || 'Admin User',
    email: currentUser?.email || 'admin@example.com',
    phone: currentUser?.phone || '',
  });
  
  // Password change
  const [passwordData, setPasswordData] = useState({
    currentPassword: '',
    newPassword: '',
    confirmPassword: '',
  });
  
  // Email settings
  const [emailSettings, setEmailSettings] = useState({
    sendBookingConfirmations: true,
    sendPaymentReminders: true,
    sendMarketingEmails: false,
  });
  
  // System settings
  const [systemSettings, setSystemSettings] = useState({
    maintenanceMode: false,
    autoApproveBookings: false,
    defaultPaymentDueDays: 7,
  });
  
  // Password errors
  const [passwordErrors, setPasswordErrors] = useState({});
  
  // Saving state
  const [savingProfile, setSavingProfile] = useState(false);
  const [savingPassword, setSavingPassword] = useState(false);
  const [savingEmail, setSavingEmail] = useState(false);
  const [savingSystem, setSavingSystem] = useState(false);
  
  // Handle profile update
  const handleProfileUpdate = (e) => {
    e.preventDefault();
    setSavingProfile(true);
    
    // Simulate API call
    setTimeout(() => {
      setSavingProfile(false);
      toast({
        title: 'Profile updated',
        description: 'Your profile information has been updated',
        status: 'success',
        duration: 3000,
        isClosable: true,
      });
    }, 1000);
  };
  
  // Handle password change
  const handlePasswordChange = (e) => {
    e.preventDefault();
    
    // Validate password
    const errors = {};
    if (!passwordData.currentPassword) {
      errors.currentPassword = 'Current password is required';
    }
    
    if (!passwordData.newPassword) {
      errors.newPassword = 'New password is required';
    } else if (passwordData.newPassword.length < 8) {
      errors.newPassword = 'Password must be at least 8 characters';
    }
    
    if (passwordData.newPassword !== passwordData.confirmPassword) {
      errors.confirmPassword = 'Passwords do not match';
    }
    
    if (Object.keys(errors).length > 0) {
      setPasswordErrors(errors);
      return;
    }
    
    setSavingPassword(true);
    
    // Simulate API call
    setTimeout(() => {
      setSavingPassword(false);
      setPasswordData({
        currentPassword: '',
        newPassword: '',
        confirmPassword: '',
      });
      setPasswordErrors({});
      toast({
        title: 'Password updated',
        description: 'Your password has been changed successfully',
        status: 'success',
        duration: 3000,
        isClosable: true,
      });
    }, 1000);
  };
  
  // Handle email settings update
  const handleEmailSettingsUpdate = (e) => {
    e.preventDefault();
    setSavingEmail(true);
    
    // Simulate API call
    setTimeout(() => {
      setSavingEmail(false);
      toast({
        title: 'Email settings updated',
        description: 'Your email notification preferences have been updated',
        status: 'success',
        duration: 3000,
        isClosable: true,
      });
    }, 1000);
  };
  
  // Handle system settings update
  const handleSystemSettingsUpdate = (e) => {
    e.preventDefault();
    setSavingSystem(true);
    
    // Simulate API call
    setTimeout(() => {
      setSavingSystem(false);
      toast({
        title: 'System settings updated',
        description: 'System settings have been updated successfully',
        status: 'success',
        duration: 3000,
        isClosable: true,
      });
    }, 1000);
  };
  
  return (
    <AdminLayout>
      <Box>
        <Heading mb={6} size="lg">Settings</Heading>
        
        <Tabs variant="enclosed" colorScheme="brand">
          <TabList>
            <Tab>Profile</Tab>
            <Tab>Security</Tab>
            <Tab>Notifications</Tab>
            <Tab>System</Tab>
          </TabList>
          
          <TabPanels>
            {/* Profile Settings */}
            <TabPanel>
              <Card shadow="sm">
                <CardBody>
                  <Heading size="md" mb={4}>Profile Information</Heading>
                  <Divider mb={6} />
                  
                  <form onSubmit={handleProfileUpdate}>
                    <VStack spacing={4} align="flex-start">
                      <FormControl>
                        <FormLabel>Name</FormLabel>
                        <Input
                          value={profileData.name}
                          onChange={(e) => setProfileData({...profileData, name: e.target.value})}
                        />
                      </FormControl>
                      
                      <FormControl>
                        <FormLabel>Email</FormLabel>
                        <Input
                          type="email"
                          value={profileData.email}
                          onChange={(e) => setProfileData({...profileData, email: e.target.value})}
                        />
                      </FormControl>
                      
                      <FormControl>
                        <FormLabel>Phone</FormLabel>
                        <Input
                          value={profileData.phone}
                          onChange={(e) => setProfileData({...profileData, phone: e.target.value})}
                        />
                      </FormControl>
                      
                      <Button 
                        type="submit" 
                        colorScheme="brand" 
                        alignSelf="flex-end"
                        isLoading={savingProfile}
                      >
                        Save Changes
                      </Button>
                    </VStack>
                  </form>
                </CardBody>
              </Card>
            </TabPanel>
            
            {/* Security Settings */}
            <TabPanel>
              <Card shadow="sm">
                <CardBody>
                  <Heading size="md" mb={4}>Change Password</Heading>
                  <Divider mb={6} />
                  
                  <form onSubmit={handlePasswordChange}>
                    <VStack spacing={4} align="flex-start">
                      <FormControl isInvalid={!!passwordErrors.currentPassword}>
                        <FormLabel>Current Password</FormLabel>
                        <Input
                          type="password"
                          value={passwordData.currentPassword}
                          onChange={(e) => setPasswordData({...passwordData, currentPassword: e.target.value})}
                        />
                        <FormErrorMessage>{passwordErrors.currentPassword}</FormErrorMessage>
                      </FormControl>
                      
                      <FormControl isInvalid={!!passwordErrors.newPassword}>
                        <FormLabel>New Password</FormLabel>
                        <Input
                          type="password"
                          value={passwordData.newPassword}
                          onChange={(e) => setPasswordData({...passwordData, newPassword: e.target.value})}
                        />
                        <FormErrorMessage>{passwordErrors.newPassword}</FormErrorMessage>
                      </FormControl>
                      
                      <FormControl isInvalid={!!passwordErrors.confirmPassword}>
                        <FormLabel>Confirm New Password</FormLabel>
                        <Input
                          type="password"
                          value={passwordData.confirmPassword}
                          onChange={(e) => setPasswordData({...passwordData, confirmPassword: e.target.value})}
                        />
                        <FormErrorMessage>{passwordErrors.confirmPassword}</FormErrorMessage>
                      </FormControl>
                      
                      <Button 
                        type="submit" 
                        colorScheme="brand" 
                        alignSelf="flex-end"
                        isLoading={savingPassword}
                      >
                        Update Password
                      </Button>
                    </VStack>
                  </form>
                </CardBody>
              </Card>
            </TabPanel>
            
            {/* Notification Settings */}
            <TabPanel>
              <Card shadow="sm">
                <CardBody>
                  <Heading size="md" mb={4}>Email Notifications</Heading>
                  <Divider mb={6} />
                  
                  <form onSubmit={handleEmailSettingsUpdate}>
                    <VStack spacing={6} align="flex-start">
                      <FormControl display="flex" alignItems="center">
                        <FormLabel mb="0" flex="1">
                          Send booking confirmation emails
                        </FormLabel>
                        <Switch
                          colorScheme="brand"
                          isChecked={emailSettings.sendBookingConfirmations}
                          onChange={(e) => setEmailSettings({
                            ...emailSettings, 
                            sendBookingConfirmations: e.target.checked
                          })}
                        />
                      </FormControl>
                      
                      <FormControl display="flex" alignItems="center">
                        <FormLabel mb="0" flex="1">
                          Send payment reminder emails
                        </FormLabel>
                        <Switch
                          colorScheme="brand"
                          isChecked={emailSettings.sendPaymentReminders}
                          onChange={(e) => setEmailSettings({
                            ...emailSettings, 
                            sendPaymentReminders: e.target.checked
                          })}
                        />
                      </FormControl>
                      
                      <FormControl display="flex" alignItems="center">
                        <FormLabel mb="0" flex="1">
                          Send promotional emails
                        </FormLabel>
                        <Switch
                          colorScheme="brand"
                          isChecked={emailSettings.sendMarketingEmails}
                          onChange={(e) => setEmailSettings({
                            ...emailSettings, 
                            sendMarketingEmails: e.target.checked
                          })}
                        />
                      </FormControl>
                      
                      <Button 
                        type="submit" 
                        colorScheme="brand" 
                        alignSelf="flex-end"
                        isLoading={savingEmail}
                      >
                        Save Preferences
                      </Button>
                    </VStack>
                  </form>
                </CardBody>
              </Card>
            </TabPanel>
            
            {/* System Settings */}
            <TabPanel>
              <Card shadow="sm">
                <CardBody>
                  <Heading size="md" mb={4}>System Settings</Heading>
                  <Divider mb={6} />
                  
                  <form onSubmit={handleSystemSettingsUpdate}>
                    <VStack spacing={6} align="flex-start">
                      <FormControl display="flex" alignItems="center">
                        <FormLabel mb="0" flex="1">
                          Maintenance Mode
                          <Text fontSize="sm" color="gray.500" mt={1}>
                            Enable this to show maintenance page to all users
                          </Text>
                        </FormLabel>
                        <Switch
                          colorScheme="red"
                          isChecked={systemSettings.maintenanceMode}
                          onChange={(e) => setSystemSettings({
                            ...systemSettings, 
                            maintenanceMode: e.target.checked
                          })}
                        />
                      </FormControl>
                      
                      <FormControl display="flex" alignItems="center">
                        <FormLabel mb="0" flex="1">
                          Auto-approve Bookings
                          <Text fontSize="sm" color="gray.500" mt={1}>
                            Automatically approve new booking requests
                          </Text>
                        </FormLabel>
                        <Switch
                          colorScheme="brand"
                          isChecked={systemSettings.autoApproveBookings}
                          onChange={(e) => setSystemSettings({
                            ...systemSettings, 
                            autoApproveBookings: e.target.checked
                          })}
                        />
                      </FormControl>
                      
                      <FormControl>
                        <FormLabel>Default Payment Due Days</FormLabel>
                        <Select
                          value={systemSettings.defaultPaymentDueDays}
                          onChange={(e) => setSystemSettings({
                            ...systemSettings,
                            defaultPaymentDueDays: parseInt(e.target.value)
                          })}
                        >
                          <option value={3}>3 days</option>
                          <option value={5}>5 days</option>
                          <option value={7}>7 days</option>
                          <option value={10}>10 days</option>
                          <option value={14}>14 days</option>
                        </Select>
                        <Text fontSize="sm" color="gray.500" mt={1}>
                          Default number of days until payment is due after booking
                        </Text>
                      </FormControl>
                      
                      <Button 
                        type="submit" 
                        colorScheme="brand" 
                        alignSelf="flex-end"
                        isLoading={savingSystem}
                      >
                        Save System Settings
                      </Button>
                    </VStack>
                  </form>
                </CardBody>
              </Card>
            </TabPanel>
          </TabPanels>
        </Tabs>
      </Box>
    </AdminLayout>
  );
};

export default Settings;
