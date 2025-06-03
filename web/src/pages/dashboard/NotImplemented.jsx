import React from 'react';
import {
  Box,
  Heading,
  Text,
  Button,
  VStack,
  Icon,
  Container,
  useColorModeValue
} from '@chakra-ui/react';
import { FiAlertTriangle } from 'react-icons/fi';
import { useNavigate } from 'react-router-dom';
import DashboardLayout from '../../components/layout/DashboardLayout';

const NotImplemented = ({ title = 'Feature Not Implemented' }) => {
  const navigate = useNavigate();
  const bgColor = useColorModeValue('white', 'gray.700');

  return (
    <DashboardLayout>
      <Container maxW="container.md" py={10}>
        <Box bg={bgColor} p={8} borderRadius="md" boxShadow="sm">
          <VStack spacing={6} textAlign="center">
            <Icon as={FiAlertTriangle} boxSize={12} color="yellow.500" />
            
            <Heading size="lg">{title}</Heading>
            
            <Text fontSize="lg" color="gray.600">
              This feature is currently under development and will be available soon.
            </Text>
            
            <Button 
              colorScheme="brand" 
              onClick={() => navigate(-1)}
              mt={4}
            >
              Go Back
            </Button>
          </VStack>
        </Box>
      </Container>
    </DashboardLayout>
  );
};

export default NotImplemented;
