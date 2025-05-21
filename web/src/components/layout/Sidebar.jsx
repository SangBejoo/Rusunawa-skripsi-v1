import React from 'react';
import { 
  Box, 
  Flex, 
  VStack, 
  Text, 
  Icon, 
  Link,
  useColorModeValue 
} from '@chakra-ui/react';
import { Link as RouterLink, useLocation } from 'react-router-dom';
import { FiHome, FiUsers, FiSettings, FiBarChart2 } from 'react-icons/fi';

const SidebarItem = ({ icon, children, to, active }) => {
  const activeBg = useColorModeValue('brand.100', 'brand.900');
  const activeColor = useColorModeValue('brand.700', 'brand.200');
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

const Sidebar = () => {
  const location = useLocation();
  const bg = useColorModeValue('white', 'gray.800');
  const borderColor = useColorModeValue('gray.200', 'gray.700');
  
  const menuItems = [
    { name: 'Dashboard', icon: FiHome, path: '/admin/dashboard' },
    { name: 'User Management', icon: FiUsers, path: '/admin/users' },
    { name: 'Settings', icon: FiSettings, path: '/admin/settings' }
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

export default Sidebar;
