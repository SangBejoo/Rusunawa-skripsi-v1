import React from 'react';
import {
  Box,
  Heading,
  Button,
  useColorModeValue,
  Flex
} from '@chakra-ui/react';
import { FiArrowLeft } from 'react-icons/fi';
import { useParams, useNavigate } from 'react-router-dom';
import DashboardLayout from '../../../components/layout/DashboardLayout';
import RoomForm from '../../../components/room/RoomForm';

const EditRoom = () => {
  const { id } = useParams();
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
          Edit Room
        </Heading>
        
        <Box bg={bgColor} p={6} borderRadius="md" boxShadow="sm">
          <RoomForm roomId={id} />
        </Box>
      </Box>
    </DashboardLayout>
  );
};

export default EditRoom;
