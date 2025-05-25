import React from 'react';
import { Button, useToast } from '@chakra-ui/react';
import { performLogout, isTenantContext } from '../../utils/auth';

const LogoutButton = ({ variant = "ghost", size = "md", label = "Logout", ...props }) => {
  const toast = useToast();

  const handleLogout = () => {
    // Get current context before logout
    const isTenant = isTenantContext(); 
    
    // Perform logout
    performLogout();
    
    // Show toast message
    toast({
      title: "Logged out successfully",
      description: `Redirecting to ${isTenant ? 'tenant' : 'admin'} login...`,
      status: "success",
      duration: 2000,
      isClosable: true,
    });
  };

  return (
    <Button
      variant={variant}
      size={size}
      onClick={handleLogout}
      {...props}
    >
      {label}
    </Button>
  );
};

export default LogoutButton;
