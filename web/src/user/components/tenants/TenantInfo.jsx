import React from 'react';
import {
  Box,
  Heading,
  Text,
  Stack,
  Flex,
  Badge,
  Avatar,
  Divider,
  Button,
  useColorModeValue,
  HStack,
  VStack,
  Grid,
  GridItem,
  Icon,
} from '@chakra-ui/react';
import { FiEdit, FiMapPin, FiMail, FiPhone, FiUser, FiCalendar, FiHome } from 'react-icons/fi';

/**
 * TenantInfo component to display tenant's personal information
 * @param {Object} props Component props
 * @param {Object} props.tenant The tenant data object
 * @param {Function} props.onEdit Function called when edit button is clicked
 */
const TenantInfo = ({ tenant, onEdit }) => {
  const borderColor = useColorModeValue('gray.200', 'gray.700');
  const bgColor = useColorModeValue('white', 'gray.800');
  
  // Handle missing tenant data
  if (!tenant) {
    return (
      <Box p={5} shadow="md" borderWidth="1px" borderRadius="md" bg={bgColor}>
        <Text>No tenant information available</Text>
      </Box>
    );
  }
  
  return (
    <Box p={5} shadow="md" borderWidth="1px" borderRadius="md" bg={bgColor}>
      <Flex justify="space-between" align="center" mb={6}>
        <Heading size="md">Personal Information</Heading>
        {onEdit && (
          <Button 
            leftIcon={<FiEdit />} 
            size="sm" 
            colorScheme="blue"
            onClick={onEdit}
          >
            Edit
          </Button>
        )}
      </Flex>
      
      <Flex direction={{ base: 'column', md: 'row' }} mb={6}>
        <Avatar 
          size="xl" 
          name={tenant.name || tenant.user?.fullName} 
          src={tenant.avatarUrl}
          mr={{ base: 0, md: 6 }}
          mb={{ base: 4, md: 0 }}
        />
        <Box>
          <Heading size="md">{tenant.name || tenant.user?.fullName}</Heading>
          <HStack mt={1}>
            <Badge colorScheme={tenant.tenantType === 'mahasiswa' ? 'green' : 'purple'}>
              {tenant.tenantType === 'mahasiswa' ? 'Student' : 'Non-Student'}
            </Badge>
            <Badge colorScheme={tenant.gender === 'L' ? 'blue' : 'pink'}>
              {tenant.gender === 'L' ? 'Male' : 'Female'}
            </Badge>
            <Badge colorScheme={tenant.isVerified ? 'green' : 'red'}>
              {tenant.isVerified ? 'Verified' : 'Unverified'}
            </Badge>
          </HStack>
          <Text mt={2} color="gray.500">
            Tenant ID: {tenant.id || tenant.tenantId}
          </Text>
        </Box>
      </Flex>
      
      <Divider my={4} borderColor={borderColor} />
      
      <Grid templateColumns={{ base: '1fr', md: 'repeat(2, 1fr)' }} gap={4}>
        <GridItem>
          <VStack align="start" spacing={3}>
            <Flex align="center">
              <Icon as={FiMail} mr={2} color="blue.500" />
              <Text fontWeight="bold">Email:</Text>
              <Text ml={2}>{tenant.email}</Text>
            </Flex>
            
            <Flex align="center">
              <Icon as={FiPhone} mr={2} color="blue.500" />
              <Text fontWeight="bold">Phone:</Text>
              <Text ml={2}>{tenant.phone || 'N/A'}</Text>
            </Flex>
            
            {tenant.tenantType === 'mahasiswa' && (
              <Flex align="center">
                <Icon as={FiUser} mr={2} color="blue.500" />
                <Text fontWeight="bold">Student ID (NIM):</Text>
                <Text ml={2}>{tenant.nim || 'Not provided'}</Text>
              </Flex>
            )}
            
            <Flex align="center">
              <Icon as={FiCalendar} mr={2} color="blue.500" />
              <Text fontWeight="bold">Registered:</Text>
              <Text ml={2}>
                {tenant.createdAt ? new Date(tenant.createdAt).toLocaleDateString() : 'N/A'}
              </Text>
            </Flex>
          </VStack>
        </GridItem>
        
        <GridItem>
          <VStack align="start" spacing={3}>
            <Flex align="center" width="100%">
              <Icon as={FiMapPin} mr={2} color="blue.500" alignSelf="flex-start" mt={1} />
              <Box>
                <Text fontWeight="bold">Address:</Text>
                <Text>{tenant.address || 'Not provided'}</Text>
              </Box>
            </Flex>
            
            {(tenant.homeLatitude && tenant.homeLongitude) && (
              <Flex align="center">
                <Icon as={FiHome} mr={2} color="blue.500" />
                <Text fontWeight="bold">Distance to Campus:</Text>
                <Text ml={2}>
                  {tenant.distanceToCampus ? `${tenant.distanceToCampus} km` : 'Not calculated'}
                </Text>
              </Flex>
            )}
            
            {tenant.waitingListStatus && (
              <Flex align="center">
                <Text fontWeight="bold">Waiting List Status:</Text>
                <Badge ml={2} colorScheme="orange">{tenant.waitingListStatus}</Badge>
              </Flex>
            )}
          </VStack>
        </GridItem>
      </Grid>
    </Box>
  );
};

export default TenantInfo;
