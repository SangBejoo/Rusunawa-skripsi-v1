import React from 'react';
import {
  Box,
  Card,
  CardBody,
  CardHeader,
  Heading,
  Text,
  Stack,
  StackDivider,
  Badge,
  HStack,
  Flex,
  useColorModeValue
} from '@chakra-ui/react';
import { getTenantTypeString } from '../../../../utils/stringUtils';

const TenantDetailsPanel = ({ tenant }) => {
  const cardBg = useColorModeValue('white', 'gray.700');
  
  if (!tenant) return null;
  
  // Determine tenant type with more robust handling to ensure consistency
  const tenantType = (() => {
    // Check different possible property paths
    if (tenant.tenant_type === 'mahasiswa' || tenant.type_id === 1 || tenant.typeId === 1) {
      return 'mahasiswa';
    } else if (tenant.tenant_type === 'non_mahasiswa' || tenant.type_id === 2 || tenant.typeId === 2) {
      return 'non_mahasiswa';
    } else if (tenant.tenantType && tenant.tenantType.name) {
      return tenant.tenantType.name;
    } else {
      // Default to non_mahasiswa if we can't determine
      console.warn('Could not determine tenant type:', tenant);
      return 'non_mahasiswa';
    }
  })();
  
  // Format date with better handling of missing values
  const formatRegistrationDate = (dateString) => {
    if (!dateString) return '-';
    
    try {
      return new Date(dateString).toLocaleDateString('id-ID', {
        year: 'numeric', 
        month: 'long', 
        day: 'numeric'
      });
    } catch (e) {
      console.error('Error formatting date:', e);
      return dateString || '-';
    }
  };
  
  return (
    <Card 
      variant="outline" 
      bg={cardBg} 
      mb={4}
      boxShadow="sm"
    >
      <CardHeader pb={0}>
        <Heading size="md">Personal Information</Heading>
      </CardHeader>
      
      <CardBody>
        <Stack divider={<StackDivider />} spacing={4}>
          <Box>
            <Text fontSize="sm" color="gray.500" fontWeight="medium">
              Name
            </Text>
            <Text fontWeight="medium" fontSize="md">
              {tenant.name || tenant.full_name || (tenant.user && tenant.user.fullName) || '-'}
            </Text>
          </Box>
          
          <Box>
            <Text fontSize="sm" color="gray.500" fontWeight="medium">
              Email
            </Text>
            <Text>{tenant.email || (tenant.user && tenant.user.email) || '-'}</Text>
          </Box>
          
          <Box>
            <Text fontSize="sm" color="gray.500" fontWeight="medium">
              Phone
            </Text>
            <Text>{tenant.phone || '-'}</Text>
          </Box>
          
          <Box>
            <Text fontSize="sm" color="gray.500" fontWeight="medium">
              Address
            </Text>
            <Text>{tenant.address || '-'}</Text>
          </Box>
          
          <Box>
            <Text fontSize="sm" color="gray.500" fontWeight="medium">
              Tenant Type
            </Text>
            <HStack spacing={2} mt={1}>
              <Badge colorScheme={tenantType === 'mahasiswa' ? 'blue' : 'purple'}>
                {tenantType === 'mahasiswa' ? 'Mahasiswa' : 'Non-Mahasiswa'}
              </Badge>
            </HStack>
          </Box>
          
          <Box>
            <Text fontSize="sm" color="gray.500" fontWeight="medium">
              Gender
            </Text>
            <HStack spacing={2} mt={1}>
              <Badge colorScheme={tenant.gender === 'P' ? 'pink' : 'blue'}>
                {tenant.gender === 'P' ? 'Perempuan' : 'Laki-laki'}
              </Badge>
            </HStack>
          </Box>
          
          {tenantType === 'mahasiswa' && (
            <Box>
              <Text fontSize="sm" color="gray.500" fontWeight="medium">
                NIM (Student ID)
              </Text>
              <Text>{tenant.nim || '-'}</Text>
            </Box>
          )}
          
          {(tenant.home_latitude && tenant.home_longitude) && (
            <Box>
              <Text fontSize="sm" color="gray.500" fontWeight="medium">
                Home Location
              </Text>
              <Text>Lat: {tenant.home_latitude}, Long: {tenant.home_longitude}</Text>
              {tenant.distance_to_campus && (
                <Text fontSize="sm" mt={1}>
                  Distance to campus: {tenant.distance_to_campus.toFixed(2)} km
                </Text>
              )}
            </Box>
          )}
          
          <Box>
            <Text fontSize="sm" color="gray.500" fontWeight="medium">
              Registration Date
            </Text>
            <Text>
              {formatRegistrationDate(tenant.created_at)}
            </Text>
          </Box>
        </Stack>
      </CardBody>
    </Card>
  );
};

export default TenantDetailsPanel;
