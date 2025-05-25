import React from 'react';
import {
  Box,
  CloseButton,
  Flex,
  Icon,
  useColorModeValue,
  Link,
  Text,
  VStack,
  HStack,
  Divider,
  useDisclosure
} from '@chakra-ui/react';
import { Link as RouterLink, useLocation } from 'react-router-dom';
import {
  FiHome,
  FiUsers,
  FiFileText,
  FiCalendar,
  FiDollarSign,
  FiAlertCircle,
  FiSettings,
  FiBarChart2,
  FiLayers,
} from 'react-icons/fi';

const NavItems = [
  { name: 'Dashboard', icon: FiHome, path: '/admin/dashboard' },
  { name: 'Users', icon: FiUsers, path: '/admin/users' },
  { name: 'Rooms', icon: FiLayers, path: '/admin/rooms' },
  { name: 'Bookings', icon: FiCalendar, path: '/admin/bookings' },
  { name: 'Documents', icon: FiFileText, path: '/admin/documents' },
  { name: 'Payments', icon: FiDollarSign, path: '/admin/payments' },
  { name: 'Issues', icon: FiAlertCircle, path: '/admin/issues' },
  { name: 'Settings', icon: FiSettings, path: '/admin/settings' },
];

const AdminSidebar = () => {
  const location = useLocation();
  const { isOpen, onClose } = useDisclosure();
  
  const bgColor = useColorModeValue('white', 'gray.900');
  const borderColor = useColorModeValue('gray.200', 'gray.700');
  const activeBg = useColorModeValue('brand.50', 'rgba(24, 144, 255, 0.16)');
  const activeColor = useColorModeValue('brand.700', 'brand.200');
  const inactiveBg = 'transparent';
  const inactiveColor = useColorModeValue('gray.600', 'gray.400');

  return (
    <Box
      transition="3s ease"
      bg={bgColor}
      borderRight="1px"
      borderRightColor={borderColor}
      w={{ base: 'full', md: 60 }}
      pos="fixed"
      h="full"
      display={{ base: 'none', md: 'block' }}
    >
      <Flex h="20" alignItems="center" mx="8" justifyContent="space-between">
        <Text fontSize="xl" fontWeight="bold" color="brand.500">
          Rusunawa Admin
        </Text>
        <CloseButton display={{ base: 'flex', md: 'none' }} onClick={onClose} />
      </Flex>
      
      <VStack spacing={1} align="stretch" px={3}>
        {NavItems.map((link) => (
          <Link
            as={RouterLink}
            to={link.path}
            key={link.name}
            style={{ textDecoration: 'none' }}
            _focus={{ boxShadow: 'none' }}
          >
            <HStack
              align="center"
              p="3"
              mx="1"
              borderRadius="md"
              role="group"
              cursor="pointer"
              bg={location.pathname === link.path ? activeBg : inactiveBg}
              color={location.pathname === link.path ? activeColor : inactiveColor}
              _hover={{
                bg: activeBg,
                color: activeColor,
              }}
            >
              <Icon
                mr="3"
                fontSize="16"
                as={link.icon}
              />
              <Text fontSize="sm" fontWeight={location.pathname === link.path ? "semibold" : "normal"}>
                {link.name}
              </Text>
            </HStack>
          </Link>
        ))}
      </VStack>
      
      <Divider my={4} />
      
      <Box p={4} fontSize="xs" color="gray.500">
        <Text>© 2023 Rusunawa Admin</Text>
        <Text>v1.0.0</Text>
      </Box>
    </Box>
  );
};

export default AdminSidebar;
