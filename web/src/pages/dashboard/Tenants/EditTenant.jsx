import React, { useState, useEffect } from 'react';
import {
  Box,
  Button,
  FormControl,
  FormLabel,
  Input,
  Select,
  Heading,
  useToast,
  Spinner,
  Alert,
  AlertIcon,
  VStack,
  HStack,
} from '@chakra-ui/react';
import { useParams, useNavigate } from 'react-router-dom';
import { ArrowBackIcon } from '@chakra-ui/icons';
import DashboardLayout from '../../../components/layout/DashboardLayout';
import tenantService from '../../../services/tenantService';

const EditTenant = () => {
  const { id } = useParams();
  const navigate = useNavigate();
  const toast = useToast();
  
  const [tenant, setTenant] = useState(null);
  const [loading, setLoading] = useState(true);
  const [saving, setSaving] = useState(false);
  const [error, setError] = useState(null);
  const [formData, setFormData] = useState({
    name: '',
    email: '',
    phone: '',
    address: '',
    tenant_type: '',
    gender: '',
    nim: ''
  });
  
  useEffect(() => {
    fetchTenant();
  }, [id]);
  
  const fetchTenant = async () => {
    try {
      setLoading(true);
      const response = await tenantService.getTenant(id);
      const tenantData = response.tenant;
      
      setTenant(tenantData);
      setFormData({
        name: tenantData.name || '',
        email: tenantData.email || '',
        phone: tenantData.phone || '',
        address: tenantData.address || '',
        tenant_type: tenantData.tenant_type || '',
        gender: tenantData.gender || '',
        nim: tenantData.nim || ''
      });
      
      setError(null);
    } catch (error) {
      console.error('Failed to fetch tenant:', error);
      setError('Failed to load tenant information. Please try again.');
    } finally {
      setLoading(false);
    }
  };
  
  const handleChange = (e) => {
    const { name, value } = e.target;
    setFormData(prev => ({
      ...prev,
      [name]: value
    }));
  };
  
  const handleSubmit = async (e) => {
    e.preventDefault();
    
    try {
      setSaving(true);
      const updatedData = {
        full_name: formData.name,
        email: formData.email,
        phone: formData.phone,
        address: formData.address,
        typeId: getTypeId(formData.tenant_type),
        gender: formData.gender,
        nim: formData.nim
      };
      
      await tenantService.updateTenant(id, updatedData);
      
      toast({
        title: 'Tenant updated',
        description: 'Tenant information has been successfully updated.',
        status: 'success',
        duration: 3000,
        isClosable: true,
      });
      
      navigate(`/admin/tenants/view/${id}`);
    } catch (error) {
      toast({
        title: 'Error',
        description: error.message || 'Failed to update tenant information',
        status: 'error',
        duration: 5000,
        isClosable: true,
      });
    } finally {
      setSaving(false);
    }
  };
    // Helper function to convert tenant_type string to typeId
  const getTypeId = (tenantType) => {
    switch (tenantType) {
      case 'mahasiswa': return 1;
      case 'non_mahasiswa': return 2;
      default: return 2;
    }
  };
  
  if (loading) {
    return (
      <DashboardLayout>
        <Box p={4} textAlign="center">
          <Spinner size="xl" />
        </Box>
      </DashboardLayout>
    );
  }
  
  if (error) {
    return (
      <DashboardLayout>
        <Box p={4}>
          <Alert status="error" mb={4}>
            <AlertIcon />
            {error}
          </Alert>
          <Button onClick={() => navigate('/admin/tenants')} leftIcon={<ArrowBackIcon />}>
            Back to Tenants
          </Button>
        </Box>
      </DashboardLayout>
    );
  }
  
  return (
    <DashboardLayout>
      <Box p={4}>
        <Button 
          leftIcon={<ArrowBackIcon />} 
          onClick={() => navigate(`/admin/tenants/view/${id}`)} 
          mb={6}
          variant="outline"
        >
          Back to Tenant Details
        </Button>
        
        <Heading as="h1" size="lg" mb={6}>Edit Tenant</Heading>
        
        <Box as="form" onSubmit={handleSubmit} maxW="800px">
          <VStack spacing={4} align="start">
            <FormControl isRequired>
              <FormLabel>Name</FormLabel>
              <Input 
                name="name" 
                value={formData.name} 
                onChange={handleChange} 
              />
            </FormControl>
            
            <FormControl isRequired>
              <FormLabel>Email</FormLabel>
              <Input 
                name="email" 
                type="email" 
                value={formData.email} 
                onChange={handleChange} 
              />
            </FormControl>
            
            <FormControl>
              <FormLabel>Phone</FormLabel>
              <Input 
                name="phone" 
                value={formData.phone} 
                onChange={handleChange} 
              />
            </FormControl>
            
            <FormControl>
              <FormLabel>Address</FormLabel>
              <Input 
                name="address" 
                value={formData.address} 
                onChange={handleChange} 
              />
            </FormControl>
            
            <FormControl isRequired>
              <FormLabel>Tenant Type</FormLabel>
              <Select 
                name="tenant_type" 
                value={formData.tenant_type} 
                onChange={handleChange}
              >                <option value="mahasiswa">Mahasiswa</option>
                <option value="non_mahasiswa">Non-Mahasiswa</option>
              </Select>
            </FormControl>
            
            <FormControl isRequired>
              <FormLabel>Gender</FormLabel>
              <Select 
                name="gender" 
                value={formData.gender} 
                onChange={handleChange}
              >
                <option value="P">Perempuan</option>
                <option value="L">Laki-laki</option>
              </Select>
            </FormControl>
            
            <FormControl>
              <FormLabel>NIM (Student ID)</FormLabel>
              <Input 
                name="nim" 
                value={formData.nim} 
                onChange={handleChange} 
                isDisabled={formData.tenant_type === 'non_mahasiswa'}
              />
            </FormControl>
            
            <HStack spacing={4} mt={6} w="100%">
              <Button 
                colorScheme="brand" 
                type="submit" 
                isLoading={saving}
                loadingText="Saving"
              >
                Save Changes
              </Button>
              <Button 
                variant="outline" 
                onClick={() => navigate(`/admin/tenants/view/${id}`)}
              >
                Cancel
              </Button>
            </HStack>
          </VStack>
        </Box>
      </Box>
    </DashboardLayout>
  );
};

export default EditTenant;
