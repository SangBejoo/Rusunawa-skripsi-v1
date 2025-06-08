import React from 'react';
import {
  Table,
  Thead,
  Tbody,
  Tr,
  Th,
  Td,
  Badge,
  Button,
  ButtonGroup,
  Box,
  Text,
  useToast,
} from '@chakra-ui/react';
import { format } from 'date-fns';

// Sample data - This would come from API in a real application
const pendingApprovals = [
  {
    id: 1,
    type: 'payment',
    description: 'Manual payment receipt for Room 203',
    submittedBy: 'John Doe',
    submittedDate: new Date(2023, 5, 15),
  },
  {
    id: 2,
    type: 'booking',
    description: 'Booking request for Room 408',
    submittedBy: 'Sarah Johnson',
    submittedDate: new Date(2023, 5, 14),
  },
  {
    id: 3,
    type: 'document',
    description: 'ID verification document',
    submittedBy: 'Michael Smith',
    submittedDate: new Date(2023, 5, 13),
  },
  {
    id: 4,
    type: 'issue',
    description: 'Maintenance request for Room 105',
    submittedBy: 'Jennifer Brown',
    submittedDate: new Date(2023, 5, 12),
  },
  {
    id: 5,
    type: 'payment',
    description: 'Manual payment receipt for Room 310',
    submittedBy: 'Robert Wilson',
    submittedDate: new Date(2023, 5, 11),
  },
];

export const PendingApprovalsTable = () => {
  const toast = useToast();
  
  const getBadgeColor = (type) => {
    switch (type) {
      case 'payment':
        return 'green';
      case 'booking':
        return 'blue';
      case 'document':
        return 'purple';
      case 'issue':
        return 'orange';
      default:
        return 'gray';
    }
  };
  
  const handleApprove = (id) => {
    // This would call an API to approve the item
    toast({
      title: "Item approved",
      description: `Item #${id} has been approved.`,
      status: "success",
      duration: 3000,
      isClosable: true,
    });
  };
  
  const handleReject = (id) => {
    // This would call an API to reject the item
    toast({
      title: "Item rejected",
      description: `Item #${id} has been rejected.`,
      status: "error",
      duration: 3000,
      isClosable: true,
    });
  };
  
  return (
    <Box overflowX="auto">
      <Table variant="simple">
        <Thead>
          <Tr>
            <Th>Type</Th>
            <Th>Description</Th>
            <Th>Submitted By</Th>
            <Th>Date</Th>
            <Th>Actions</Th>
          </Tr>
        </Thead>
        <Tbody>
          {pendingApprovals.map((item) => (
            <Tr key={item.id}>
              <Td>
                <Badge colorScheme={getBadgeColor(item.type)}>
                  {item.type.charAt(0).toUpperCase() + item.type.slice(1)}
                </Badge>
              </Td>
              <Td>{item.description}</Td>
              <Td>{item.submittedBy}</Td>
              <Td>{format(item.submittedDate, 'MMM d, yyyy')}</Td>
              <Td>
                <ButtonGroup size="sm" variant="outline" spacing="2">
                  <Button
                    colorScheme="green"
                    onClick={() => handleApprove(item.id)}
                  >
                    Approve
                  </Button>
                  <Button
                    colorScheme="red"
                    onClick={() => handleReject(item.id)}
                  >
                    Reject
                  </Button>
                </ButtonGroup>
              </Td>
            </Tr>
          ))}
        </Tbody>
      </Table>
      {pendingApprovals.length === 0 && (
        <Box py={4} textAlign="center">
          <Text color="gray.500">No pending approvals found</Text>
        </Box>
      )}
    </Box>
  );
};
