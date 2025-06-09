import React, { useState, useEffect } from 'react';
import {
  Box,
  Button,
  Container,
  FormControl,
  FormLabel,
  FormErrorMessage,
  Heading,
  Input,
  Select,
  Stack,
  Textarea,
  useToast,
  Breadcrumb,
  BreadcrumbItem,
  BreadcrumbLink,
  Alert,
  AlertIcon,
  Spinner,
  Flex,
  Text,
  HStack,
  FormHelperText,
  IconButton,
  Image,
  Grid,
  GridItem,
} from '@chakra-ui/react';
import { ChevronRightIcon } from '@chakra-ui/icons';
import { FiUpload, FiX } from 'react-icons/fi';
import { useNavigate, Link as RouterLink } from 'react-router-dom';
import AdminLayout from '../../components/layout/AdminLayout';
import issueService from '../../services/issueService';
import tenantService from '../../services/tenantService';
import roomService from '../../services/roomService';

const CreateIssue = () => {
  const navigate = useNavigate();
  const toast = useToast();
  
  const [formData, setFormData] = useState({
    tenantId: '',
    roomId: '',
    categoryId: '',
    title: '',
    description: '',
    priority: 'medium',
  });
  
  const [errors, setErrors] = useState({});
  const [isLoading, setIsLoading] = useState(false);
  const [isSubmitting, setIsSubmitting] = useState(false);
  const [tenants, setTenants] = useState([]);
  const [rooms, setRooms] = useState([]);
  const [categories, setCategories] = useState([]);
  const [images, setImages] = useState([]);
  const [imageFiles, setImageFiles] = useState([]);
  const [fetchError, setFetchError] = useState(null);
  
  // Define issue categories
  const issueCategories = [
    { id: 1, name: 'maintenance', label: 'Maintenance' },
    { id: 2, name: 'electrical', label: 'Electrical' },
    { id: 3, name: 'plumbing', label: 'Plumbing' },
    { id: 4, name: 'furniture', label: 'Furniture' },
    { id: 5, name: 'security', label: 'Security' },
  ];
  
  // Fetch tenants and rooms on component mount
  useEffect(() => {
    const fetchData = async () => {
      setIsLoading(true);
      try {
        // Fetch tenants
        const tenantsResponse = await tenantService.getTenants();
        setTenants(tenantsResponse.data || []);
        
        // Fetch rooms
        const roomsResponse = await roomService.getRooms();
        setRooms(roomsResponse.data || []);
        
        // Fetch issue categories
        const categoriesResponse = await issueService.getIssueCategories();
        setCategories(categoriesResponse?.data || issueCategories);
        
        setFetchError(null);
      } catch (error) {
        console.error('Error fetching data:', error);
        setFetchError(error.message || 'Failed to load required data');
        
        // Set default categories if API fails
        setCategories(issueCategories);
      } finally {
        setIsLoading(false);
      }
    };
    
    fetchData();
  }, []);
  
  const handleChange = (e) => {
    const { name, value } = e.target;
    setFormData((prev) => ({ ...prev, [name]: value }));
    
    // Clear error when field is edited
    if (errors[name]) {
      setErrors((prev) => ({ ...prev, [name]: null }));
    }
  };
  
  const handleImageChange = (e) => {
    const files = Array.from(e.target.files);
    const maxSize = 5 * 1024 * 1024; // 5MB
    
    const validFiles = files.filter(file => {
      // Check file size
      if (file.size > maxSize) {
        toast({
          title: 'File too large',
          description: `${file.name} exceeds 5MB limit`,
          status: 'error',
          duration: 3000,
          isClosable: true,
        });
        return false;
      }
      
      // Check file type
      if (!file.type.startsWith('image/')) {
        toast({
          title: 'Invalid file type',
          description: 'Only image files are allowed',
          status: 'error',
          duration: 3000,
          isClosable: true,
        });
        return false;
      }
      
      return true;
    });
    
    // Add new files to existing array
    setImageFiles(prev => [...prev, ...validFiles]);
    
    // Create previews for new images
    const newImages = validFiles.map(file => ({
      file,
      preview: URL.createObjectURL(file),
    }));
    
    setImages(prev => [...prev, ...newImages]);
  };
  
  const removeImage = (index) => {
    // Clean up object URL
    URL.revokeObjectURL(images[index].preview);
    
    // Remove from arrays
    setImages(prev => prev.filter((_, i) => i !== index));
    setImageFiles(prev => prev.filter((_, i) => i !== index));
  };
  
  const validateForm = () => {
    const newErrors = {};
    
    if (!formData.tenantId) {
      newErrors.tenantId = 'Tenant is required';
    }
    
    if (!formData.roomId) {
      newErrors.roomId = 'Room is required';
    }
    
    if (!formData.categoryId) {
      newErrors.categoryId = 'Category is required';
    }
    
    if (!formData.title.trim()) {
      newErrors.title = 'Title is required';
    }
    
    if (!formData.description.trim()) {
      newErrors.description = 'Description is required';
    }
    
    setErrors(newErrors);
    return Object.keys(newErrors).length === 0;
  };
  
  const handleSubmit = async (e) => {
    e.preventDefault();
    
    if (!validateForm()) {
      toast({
        title: 'Form Error',
        description: 'Please check the form for errors.',
        status: 'error',
        duration: 3000,
        isClosable: true,
      });
      return;
    }
    
    setIsSubmitting(true);
    
    try {
      // Format data for API request
      const issueData = {
        tenant_id: parseInt(formData.tenantId),
        room_id: parseInt(formData.roomId),
        category_id: parseInt(formData.categoryId),
        title: formData.title,
        description: formData.description,
        priority: formData.priority,
      };
      
      // Create FormData for images
      const formDataWithImages = new FormData();
      
      // Append issue data
      formDataWithImages.append('issueData', JSON.stringify(issueData));
      
      // Append images
      imageFiles.forEach(file => {
        formDataWithImages.append('images', file);
      });
      
      // Send API request
      const response = await issueService.createIssue(formDataWithImages);
      
      toast({
        title: 'Success',
        description: 'Issue created successfully',
        status: 'success',
        duration: 3000,
        isClosable: true,
      });
      
      navigate('/admin/issues');
    } catch (error) {
      console.error('Error creating issue:', error);
      toast({
        title: 'Error',
        description: error.message || 'Failed to create issue',
        status: 'error',
        duration: 3000,
        isClosable: true,
      });
    } finally {
      setIsSubmitting(false);
    }
  };
  
  if (isLoading) {
    return (
      <AdminLayout>
        <Box textAlign="center" py={10}>
          <Spinner size="xl" color="blue.500" />
          <Heading mt={4} size="md">Loading data...</Heading>
        </Box>
      </AdminLayout>
    );
  }
  
  return (
    <AdminLayout>
      <Container maxW="container.md" py={8}>
        <Breadcrumb separator={<ChevronRightIcon color="gray.500" />} mb={6}>
          <BreadcrumbItem>
            <BreadcrumbLink as={RouterLink} to="/admin/dashboard">Dashboard</BreadcrumbLink>
          </BreadcrumbItem>
          <BreadcrumbItem>
            <BreadcrumbLink as={RouterLink} to="/admin/issues">Issues</BreadcrumbLink>
          </BreadcrumbItem>
          <BreadcrumbItem isCurrentPage>
            <BreadcrumbLink>Create Issue</BreadcrumbLink>
          </BreadcrumbItem>
        </Breadcrumb>
        
        <Heading size="lg" mb={6}>Report New Issue</Heading>
        
        {fetchError && (
          <Alert status="error" mb={6} borderRadius="md">
            <AlertIcon />
            {fetchError}
          </Alert>
        )}
        
        <Box
          as="form"
          onSubmit={handleSubmit}
          bg="white"
          p={6}
          borderRadius="lg"
          shadow="md"
        >
          <Stack spacing={6}>
            {/* Tenant Selection */}
            <FormControl isRequired isInvalid={errors.tenantId}>
              <FormLabel>Tenant</FormLabel>
              <Select
                name="tenantId"
                value={formData.tenantId}
                onChange={handleChange}
                placeholder="Select tenant"
              >
                {tenants.map(tenant => (
                  <option key={tenant.id} value={tenant.id}>
                    {tenant.name} - {tenant.email}
                  </option>
                ))}
              </Select>
              <FormErrorMessage>{errors.tenantId}</FormErrorMessage>
            </FormControl>
            
            {/* Room Selection */}
            <FormControl isRequired isInvalid={errors.roomId}>
              <FormLabel>Room</FormLabel>
              <Select
                name="roomId"
                value={formData.roomId}
                onChange={handleChange}
                placeholder="Select room"
              >
                {rooms.map(room => (
                  <option key={room.id} value={room.id}>
                    {room.name} - {room.building || room.classification}
                  </option>
                ))}
              </Select>
              <FormErrorMessage>{errors.roomId}</FormErrorMessage>
            </FormControl>
            
            {/* Category Selection */}
            <FormControl isRequired isInvalid={errors.categoryId}>
              <FormLabel>Issue Category</FormLabel>
              <Select
                name="categoryId"
                value={formData.categoryId}
                onChange={handleChange}
                placeholder="Select category"
              >
                {categories.map(category => (
                  <option key={category.id} value={category.id}>
                    {category.label || category.name}
                  </option>
                ))}
              </Select>
              <FormErrorMessage>{errors.categoryId}</FormErrorMessage>
            </FormControl>
            
            {/* Issue Title */}
            <FormControl isRequired isInvalid={errors.title}>
              <FormLabel>Issue Title</FormLabel>
              <Input
                name="title"
                value={formData.title}
                onChange={handleChange}
                placeholder="Enter a brief title for the issue"
              />
              <FormErrorMessage>{errors.title}</FormErrorMessage>
            </FormControl>
            
            {/* Issue Description */}
            <FormControl isRequired isInvalid={errors.description}>
              <FormLabel>Description</FormLabel>
              <Textarea
                name="description"
                value={formData.description}
                onChange={handleChange}
                placeholder="Enter a detailed description of the issue"
                rows={4}
              />
              <FormErrorMessage>{errors.description}</FormErrorMessage>
            </FormControl>
            
            {/* Priority Selection */}
            <FormControl>
              <FormLabel>Priority</FormLabel>
              <Select
                name="priority"
                value={formData.priority}
                onChange={handleChange}
              >
                <option value="low">Low</option>
                <option value="medium">Medium</option>
                <option value="high">High</option>
              </Select>
            </FormControl>
            
            {/* Image Upload */}
            <FormControl>
              <FormLabel>Images</FormLabel>
              <Box
                border="2px dashed"
                borderColor="gray.200"
                borderRadius="md"
                p={4}
                textAlign="center"
                cursor="pointer"
                onClick={() => document.getElementById('file-upload').click()}
              >
                <Input
                  id="file-upload"
                  type="file"
                  display="none"
                  onChange={handleImageChange}
                  accept="image/*"
                  multiple
                />
                <Flex direction="column" align="center" justify="center" py={5}>
                  <FiUpload size={30} color="gray" />
                  <Text mt={2}>Click to upload or drag and drop</Text>
                  <Text fontSize="xs" color="gray.500">
                    JPG, PNG, or GIF up to 5MB each
                  </Text>
                </Flex>
              </Box>
              
              {/* Image Previews */}
              {images.length > 0 && (
                <Grid templateColumns="repeat(3, 1fr)" gap={3} mt={4}>
                  {images.map((image, index) => (
                    <GridItem key={index} position="relative">
                      <Image
                        src={image.preview}
                        alt={`Preview ${index + 1}`}
                        borderRadius="md"
                        boxSize="100px"
                        objectFit="cover"
                      />
                      <IconButton
                        icon={<FiX />}
                        size="xs"
                        colorScheme="red"
                        position="absolute"
                        top={1}
                        right={1}
                        onClick={() => removeImage(index)}
                        aria-label="Remove image"
                      />
                    </GridItem>
                  ))}
                </Grid>
              )}
              
              <FormHelperText>
                Upload images to help describe the issue (optional)
              </FormHelperText>
            </FormControl>
            
            <Flex justify="flex-end" mt={4}>
              <Button 
                variant="outline" 
                mr={3} 
                onClick={() => navigate('/admin/issues')}
              >
                Cancel
              </Button>
              <Button
                colorScheme="blue"
                type="submit"
                isLoading={isSubmitting}
                loadingText="Creating..."
              >
                Submit Issue
              </Button>
            </Flex>
          </Stack>
        </Box>
      </Container>
    </AdminLayout>
  );
};

export default CreateIssue;
