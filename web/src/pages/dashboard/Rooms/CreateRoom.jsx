import React from 'react';
import {
  Box,
  Heading,
  Button,
  useColorModeValue,
  Flex
} from '@chakra-ui/react';
import { FiArrowLeft } from 'react-icons/fi';
import { useNavigate } from 'react-router-dom';
import DashboardLayout from '../../../components/layout/DashboardLayout';
import RoomForm from '../../../components/room/RoomForm';

const CreateRoom = () => {
  const navigate = useNavigate();
  const bgColor = useColorModeValue('white', 'gray.700');

  return (
    <DashboardLayout>
      <Box p={4}>
        <Button
          leftIcon={<FiArrowLeft />}
          variant="ghost"
          mb={4}
          onClick={() => navigate('/admin/rooms')}
        >
          Back to Rooms
        </Button>
        
        <Heading as="h1" size="lg" mb={6}>
          Create New Room
        </Heading>
        
        <Box bg={bgColor} p={6} borderRadius="md" boxShadow="sm">
          <RoomForm 
            initialValues={{
              name: '',
              classification: '',
              rental_type: '',
              rate: 0,
              capacity: 1,
              description: ''
            }}
          />
        </Box>
      </Box>
    </DashboardLayout>
  );
};

export default CreateRoom;
