import React from 'react';
import { 
  Box, 
  Flex, 
  Text, 
  HStack, 
  Button, 
  Menu, 
  MenuButton, 
  MenuList, 
  MenuItem, 
  Avatar,
  useColorModeValue 
} from '@chakra-ui/react';
import { Link as RouterLink, useNavigate } from 'react-router-dom';
import { ChevronDownIcon } from '@chakra-ui/icons';
import { useTenantAuth } from '../../utils/tenantAuthContext';

const TenantNavbar = () => {
  const { isAuthenticated, currentTenant, logout } = useTenantAuth();
  const navigate = useNavigate();
  
  const handleLogout = () => {
    logout();
    navigate('/tenant/login');
  };
  
  const bg = useColorModeValue('white', 'gray.800');
  
  return (
    <Box bg={bg} px={4} boxShadow="sm" position="sticky" top={0} zIndex={100}>
      <Flex h={16} alignItems="center" justifyContent="space-between">
        <HStack spacing={8} alignItems="center">
          <Text
            as={RouterLink}
            to="/tenant"
            fontWeight="bold"
            fontSize="xl"
            bgGradient="linear(to-r, orange.400, orange.600)"
            bgClip="text"
          >
            RUSUNAWA TENANT PORTAL
          </Text>
        </HStack>
        
        <Flex alignItems="center">
          {isAuthenticated ? (
            <Menu>
              <MenuButton
                as={Button}
                variant="ghost"
                rightIcon={<ChevronDownIcon />}
                padding="2"
              >
                <HStack>
                  <Avatar size="sm" name={currentTenant?.name || 'Tenant'} />
                  <Text display={{ base: 'none', md: 'block' }}>
                    {currentTenant?.name || 'Tenant'}
                  </Text>
                </HStack>
              </MenuButton>
              <MenuList>
                <MenuItem as={RouterLink} to="/tenant/profile">Profile</MenuItem>
                <MenuItem as={RouterLink} to="/tenant/documents">My Documents</MenuItem>
                <MenuItem onClick={handleLogout}>Logout</MenuItem>
              </MenuList>
            </Menu>
          ) : (
            <HStack spacing={2}>
              <Button as={RouterLink} to="/tenant/login" variant="ghost">Login</Button>
              <Button 
                as={RouterLink} 
                to="/tenant/register" 
                colorScheme="orange"
              >
                Register
              </Button>
            </HStack>
          )}
        </Flex>
      </Flex>
    </Box>
  );
};

export default TenantNavbar;
