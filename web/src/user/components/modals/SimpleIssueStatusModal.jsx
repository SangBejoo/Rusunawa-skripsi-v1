import React, { useState } from 'react';
import {
  Modal,
  ModalOverlay,
  ModalContent,
  ModalHeader,
  ModalBody,
  ModalFooter,
  ModalCloseButton,
  Button,
  VStack,
  HStack,
  Text,
  Badge,
  Box,
  useToast,
  FormControl,
  FormLabel,
  Textarea,
  Input,
  Image,
  AspectRatio,
  IconButton,
  Tooltip,
  Alert,
  AlertIcon,
  Progress,
  Divider,
  Card,
  CardBody,
  Heading
} from '@chakra-ui/react';
import {
  FiPlay,
  FiCheck,
  FiCheckCircle,
  FiUpload,
  FiImage,
  FiX
} from 'react-icons/fi';
import issueService from '../../services/issueService';
import { useAuth } from '../../context/authContext';

const SimpleIssueStatusModal = ({ isOpen, onClose, issue, onIssueUpdated }) => {
  const { user } = useAuth();
  const [currentStatus, setCurrentStatus] = useState(issue?.status || 'open');
  const [progressNotes, setProgressNotes] = useState('');
  const [completionImage, setCompletionImage] = useState(null);
  const [completionImagePreview, setCompletionImagePreview] = useState(null);
  const [loading, setLoading] = useState(false);
  const toast = useToast();
  // Status flow: open → in_progress → resolved → closed
  const getNextStatus = (current) => {
    switch (current) {
      case 'open': return 'in_progress';
      case 'in_progress': return 'resolved';
      case 'resolved': return 'closed';
      default: return null;
    }
  };

  const getStatusDisplay = (status) => {
    switch (status) {
      case 'open': return { label: 'Open', color: 'orange', icon: FiPlay };
      case 'in_progress': return { label: 'In Progress', color: 'blue', icon: FiPlay };
      case 'resolved': return { label: 'Resolved', color: 'green', icon: FiCheck };
      case 'closed': return { label: 'Closed', color: 'gray', icon: FiCheckCircle };
      default: return { label: 'Unknown', color: 'gray', icon: FiPlay };
    }
  };

  const getActionText = (currentStatus) => {
    switch (currentStatus) {
      case 'open': return 'Start Working';
      case 'in_progress': return 'Mark as Resolved';
      case 'resolved': return 'Close Issue';
      default: return 'Update Status';
    }
  };

  const isCompletionStep = () => {
    return currentStatus === 'in_progress' && getNextStatus(currentStatus) === 'resolved';
  };

  const handleImageUpload = (event) => {
    const file = event.target.files[0];
    if (file) {
      // Validate file type
      if (!file.type.startsWith('image/')) {
        toast({
          title: 'Error',
          description: 'Please select an image file',
          status: 'error',
          duration: 3000,
          isClosable: true,
        });
        return;
      }

      // Validate file size (max 5MB)
      if (file.size > 5 * 1024 * 1024) {
        toast({
          title: 'Error',
          description: 'Image size must be less than 5MB',
          status: 'error',
          duration: 3000,
          isClosable: true,
        });
        return;
      }

      setCompletionImage(file);
      
      // Create preview
      const reader = new FileReader();
      reader.onload = (e) => {
        setCompletionImagePreview(e.target.result);
      };
      reader.readAsDataURL(file);
    }
  };

  const removeCompletionImage = () => {
    setCompletionImage(null);
    setCompletionImagePreview(null);
  };

  const handleStatusUpdate = async () => {
    const nextStatus = getNextStatus(currentStatus);
    if (!nextStatus) return;

    // Validation
    if (nextStatus === 'in_progress' && !progressNotes.trim()) {
      toast({
        title: 'Progress Notes Required',
        description: 'Please add notes about what you will work on',
        status: 'warning',
        duration: 3000,
        isClosable: true,
      });
      return;
    }    if (nextStatus === 'resolved' && !completionImage) {
      toast({
        title: 'Completion Image Required',
        description: 'Please upload an image showing the completed work',
        status: 'warning',
        duration: 3000,
        isClosable: true,
      });
      return;
    }

    setLoading(true);    try {
      // Debug: Log user object and user ID
      console.log('User object:', user);
      console.log('User ID for update:', user?.id || user?.userId || 1);
      
      // Get user ID with proper fallback
      const userId = user?.id || user?.userId || user?.user_id || 1;
      
      // Ensure we have a valid numeric user ID
      if (!userId || isNaN(parseInt(userId))) {
        toast({
          title: 'Authentication Error',
          description: 'Unable to identify current user. Please log in again.',
          status: 'error',
          duration: 3000,
          isClosable: true,
        });
        return;
      }
      
      // Prepare update data
      const updateData = {
        status: nextStatus,
        notes: progressNotes || `Status updated to ${nextStatus}`,
        updatedBy: parseInt(userId), // Ensure it's an integer
      };      // Update issue status FIRST
      await issueService.updateIssueStatus(issue.issueId || issue.issue_id, updateData);

      // THEN upload completion image if moving to resolved
      if (nextStatus === 'resolved' && completionImage) {
        console.log('Starting image upload for completion...');
        console.log('Image file:', completionImage);
        console.log('Issue ID:', issue.issueId || issue.issue_id);
        console.log('User ID:', parseInt(userId));
        
        try {
          // Upload completion attachment
          const uploadResult = await issueService.uploadIssueAttachment(
            issue.issueId || issue.issue_id,
            completionImage,
            'completion',
            parseInt(userId)
          );
          console.log('Image upload successful:', uploadResult);
        } catch (uploadError) {
          console.error('Image upload failed:', uploadError);
          toast({
            title: 'Image Upload Failed',
            description: 'Status updated successfully, but failed to upload completion image. You can try uploading it again.',
            status: 'warning',
            duration: 5000,
            isClosable: true,
          });
          // Don't throw error here, status update was successful
        }
      }

      toast({
        title: 'Success',
        description: `Issue status updated to ${getStatusDisplay(nextStatus).label}`,
        status: 'success',
        duration: 3000,
        isClosable: true,
      });

      if (onIssueUpdated) onIssueUpdated();
      onClose();
    } catch (error) {
      console.error('Error updating issue status:', error);
      toast({
        title: 'Error',
        description: 'Failed to update issue status',
        status: 'error',
        duration: 3000,
        isClosable: true,
      });
    } finally {
      setLoading(false);
    }
  };

  if (!issue) return null;

  const currentStatusInfo = getStatusDisplay(currentStatus);
  const nextStatus = getNextStatus(currentStatus);
  const nextStatusInfo = nextStatus ? getStatusDisplay(nextStatus) : null;

  return (
    <Modal isOpen={isOpen} onClose={onClose} size="xl" isCentered>
      <ModalOverlay bg="blackAlpha.600" />
      <ModalContent>
        <ModalHeader>
          <HStack spacing={3}>
            <currentStatusInfo.icon />
            <Text>Update Issue Status</Text>
          </HStack>
        </ModalHeader>
        <ModalCloseButton />

        <ModalBody>
          <VStack spacing={6} align="stretch">
            {/* Issue Info */}
            <Card>
              <CardBody>
                <VStack spacing={3} align="stretch">
                  <Heading size="sm">Issue #{issue.issueId || issue.issue_id}</Heading>
                  <Text fontSize="sm" color="gray.600">
                    {issue.description}
                  </Text>
                  <Text fontSize="xs" color="gray.500">
                    Reported by: {issue.reporterName || 'Unknown'}
                  </Text>
                </VStack>
              </CardBody>
            </Card>

            {/* Status Flow Progress */}
            <Box>
              <Text fontWeight="medium" mb={3}>Status Flow</Text>              <HStack spacing={4}>
                {['open', 'in_progress', 'resolved', 'closed'].map((status, index) => {
                  const statusInfo = getStatusDisplay(status);
                  const isCurrent = status === currentStatus;
                  const isPast = ['open', 'in_progress', 'completed', 'resolved'].indexOf(status) < 
                                ['open', 'in_progress', 'completed', 'resolved'].indexOf(currentStatus);
                  const isNext = status === nextStatus;

                  return (
                    <React.Fragment key={status}>
                      <VStack spacing={1}>
                        <Box
                          p={2}
                          borderRadius="full"
                          bg={isPast ? 'green.500' : isCurrent ? `${statusInfo.color}.500` : isNext ? `${statusInfo.color}.100` : 'gray.100'}
                          color={isPast || isCurrent ? 'white' : isNext ? `${statusInfo.color}.600` : 'gray.400'}
                        >
                          <statusInfo.icon size={16} />
                        </Box>
                        <Text fontSize="xs" textAlign="center" color={isCurrent ? `${statusInfo.color}.600` : 'gray.500'}>
                          {statusInfo.label}
                        </Text>
                      </VStack>
                      {index < 3 && (
                        <Box
                          h="2px"
                          w="20px"
                          bg={isPast ? 'green.500' : 'gray.200'}
                          borderRadius="full"
                        />
                      )}
                    </React.Fragment>
                  );
                })}
              </HStack>
            </Box>

            <Divider />

            {/* Action Form */}
            {nextStatus && (
              <VStack spacing={4} align="stretch">
                <Text fontWeight="medium">
                  Moving from {currentStatusInfo.label} to {nextStatusInfo.label}
                </Text>

                {/* Progress Notes */}
                <FormControl isRequired={nextStatus === 'in_progress'}>
                  <FormLabel>
                    {nextStatus === 'in_progress' ? 'Work Plan' : 
                     nextStatus === 'completed' ? 'Completion Notes' : 
                     'Resolution Notes'}
                  </FormLabel>
                  <Textarea
                    value={progressNotes}
                    onChange={(e) => setProgressNotes(e.target.value)}
                    placeholder={
                      nextStatus === 'in_progress' ? 'Describe what work will be done...' :
                      nextStatus === 'completed' ? 'Describe the work completed...' :
                      'Add any final notes...'
                    }
                    rows={3}
                  />
                </FormControl>

                {/* Completion Image Upload */}
                {isCompletionStep() && (
                  <FormControl isRequired>
                    <FormLabel>Completion Image</FormLabel>
                    <Text fontSize="sm" color="gray.600" mb={3}>
                      Upload an image showing the completed work/fix
                    </Text>
                    
                    {!completionImagePreview ? (
                      <Box>
                        <Input
                          type="file"
                          accept="image/*"
                          onChange={handleImageUpload}
                          display="none"
                          id="completion-image-upload"
                        />
                        <Button
                          as="label"
                          htmlFor="completion-image-upload"
                          leftIcon={<FiUpload />}
                          colorScheme="blue"
                          variant="outline"
                          cursor="pointer"
                          w="full"
                        >
                          Upload Completion Image
                        </Button>
                      </Box>
                    ) : (
                      <Box position="relative">
                        <AspectRatio ratio={16/9} maxW="300px">
                          <Image
                            src={completionImagePreview}
                            alt="Completion"
                            objectFit="cover"
                            borderRadius="md"
                            border="2px solid"
                            borderColor="green.200"
                          />
                        </AspectRatio>
                        <IconButton
                          icon={<FiX />}
                          size="sm"
                          colorScheme="red"
                          position="absolute"
                          top={2}
                          right={2}
                          onClick={removeCompletionImage}
                        />
                      </Box>
                    )}
                  </FormControl>
                )}
              </VStack>
            )}

            {!nextStatus && (
              <Alert status="info">
                <AlertIcon />
                This issue is already resolved.
              </Alert>
            )}
          </VStack>
        </ModalBody>

        <ModalFooter>
          <HStack spacing={3}>
            <Button variant="ghost" onClick={onClose}>
              Cancel
            </Button>
            {nextStatus && (
              <Button
                colorScheme={nextStatusInfo.color}
                onClick={handleStatusUpdate}
                isLoading={loading}
                leftIcon={<nextStatusInfo.icon />}
              >
                {getActionText(currentStatus)}
              </Button>
            )}
          </HStack>
        </ModalFooter>
      </ModalContent>
    </Modal>
  );
};

export default SimpleIssueStatusModal;
