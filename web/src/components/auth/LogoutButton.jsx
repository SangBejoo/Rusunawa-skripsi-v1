import React from 'react';
import { Button, useToast } from '@chakra-ui/react';
import { useNavigate } from 'react-router-dom';
import { useAuth } from '../../contexts/AuthContext';

const LogoutButton = ({ variant = "ghost", size = "md" }) => {
  const { logout, userType } = useAuth();
  const navigate = useNavigate();
  const toast = useToast();

  const handleLogout = () => {
    logout();
    
    // Redirect based on user type
    const loginPath = userType === 'tenant' ? '/tenant/login' : '/admin/login';
    
    toast({
      title: "Logged out successfully",
      status: "success",
      duration: 3000,
      isClosable: true,
    });
    
    navigate(loginPath);
  };

  return (
    <Button
      variant={variant}
      size={size}
      onClick={handleLogout}
    >
      Logout
    </Button>
  );
};

export default LogoutButton;
