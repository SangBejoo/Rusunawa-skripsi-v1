import React from 'react';
import { Link as RouterLink } from 'react-router-dom';
import {
  Box,
  HStack,
  Text,
  Icon,
  Badge,
  Button,
  useColorModeValue,
  Tooltip,
  Image,
} from '@chakra-ui/react';
import { 
  FaFilePdf, 
  FaFileImage, 
  FaFile, 
  FaCheckCircle, 
  FaTimesCircle, 
  FaHourglassHalf,
  FaEye,
  FaUpload,
} from 'react-icons/fa';
import { formatDate } from '../../utils/dateUtils';

/**
 * Renders a document card showing document info and status
 */
const DocumentCard = ({ document, showStatus = false, onView = null }) => {
  // Determine document icon based on file type
  const getDocumentIcon = () => {
    if (!document.fileType) return FaFile;
    
    if (document.fileType.includes('pdf')) {
      return FaFilePdf;
    } else if (document.fileType.includes('image')) {
      return FaFileImage;
    }
    
    return FaFile;
  };
  
  // Determine document status icon and color
  const getStatusInfo = () => {
    switch (document.status) {
      case 'approved':
        return { icon: FaCheckCircle, color: 'green', text: 'Approved' };
      case 'rejected':
        return { icon: FaTimesCircle, color: 'red', text: 'Rejected' };
      case 'pending':
        return { icon: FaHourglassHalf, color: 'yellow', text: 'Pending' };
      default:
        return { icon: FaFile, color: 'gray', text: 'Unknown' };
    }
  };
  
  const statusInfo = getStatusInfo();
  const documentIcon = getDocumentIcon();
  
  // Colors
  const cardBg = useColorModeValue('white', 'gray.700');
  const borderColor = useColorModeValue('gray.200', 'gray.600');
  
  return (
    <Box
      p={4}
      borderWidth="1px"
      borderColor={borderColor}
      borderRadius="md"
      bg={cardBg}
      transition="all 0.2s"
      _hover={{ boxShadow: 'md' }}
      position="relative"
    >
      {showStatus && (
        <Badge 
          position="absolute" 
          top={2} 
          right={2}
          colorScheme={statusInfo.color}
        >
          {statusInfo.text}
        </Badge>
      )}
      
      <HStack spacing={4}>
        {document.isImage && document.thumbnailUrl ? (
          <Image 
            src={document.thumbnailUrl}
            alt={document.fileName || 'Document thumbnail'}
            boxSize="60px"
            objectFit="cover"
            borderRadius="md"
            fallbackSrc="https://via.placeholder.com/60"
          />
        ) : (
          <Icon 
            as={documentIcon} 
            boxSize={12} 
            color={`${statusInfo.color}.500`}
          />
        )}
        
        <Box flex="1">
          <Text fontWeight="bold" noOfLines={1}>
            {document.docTypeName || 'Document'}
          </Text>
          <Text fontSize="sm" color="gray.500" noOfLines={1}>
            {document.fileName || 'No file name'}
          </Text>
          <Text fontSize="xs" color="gray.500" mt={1}>
            Uploaded: {formatDate(document.uploadedAt || document.createdAt)}
          </Text>
        </Box>
        
        <Tooltip label="View Document">
          <Button
            size="sm"
            variant="ghost"
            colorScheme="brand"
            leftIcon={<FaEye />}
            onClick={onView ? () => onView(document) : undefined}
            as={!onView ? RouterLink : undefined}
            to={!onView ? `/tenant/documents/view/${document.docId}` : undefined}
          >
            View
          </Button>
        </Tooltip>
      </HStack>
      
      {/* If document was rejected, show rejection notes */}
      {document.status === 'rejected' && document.notes && (
        <Box mt={3} p={2} bg="red.50" borderRadius="md">
          <Text fontSize="sm" color="red.600">
            <Text as="span" fontWeight="bold">Reason: </Text>
            {document.notes}
          </Text>
        </Box>
      )}
      
      {/* If document was rejected, show re-upload button */}
      {document.status === 'rejected' && (
        <Button
          mt={3}
          size="sm"
          leftIcon={<FaUpload />}
          colorScheme="red"
          variant="outline"
          width="full"
          as={RouterLink}
          to={`/tenant/documents/upload?docType=${document.docTypeId}`}
        >
          Re-upload Document
        </Button>
      )}
    </Box>
  );
};

export default DocumentCard;
