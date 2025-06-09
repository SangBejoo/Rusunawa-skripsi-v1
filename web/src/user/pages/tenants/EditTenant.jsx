import React, { useState, useEffect } from 'react';
import {
  Box,
  Button,
  Container,
  Divider,
  Flex,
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
  Switch,
  FormHelperText,
} from '@chakra-ui/react';
import { ChevronRightIcon } from '@chakra-ui/icons';
import { useParams, useNavigate, Link as RouterLink } from 'react-router-dom';
import AdminLayout from '../../components/layout/AdminLayout';
import tenantService from '../../services/tenantService';

const EditTenant = () => {
  const { tenantId } = useParams();
  const navigate = useNavigate();
  const toast = useToast();
  
  const [formData, setFormData] = useState({
    name: '',
    email: '',
    phone: '',
    gender: '',
    address: '',
    nim: '',
    tenantType: '',
    isVerified: false,
  });
  
  const [errors, setErrors] = useState({});
  const [isLoading, setIsLoading] = useState(true);
  const [isSubmitting, setIsSubmitting] = useState(false);
  const [error, setError] = useState(null);
  
  // Fetch tenant data on component mount
  useEffect(() => {
    const fetchTenant = async () => {
      try {
        const response = await tenantService.getTenantById(tenantId);
        const tenant = response.data;
        
        setFormData({
          name: tenant.name || '',
          email: tenant.email || '',
          phone: tenant.phone || '',
          gender: tenant.gender || '',
          address: tenant.address || '',
          nim: tenant.nim || '',
          tenantType: tenant.tenantType || '',
          isVerified: tenant.isVerified || false,
        });
        
        setError(null);
      } catch (err) {
        console.error('Error fetching tenant:', err);
        setError(err.message || 'Failed to load tenant data');
        toast({
          title: 'Error',
          description: 'Failed to load tenant data',
          status: 'error',
          duration: 3000,
          isClosable: true,
        });
      } finally {
        setIsLoading(false);
      }
    };
    
    fetchTenant();
  }, [tenantId, toast]);
  
  const handleChange = (e) => {
    const { name, value } = e.target;
    setFormData((prev) => ({ ...prev, [name]: value }));
    
    // Clear error when field is edited
    if (errors[name]) {
      setErrors((prev) => ({ ...prev, [name]: null }));
    }
  };
  
  const handleSwitchChange = (e) => {
    const { name, checked } = e.target;
    setFormData((prev) => ({ ...prev, [name]: checked }));
  };
  
  const validateForm = () => {
    const newErrors = {};
    
    if (!formData.name.trim()) {
      newErrors.name = 'Name is required';
    }
    
    if (!formData.email.trim()) {
      newErrors.email = 'Email is required';
    } else if (!/\S+@\S+\.\S+/.test(formData.email)) {
      newErrors.email = 'Email is invalid';
    }
    
    if (!formData.gender) {
      newErrors.gender = 'Gender is required';
    }
    
    if (!formData.tenantType) {
      newErrors.tenantType = 'Tenant type is required';
    }
    
    if (formData.tenantType === 'student' && !formData.nim.trim()) {
      newErrors.nim = 'Student ID (NIM) is required for students';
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
      await tenantService.updateTenant(tenantId, formData);
      
      toast({
        title: 'Success',
        description: 'Tenant information updated successfully',
        status: 'success',
        duration: 3000,
        isClosable: true,
      });
      
      navigate(`/admin/tenants/${tenantId}`);
    } catch (err) {
      console.error('Error updating tenant:', err);
      toast({
        title: 'Error',
        description: err.message || 'Failed to update tenant',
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
          <Heading mt={4} size="md">Loading tenant data...</Heading>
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
            <BreadcrumbLink as={RouterLink} to="/admin/tenants">Tenants</BreadcrumbLink>
          </BreadcrumbItem>
          <BreadcrumbItem>
            <BreadcrumbLink as={RouterLink} to={`/admin/tenants/${tenantId}`}>Tenant Details</BreadcrumbLink>
          </BreadcrumbItem>
          <BreadcrumbItem isCurrentPage>
            <BreadcrumbLink>Edit</BreadcrumbLink>
          </BreadcrumbItem>
        </Breadcrumb>
        
        <Heading size="lg" mb={6}>Edit Tenant</Heading>
        
        {error && (
          <Alert status="error" mb={6} borderRadius="md">
            <AlertIcon />
            {error}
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
            <FormControl isRequired isInvalid={errors.name}>
              <FormLabel>Full Name</FormLabel>
              <Input
                name="name"
                value={formData.name}
                onChange={handleChange}
                placeholder="Enter full name"
              />
              <FormErrorMessage>{errors.name}</FormErrorMessage>
            </FormControl>
            
            <FormControl isRequired isInvalid={errors.email}>
              <FormLabel>Email</FormLabel>
              <Input
                name="email"
                type="email"
                value={formData.email}
                onChange={handleChange}
                placeholder="Enter email"
              />
              <FormErrorMessage>{errors.email}</FormErrorMessage>
            </FormControl>
            
            <FormControl>
              <FormLabel>Phone</FormLabel>
              <Input
                name="phone"
                value={formData.phone}
                onChange={handleChange}
                placeholder="Enter phone number"
              />
            </FormControl>
            
            <FormControl isRequired isInvalid={errors.gender}>
              <FormLabel>Gender</FormLabel>
              <Select
                name="gender"
                value={formData.gender}
                onChange={handleChange}
                placeholder="Select gender"
              >
                <option value="L">Male</option>
                <option value="P">Female</option>
              </Select>
              <FormErrorMessage>{errors.gender}</FormErrorMessage>
            </FormControl>
            
            <FormControl>
              <FormLabel>Address</FormLabel>
              <Textarea
                name="address"
                value={formData.address}
                onChange={handleChange}
                placeholder="Enter address"
              />
            </FormControl>
            
            <FormControl isRequired isInvalid={errors.tenantType}>
              <FormLabel>Tenant Type</FormLabel>
              <Select
                name="tenantType"
                value={formData.tenantType}
                onChange={handleChange}
                placeholder="Select tenant type"
              >
                <option value="mahasiswa">Student</option>
                <option value="non-mahasiswa">Non-Student</option>
              </Select>
              <FormErrorMessage>{errors.tenantType}</FormErrorMessage>
            </FormControl>
            
            <FormControl isInvalid={errors.nim}>
              <FormLabel>Student ID (NIM)</FormLabel>
              <Input
                name="nim"
                value={formData.nim}
                onChange={handleChange}
                placeholder="Enter student ID number"
                isDisabled={formData.tenantType !== 'mahasiswa'}
              />
              <FormHelperText>Required only for student tenants</FormHelperText>
              <FormErrorMessage>{errors.nim}</FormErrorMessage>
            </FormControl>
            
            <FormControl>
              <Flex align="center">
                <FormLabel htmlFor="isVerified" mb={0} mr={2}>
                  Verified Tenant
                </FormLabel>
                <Switch
                  id="isVerified"
                  name="isVerified"
                  isChecked={formData.isVerified}
                  onChange={handleSwitchChange}
                  colorScheme="green"
                />
              </Flex>
              <FormHelperText>
                Mark as verified if tenant has completed all required documentation
              </FormHelperText>
            </FormControl>
            
            <Divider my={2} />
            
            <Flex justify="flex-end">
              <Button 
                variant="outline" 
                mr={3} 
                onClick={() => navigate(`/admin/tenants/${tenantId}`)}
              >
                Cancel
              </Button>
              <Button
                colorScheme="blue"
                type="submit"
                isLoading={isSubmitting}
                loadingText="Updating..."
              >
                Update Tenant
              </Button>
            </Flex>
          </Stack>
        </Box>
      </Container>
    </AdminLayout>
  );
};

export default EditTenant;
