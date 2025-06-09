import React from 'react';
import {
  Box, Flex, Text, Badge, Icon, Button, Image,
  useColorModeValue, VStack, HStack, Tooltip
} from '@chakra-ui/react';
import { 
  FaFileAlt, FaFilePdf, FaFileImage, FaCheckCircle,
  FaTimesCircle, FaClock, FaEye, FaDownload, FaTrash
} from 'react-icons/fa';
import { Link as RouterLink } from 'react-router-dom';
import documentService from '../../services/documentService';

const DocumentCard = ({ document, onDelete }) => {
  const boxBg = useColorModeValue('white', 'gray.700');
  const borderColor = useColorModeValue('gray.200', 'gray.600');
  
  // Get file icon based on file type
  const getFileIcon = () => {
    const fileType = document.file_type?.toLowerCase() || '';
    
    if (fileType.includes('pdf')) {
      return FaFilePdf;
    } else if (fileType.includes('image') || document.is_image) {
      return FaFileImage;
    } else {
      return FaFileAlt;
    }
  };
  
  // Get status badge properties
  const getStatusBadge = () => {
    switch(document.status) {
      case 'approved':
        return { 
          colorScheme: 'green', 
          icon: FaCheckCircle, 
          text: 'Approved',
          borderColor: 'green.500' 
        };
      case 'rejected':
        return { 
          colorScheme: 'red', 
          icon: FaTimesCircle, 
          text: 'Rejected',
          borderColor: 'red.500'  
        };
      case 'pending':
      default:
        return { 
          colorScheme: 'yellow', 
          icon: FaClock, 
          text: 'Pending Review',
          borderColor: 'yellow.500'  
        };
    }
  };
  
  const statusInfo = getStatusBadge();
  const FileIcon = getFileIcon();
  const documentImageUrl = document.is_image 
    ? documentService.getDocumentImageUrl(document.doc_id)
    : null;
  const documentThumbnailUrl = document.is_image && document.thumbnail_url
    ? document.thumbnail_url
    : documentService.getDocumentThumbnailUrl(document.doc_id);
  
  return (
    <Box 
      p={4}
      bg={boxBg}
      borderWidth="1px"
      borderRadius="md"
      borderColor={document.status ? statusInfo.borderColor : borderColor}
      shadow="sm"
      position="relative"
    >
      <Flex direction={{ base: 'column', sm: 'row' }} align="center">
        {document.is_image && documentThumbnailUrl ? (
          <Image 
            src={documentThumbnailUrl}
            alt={document.file_name || 'Document thumbnail'}
            boxSize="80px"
            objectFit="cover"
            borderRadius="md"
            mr={{ base: 0, sm: 4 }}
            mb={{ base: 3, sm: 0 }}
          />
        ) : (
          <Icon 
            as={FileIcon} 
            boxSize="60px" 
            mr={{ base: 0, sm: 4 }}
            mb={{ base: 3, sm: 0 }}
            color="brand.500"
          />
        )}
        
        <VStack align="start" spacing={1} flex="1">
          <Text fontWeight="bold" fontSize="md" noOfLines={1}>
            {document.file_name || document.document_type?.name || 'Document'}
          </Text>
          
          <Badge colorScheme={statusInfo.colorScheme}>
            <Flex align="center">
              <Icon as={statusInfo.icon} mr={1} fontSize="xs" />
              {statusInfo.text}
            </Flex>
          </Badge>
          
          {document.notes && (
            <Tooltip label={document.notes}>
              <Text fontSize="sm" color="gray.500" noOfLines={1} mt={1}>
                Note: {document.notes}
              </Text>
            </Tooltip>
          )}
        </VStack>
      </Flex>
      
      <HStack mt={4} spacing={3} justify="flex-end">
        {onDelete && (
          <Button
            size="sm"
            leftIcon={<FaTrash />}
            variant="ghost"
            colorScheme="red"
            onClick={() => onDelete(document.doc_id)}
          >
            Delete
          </Button>
        )}
        
        <Button
          as={RouterLink}
          to={`/tenant/documents/${document.doc_id}`}
          size="sm"
          leftIcon={<FaEye />}
          variant="outline"
        >
          View
        </Button>
        
        {document.file_url && (
          <Button
            as="a"
            href={document.file_url}
            target="_blank"
            size="sm"
            leftIcon={<FaDownload />}
            variant="solid"
            colorScheme="brand"
          >
            Download
          </Button>
        )}
      </HStack>
    </Box>
  );
};

export default DocumentCard;
