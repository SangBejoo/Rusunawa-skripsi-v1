import React from 'react';
import { 
  Box, 
  Flex, 
  VStack, 
  Icon, 
  Link,
  useColorModeValue 
} from '@chakra-ui/react';
import { Link as RouterLink, useLocation } from 'react-router-dom';
import { FiHome, FiUser, FiFileText, FiClipboard, FiBell } from 'react-icons/fi';

const SidebarItem = ({ icon, children, to, active }) => {
  const activeBg = useColorModeValue('orange.100', 'orange.900');
  const activeColor = useColorModeValue('orange.700', 'orange.200');
  const hoverBg = useColorModeValue('gray.100', 'gray.700');
  
  return (
    <Link
      as={RouterLink}
      to={to}
      style={{ textDecoration: 'none' }}
      _focus={{ boxShadow: 'none' }}
      width="100%"
    >
      <Flex
        align="center"
        p="4"
        mx="4"
        borderRadius="lg"
        role="group"
        cursor="pointer"
        bg={active ? activeBg : 'transparent'}
        color={active ? activeColor : 'inherit'}
        _hover={{
          bg: active ? activeBg : hoverBg,
        }}
      >
        {icon && (
          <Icon
            mr="4"
            fontSize="16"
            as={icon}
          />
        )}
        {children}
      </Flex>
    </Link>
  );
};

const TenantSidebar = () => {
  const location = useLocation();
  const bg = useColorModeValue('white', 'gray.800');
  const borderColor = useColorModeValue('gray.200', 'gray.700');
  
  const menuItems = [
    { name: 'Dashboard', icon: FiHome, path: '/tenant/dashboard' },
    { name: 'My Profile', icon: FiUser, path: '/tenant/profile' },
    { name: 'My Documents', icon: FiFileText, path: '/tenant/documents' },
    { name: 'Upload Document', icon: FiClipboard, path: '/tenant/upload' },
    { name: 'Notifications', icon: FiBell, path: '/tenant/notifications' }
  ];
  
  return (
    <Box
      bg={bg}
      borderRight="1px"
      borderRightColor={borderColor}
      w={{ base: 'full', md: '250px' }}
      pos="fixed"
      h="calc(100vh - 60px)"
      display={{ base: 'none', md: 'block' }}
    >
      <VStack align="stretch" spacing={1} mt={5}>
        {menuItems.map((item) => (
          <SidebarItem 
            key={item.name}
            icon={item.icon}
            to={item.path}
            active={location.pathname === item.path}
          >
            {item.name}
          </SidebarItem>
        ))}
      </VStack>
    </Box>
  );
};

export default TenantSidebar;
