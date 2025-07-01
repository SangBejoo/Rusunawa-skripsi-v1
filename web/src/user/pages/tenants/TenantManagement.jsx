import React, { useState, useEffect } from 'react';
import {
  Box,
  Button,
  Card,
  CardBody,
  Heading,
  Text,
  VStack,
  HStack,
  Table,
  Thead,
  Tbody,
  Tr,
  Th,
  Td,
  Badge,
  Avatar,
  IconButton,
  Menu,
  MenuButton,
  MenuList,
  MenuItem,
  InputGroup,
  InputLeftElement,
  Input,
  Select,
  Flex,
  Skeleton,
  Alert,
  AlertIcon,
  useDisclosure,
  useToast,
  Tabs,
  TabList,
  TabPanels,
  Tab,
  TabPanel,
  Grid,
  Divider,
  Icon
} from '@chakra-ui/react';
import {
  FiSearch,
  FiFilter,
  FiMoreVertical,
  FiEye,
  FiEdit,
  FiTrash2,
  FiPlus,
  FiDownload,
  FiMapPin,
  FiUser,
  FiPhone,
  FiMail,
  FiHome,
  FiCalendar,
  FiCreditCard,
  FiFileText
} from 'react-icons/fi';
import AdminLayout from '../../components/layout/AdminLayout';
import TenantDetailModal from '../../components/modals/TenantDetailModal';
import tenantService from '../../services/tenantService';
import roomService from '../../services/roomService';

const TenantManagement = () => {
  const [tenants, setTenants] = useState([]);
  const [rooms, setRooms] = useState([]);
  const [invoicesData, setInvoicesData] = useState({}); // Store invoice data by tenant ID
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState(null);
  const [selectedTenant, setSelectedTenant] = useState(null);
  const [tenantsEnhanced, setTenantsEnhanced] = useState(false);const [filters, setFilters] = useState({
    search: '',
    type: '',
    status: '',
    gender: '',
    distanceRange: '',
    sortBy: 'distance_to_campus',
    sortOrder: 'asc'
  });
  const [pagination, setPagination] = useState({
    page: 1,
    limit: 10,
    total: 0
  });

  const { isOpen, onOpen, onClose } = useDisclosure();
  const toast = useToast();  useEffect(() => {
    // First fetch rooms, then tenants, then invoices
    const loadData = async () => {
      await fetchRooms();
      await fetchTenants();
      await fetchAllInvoices();
    };
    loadData();
  }, [filters, pagination.page]);  // Re-process tenants when rooms or invoices data changes
  useEffect(() => {
    if (rooms.length > 0 && tenants.length > 0 && !tenantsEnhanced) {
      console.log('Rooms and tenants loaded, enhancing data...');
      enhanceTenantData();
      setTenantsEnhanced(true);
    }
  }, [rooms, tenants, invoicesData, tenantsEnhanced]);
  const fetchRooms = async () => {
    try {
      const response = await roomService.getRooms();
      const roomsList = response?.rooms || response?.data?.rooms || [];
      console.log('Rooms fetched:', roomsList);
      console.log('Room occupants details:', roomsList.map(room => ({
        roomId: room.roomId,
        name: room.name,
        occupants: room.occupants
      })));
      setRooms(roomsList);
    } catch (err) {
      console.error('Error fetching rooms:', err);
    }
  };
  const enhanceTenantData = () => {
    if (tenants.length === 0 || rooms.length === 0) return;
    
    console.log('Enhancing tenant data with room assignments and invoice statistics...');
    const enhancedTenants = tenants.map(tenant => {
      const tenantId = tenant.tenant_id || tenant.tenantId;
      console.log(`Processing tenant ${tenantId} (${tenant.name || tenant.user?.fullName})`);
      
      // Find room where this tenant is an occupant
      const assignedRoom = rooms.find(room => 
        room.occupants?.some(occupant => {
          const match = occupant.tenantId === tenantId && occupant.status === 'approved';
          console.log(`  Checking room ${room.roomId} (${room.name}), occupant ${occupant.tenantId}, status ${occupant.status}, match: ${match}`);
          return match;
        })
      );
      
      console.log(`  Tenant ${tenantId} assigned room:`, assignedRoom ? `${assignedRoom.roomId} (${assignedRoom.name})` : 'None');
      
      // Get the occupant details for additional info
      const occupantDetails = assignedRoom?.occupants?.find(occupant => 
        occupant.tenantId === tenantId && 
        occupant.status === 'approved'
      );
      
      // Calculate invoice-based statistics
      const tenantInvoices = invoicesData[tenantId] || [];
      console.log(`  Processing ${tenantInvoices.length} invoices for tenant ${tenantId}`);
      
      let totalPaid = 0;
      let outstandingBalance = 0;
      
      tenantInvoices.forEach(invoice => {
        const amount = parseFloat(invoice.amount) || 0;
        if (invoice.status === 'paid') {
          totalPaid += amount;
        } else if (invoice.status === 'unpaid' || invoice.status === 'pending') {
          outstandingBalance += amount;
        }
        console.log(`    Invoice ${invoice.invoice_id}: amount=${amount}, status=${invoice.status}`);
      });
      
      console.log(`  Tenant ${tenantId} financial summary: totalPaid=${totalPaid}, outstanding=${outstandingBalance}`);
      
      return {
        ...tenant,
        current_room: assignedRoom ? {
          ...assignedRoom,
          number: assignedRoom.name,
          type: assignedRoom.classification?.name || 'Standard',
          occupant_details: occupantDetails
        } : null,
        computed_status: assignedRoom ? 'active' : (tenant.status || 'inactive'),
        // Add invoice-based financial data
        financial_summary: {
          total_paid: totalPaid,
          outstanding_balance: outstandingBalance,
          total_invoices: tenantInvoices.length,
          paid_invoices: tenantInvoices.filter(inv => inv.status === 'paid').length,
          unpaid_invoices: tenantInvoices.filter(inv => inv.status === 'unpaid' || inv.status === 'pending').length
        }
      };
    });
    
    setTenants(enhancedTenants);
    console.log('Enhanced tenants with room info and financial data:', enhancedTenants?.[0]);
  };
  const fetchTenants = async () => {
    try {
      setLoading(true);      const params = {
        page: pagination.page,
        limit: pagination.limit,
        search: filters.search,
        type: filters.type,
        status: filters.status,
        gender: filters.gender,
        distance_range: filters.distanceRange,
        sort_by: filters.sortBy,
        sort_order: filters.sortOrder
      };      const response = await tenantService.getTenants(params);
      console.log('Tenants API response:', response);      // Handle response structure - extract tenants array properly
      const tenantsList = response?.tenants || response?.data?.tenants || [];
        // Store basic tenant data first
      setTenants(tenantsList);
      setTenantsEnhanced(false); // Reset enhancement flag
      
      // Fetch invoices for the loaded tenants
      if (tenantsList.length > 0) {
        await fetchInvoicesForTenants(tenantsList);
      }
      
      // If rooms are already loaded, enhance the data immediately
      if (rooms.length > 0) {
        setTimeout(() => {
          enhanceTenantData();
          setTenantsEnhanced(true);
        }, 100);
      }
      
      setPagination(prev => ({
        ...prev,
        total: response.total || response?.data?.total || 0
      }));
      setError(null);
    } catch (err) {
      setError(err.message);
      console.error('Error fetching tenants:', err);
    } finally {
      setLoading(false);
    }
  };  const fetchInvoicesForTenants = async (tenantsList = tenants) => {
    if (tenantsList.length === 0) return;
    
    try {
      console.log('Fetching invoices for tenants:', tenantsList.length);
      const invoicesMap = {};
      
      // Fetch invoices for each tenant
      await Promise.all(
        tenantsList.map(async (tenant) => {
          const tenantId = tenant.tenant_id || tenant.tenantId;
          if (tenantId) {
            try {
              const invoiceResponse = await tenantService.getTenantInvoices(tenantId);
              const invoices = invoiceResponse?.invoices || invoiceResponse?.data?.invoices || [];
              invoicesMap[tenantId] = invoices;
              console.log(`Invoices for tenant ${tenantId}:`, invoices);
            } catch (error) {
              console.error(`Error fetching invoices for tenant ${tenantId}:`, error);
              invoicesMap[tenantId] = [];
            }
          }
        })
      );
      
      setInvoicesData(invoicesMap);
      console.log('All invoices fetched:', invoicesMap);
    } catch (error) {
      console.error('Error fetching invoices:', error);
    }
  };

  const fetchAllInvoices = async () => {
    return fetchInvoicesForTenants(tenants);
  };

  const handleViewDetails = async (tenantId) => {
    try {
      console.log('Attempting to fetch tenant details for ID:', tenantId);
      
      // Fetch tenant details
      const tenantResponse = await tenantService.getTenantById(tenantId);
      console.log('Received tenant API response:', tenantResponse);
      
      // Extract tenant data from the response structure
      const tenantDetails = tenantResponse?.tenant || tenantResponse;      // Fetch additional tenant data (documents, payments, bookings)
      console.log('Fetching additional data for tenant:', tenantId);
        // Try to fetch payments directly first to debug
      try {
        console.log('Attempting direct payment fetch...');
        const directPaymentResponse = await tenantService.getTenantPaymentHistory(tenantId);
        console.log('Direct payment response:', directPaymentResponse);
        
        // Also try a direct axios call to double-check
        const api = (await import('../../utils/apiClient')).default;
        const axiosResponse = await api.get(`/tenants/${tenantId}/payments`);
        console.log('Direct axios payment response:', axiosResponse.data);
      } catch (directError) {
        console.error('Direct payment fetch failed:', directError);
      }
      
      const [documentsResponse, paymentsResponse, bookingsResponse] = await Promise.allSettled([
        tenantService.getTenantDocuments(tenantId),
        tenantService.getTenantPaymentHistory(tenantId),
        tenantService.getTenantBookings(tenantId)
      ]);
        console.log('Documents response:', documentsResponse);
      console.log('Payments response:', paymentsResponse);
      console.log('Bookings response:', bookingsResponse);
      
      // Log any API failures
      if (documentsResponse.status === 'rejected') {
        console.error('Documents API failed:', documentsResponse.reason);
      }
      if (paymentsResponse.status === 'rejected') {
        console.error('Payments API failed:', paymentsResponse.reason);
      }
      if (bookingsResponse.status === 'rejected') {
        console.error('Bookings API failed:', bookingsResponse.reason);
      }
        // Find assigned room
      const assignedRoom = rooms.find(room => 
        room.occupants?.some(occupant => 
          occupant.tenantId === tenantId && 
          occupant.status === 'approved'
        )
      );
      
      // Get the occupant details for additional info
      const occupantDetails = assignedRoom?.occupants?.find(occupant => 
        occupant.tenantId === tenantId && 
        occupant.status === 'approved'
      );
        // Enhance tenant details with additional information
      const enhancedTenantDetails = {
        ...tenantDetails,
        current_room: assignedRoom ? {
          ...assignedRoom,
          number: assignedRoom.name,
          type: assignedRoom.classification?.name || 'Standard',
          occupant_details: occupantDetails
        } : null,
        computed_status: assignedRoom ? 'active' : (tenantDetails.status || 'inactive'),        documents: documentsResponse.status === 'fulfilled' ? 
          (documentsResponse.value?.documents || documentsResponse.value?.data?.documents || []) : [],
        payments: paymentsResponse.status === 'fulfilled' ? 
          (paymentsResponse.value?.payments || paymentsResponse.value?.data?.payments || []) : [],
        bookings: bookingsResponse.status === 'fulfilled' ? 
          (bookingsResponse.value?.bookings || bookingsResponse.value?.data?.bookings || []) : []
      };
      
      console.log('Extracted payments array:', enhancedTenantDetails.payments);
      console.log('Extracted bookings array:', enhancedTenantDetails.bookings);
      console.log('Extracted documents array:', enhancedTenantDetails.documents);
      
      console.log('Enhanced tenant details:', enhancedTenantDetails);
      
      setSelectedTenant(enhancedTenantDetails);
      onOpen();
    } catch (err) {
      console.error('Error fetching tenant details:', err);
      toast({
        title: 'Error',
        description: err.message,
        status: 'error',
        duration: 5000,
        isClosable: true,
      });
    }
  };

  const handleUpdateTenant = async (tenantId, updateData) => {
    try {
      await tenantService.updateTenant(tenantId, updateData);
      toast({
        title: 'Success',
        description: 'Tenant updated successfully',
        status: 'success',
        duration: 3000,
        isClosable: true,
      });
      fetchTenants();
      onClose();
    } catch (err) {
      toast({
        title: 'Error',
        description: err.message,
        status: 'error',
        duration: 5000,
        isClosable: true,
      });
    }
  };

  const handleDeleteTenant = async (tenantId) => {
    if (window.confirm('Are you sure you want to delete this tenant?')) {
      try {
        await tenantService.deleteTenant(tenantId);
        toast({
          title: 'Success',
          description: 'Tenant deleted successfully',
          status: 'success',
          duration: 3000,
          isClosable: true,
        });
        fetchTenants();
      } catch (err) {
        toast({
          title: 'Error',
          description: err.message,
          status: 'error',
          duration: 5000,
          isClosable: true,
        });
      }
    }
  };

  // Export tenants as CSV
  const handleExport = () => {
    if (!tenants || tenants.length === 0) {
      alert('No tenant data to export.');
      return;
    }
    // Define CSV headers
    const headers = [
      'ID', 'Name', 'Email', 'Phone', 'Type', 'Status', 'Room', 'Total Payments', 'Outstanding Balance'
    ];
    // Map tenants to CSV rows
    const rows = tenants.map(tenant => [
      tenant.tenant_id || tenant.tenantId || '',
      tenant.name || tenant.user?.fullName || '',
      tenant.email || tenant.user?.email || '',
      tenant.phone || '',
      tenant.type || tenant.tenantType?.name || '',
      tenant.computed_status || tenant.status || '',
      tenant.current_room?.number || '',
      tenant.financial_summary?.total_paid || 0,
      tenant.financial_summary?.outstanding_balance || 0
    ]);
    // Build CSV string
    const csvContent = [headers, ...rows]
      .map(row => row.map(field => `"${String(field).replace(/"/g, '""')}"`).join(','))
      .join('\r\n');
    // Download as file
    const blob = new Blob([csvContent], { type: 'text/csv' });
    const url = URL.createObjectURL(blob);
    const a = document.createElement('a');
    a.href = url;
    a.download = 'tenants_export.csv';
    document.body.appendChild(a);
    a.click();
    document.body.removeChild(a);
    URL.revokeObjectURL(url);
  };

  const getStatusColor = (status) => {
    switch (status) {
      case 'active': return 'green';
      case 'inactive': return 'gray';
      case 'pending': return 'yellow';
      case 'suspended': return 'red';
      default: return 'gray';
    }
  };
  const getTypeColor = (type) => {
    switch (type) {
      case 'mahasiswa': return 'blue';
      case 'non_mahasiswa': return 'purple';
      default: return 'gray';
    }
  };

  const getDistanceColor = (distance) => {
    if (!distance) return 'gray';
    const dist = parseFloat(distance);
    if (dist > 20) return 'green';  // Far distances are now high priority (green)
    if (dist > 10) return 'yellow'; // Medium-far distances are medium priority
    if (dist > 5) return 'orange';  // Medium-close distances are lower priority
    return 'red';                  // Closest distances are lowest priority (red)
  };

  const getDistanceCategory = (distance) => {
    if (!distance) return 'Unknown';
    const dist = parseFloat(distance);
    if (dist > 20) return 'Far - High Priority';
    if (dist > 10) return 'Medium Distance - Medium Priority';
    if (dist > 5) return 'Close - Low Priority';
    return 'Very Close - Lowest Priority';
  };

  const formatDistance = (distance) => {
    if (!distance) return 'N/A';
    const dist = parseFloat(distance);
    return `${dist.toFixed(1)} km`;
  };

  if (error) {
    return (
      <AdminLayout>
        <Alert status="error" borderRadius="lg">
          <AlertIcon />
          {error}
        </Alert>
      </AdminLayout>
    );
  }

  return (
    <AdminLayout>
      <VStack spacing={6} align="stretch">
        {/* Page Header */}
        <Flex justify="space-between" align="center">
          <VStack align="flex-start" spacing={1}>
            <Heading size="lg">Manajemen Penghuni</Heading>
            <Text color="gray.600">
              Kelola seluruh penghuni dan informasi mereka - diurutkan berdasarkan jarak ke kampus
            </Text>
          </VStack>
          <HStack spacing={3}>
            <Button leftIcon={<FiDownload />} variant="outline" onClick={handleExport}>
              Ekspor
            </Button>
            {/* Removed Add Tenant button */}
          </HStack>
        </Flex>
        {/* Filters */}
        <Card>
          <CardBody>
            <VStack spacing={4}>
              {/* Primary Distance Filter */}
              <Box w="full">
                <Text fontWeight="semibold" mb={2} color="blue.600">
                  <Icon as={FiMapPin} mr={2} />
                  Filter Jarak ke Kampus
                </Text>
                <Grid templateColumns={{ base: '1fr', md: 'repeat(3, 1fr)' }} gap={4}>
                  <Select
                    placeholder="Semua Jarak"
                    value={filters.distanceRange}
                    onChange={(e) => setFilters(prev => ({ ...prev, distanceRange: e.target.value }))}
                    borderColor="blue.300"
                    _focus={{ borderColor: "blue.500" }}
                  >
                    <option value="0-5">0-5 km (Sangat Dekat)</option>
                    <option value="5-10">5-10 km (Dekat)</option>
                    <option value="10-20">10-20 km (Sedang)</option>
                    <option value="20-50">20-50 km (Jauh)</option>
                    <option value="50+">50+ km (Sangat Jauh)</option>
                  </Select>
                  <Select
                    value={filters.sortBy}
                    onChange={(e) => setFilters(prev => ({ ...prev, sortBy: e.target.value }))}
                    borderColor="blue.300"
                  >
                    <option value="distance_to_campus">Urutkan berdasarkan Jarak</option>
                    <option value="name">Urutkan berdasarkan Nama</option>
                    <option value="created_at">Urutkan berdasarkan Tanggal Gabung</option>
                    <option value="status">Urutkan berdasarkan Status</option>
                  </Select>
                  <Select
                    value={filters.sortOrder}
                    onChange={(e) => setFilters(prev => ({ ...prev, sortOrder: e.target.value }))}
                    borderColor="blue.300"
                  >
                    <option value="asc">Naik</option>
                    <option value="desc">Turun</option>
                  </Select>
                </Grid>
              </Box>
              <Divider />
              {/* Secondary Filters */}
              <Box w="full">
                <Text fontWeight="semibold" mb={2} color="gray.600">Filter Tambahan</Text>
                <Grid templateColumns={{ base: '1fr', md: 'repeat(4, 1fr)' }} gap={4}>
                  <InputGroup>
                    <InputLeftElement pointerEvents="none">
                      <FiSearch color="gray.400" />
                    </InputLeftElement>
                    <Input
                      placeholder="Cari nama, email, NIM..."
                      value={filters.search}
                      onChange={(e) => setFilters(prev => ({ ...prev, search: e.target.value }))}
                    />
                  </InputGroup>
                  <Select
                    placeholder="Semua Tipe"
                    value={filters.type}
                    onChange={(e) => setFilters(prev => ({ ...prev, type: e.target.value }))}
                  >
                    <option value="mahasiswa">Mahasiswa</option>
                    <option value="non_mahasiswa">Non-Mahasiswa</option>
                  </Select>
                  <Select
                    placeholder="Semua Status"
                    value={filters.status}
                    onChange={(e) => setFilters(prev => ({ ...prev, status: e.target.value }))}
                  >
                    <option value="active">Aktif</option>
                    <option value="inactive">Tidak Aktif</option>
                    <option value="pending">Menunggu</option>
                    <option value="suspended">Ditangguhkan</option>
                  </Select>
                  <Select
                    placeholder="Semua Gender"
                    value={filters.gender}
                    onChange={(e) => setFilters(prev => ({ ...prev, gender: e.target.value }))}
                  >
                    <option value="male">Laki-laki</option>
                    <option value="female">Perempuan</option>
                  </Select>
                </Grid>
              </Box>
            </VStack>
          </CardBody>
        </Card>
        {/* Tenants Table */}
        <Card>
          <CardBody p={0}>
            <Box overflowX="auto">
              <Table variant="simple">
                <Thead bg="gray.50">
                  <Tr>
                    <Th>Penghuni</Th>
                    <Th>Tipe</Th>
                    <Th>Kontak</Th>
                    <Th cursor="pointer">
                      <HStack spacing={1}>
                        <Icon as={FiMapPin} />
                        <Text>Jarak ke Kampus</Text>
                      </HStack>
                    </Th>
                    <Th>Kamar</Th>
                    <Th>Keuangan</Th>
                    <Th>Status</Th>
                    <Th>Aksi</Th>
                  </Tr>
                </Thead>
                {/* Table Body */}
                <Tbody>
                  {tenants.length > 0 ? (
                    tenants.map((tenant) => (
                      <Tr key={tenant.tenant_id || tenant.tenantId}>
                        <Td>
                          <HStack spacing={3}>
                            <Avatar
                              size="sm"
                              name={tenant.name || tenant.user?.fullName}
                              src={tenant.profile_picture}
                            />
                            <VStack align="flex-start" spacing={0}>
                              <Text fontWeight="medium">{String(tenant.name || tenant.user?.fullName || 'N/A')}</Text>
                              <Text fontSize="sm" color="gray.500">
                                ID: {String(tenant.tenant_id || tenant.tenantId || 'N/A')}
                              </Text>
                              {(tenant.nim) && (
                                <Text fontSize="xs" color="blue.500">
                                  NIM: {String(tenant.nim)}
                                </Text>
                              )}
                            </VStack>
                          </HStack>
                        </Td>
                        <Td>
                          <VStack align="flex-start" spacing={1}>
                            <Badge colorScheme={getTypeColor(tenant.type || tenant.tenantType?.name)}>
                              {(tenant.type === 'mahasiswa' || tenant.tenantType?.name === 'mahasiswa') ? 'Mahasiswa' : 'Non-Mahasiswa'}
                            </Badge>
                            {/* Show additional info for students */}
                            {(tenant.type === 'mahasiswa' || tenant.tenantType?.name === 'mahasiswa') && (
                              <>
                                {tenant.jurusan && (
                                  <Text fontSize="xs" color="blue.600" fontWeight="medium">
                                    📚 {tenant.jurusan}
                                  </Text>
                                )}
                                {tenant.isAfirmasi !== undefined && (
                                  <Badge 
                                    size="sm" 
                                    colorScheme={tenant.isAfirmasi ? "orange" : "gray"}
                                    variant="subtle"
                                  >
                                    {tenant.isAfirmasi ? "🎯 Afirmasi" : "Reguler"}
                                  </Badge>
                                )}
                              </>
                            )}
                          </VStack>
                        </Td>
                        <Td>
                          <VStack align="flex-start" spacing={1}>
                            <HStack spacing={1}>
                              <FiMail size={12} />
                              <Text fontSize="sm">{String(tenant.email || tenant.user?.email || 'N/A')}</Text>
                            </HStack>
                            <HStack spacing={1}>
                              <FiPhone size={12} />
                              <Text fontSize="sm">{String(tenant.phone || 'N/A')}</Text>
                            </HStack>
                          </VStack>
                        </Td>
                        <Td>
                          <HStack spacing={2}>
                            <Icon as={FiMapPin} color={`${getDistanceColor(tenant.distanceToCampus)}.500`} />
                            <Badge 
                              colorScheme={getDistanceColor(tenant.distanceToCampus)}
                              variant="subtle"
                              fontSize="xs"
                              px={2}
                            >
                              {formatDistance(tenant.distanceToCampus)}
                            </Badge>
                          </HStack>
                        </Td>
                        <Td>
                          {tenant.current_room ? (
                            <VStack align="flex-start" spacing={0}>
                              <Text fontWeight="medium">
                                Kamar {tenant.current_room.number}
                              </Text>
                              <Text fontSize="xs" color="gray.500">
                                {tenant.current_room.type}
                              </Text>
                            </VStack>
                          ) : (
                            <Text color="gray.500">Belum ada kamar</Text>
                          )}
                        </Td>

                        {/* Financial Summary */}
                        <Td>
                          <VStack align="flex-start" spacing={1}>
                            <HStack spacing={1}>
                              <Icon as={FiCreditCard} color="green.500" boxSize={3} />
                              <Text fontSize="xs" color="green.600" fontWeight="medium">
                                Lunas: Rp {(tenant.financial_summary?.total_paid || 0).toLocaleString()}
                              </Text>
                            </HStack>
                            {tenant.financial_summary?.outstanding_balance > 0 && (
                              <HStack spacing={1}>
                                <Icon as={FiCreditCard} color="red.500" boxSize={3} />
                                <Text fontSize="xs" color="red.600" fontWeight="medium">
                                  Tagihan: Rp {tenant.financial_summary.outstanding_balance.toLocaleString()}
                                </Text>
                              </HStack>
                            )}
                            <Text fontSize="xs" color="gray.500">
                              {tenant.financial_summary?.total_invoices || 0} tagihan
                            </Text>
                          </VStack>
                        </Td>
                        <Td>
                          <Badge colorScheme={getStatusColor(tenant.computed_status || tenant.status)}>
                            {(() => {
                              const status = String(tenant.computed_status || tenant.status || 'Unknown');
                              if (status === 'active') return 'Aktif';
                              if (status === 'inactive') return 'Tidak Aktif';
                              if (status === 'pending') return 'Menunggu';
                              if (status === 'suspended') return 'Ditangguhkan';
                              return status;
                            })()}
                          </Badge>
                        </Td>
                        <Td>
                          <Menu>
                            <MenuButton
                              as={IconButton}
                              icon={<FiMoreVertical />}
                              variant="ghost"
                              size="sm"
                            />
                            <MenuList>
                              <MenuItem
                                icon={<FiEye />}
                                onClick={() => handleViewDetails(tenant.tenant_id || tenant.tenantId)}
                              >
                                Lihat Detail
                              </MenuItem>
                              {/* Edit and Delete actions removed as requested */}
                            </MenuList>
                          </Menu>
                        </Td>
                      </Tr>
                    ))
                  ) : (
                    <Tr>
                      <Td colSpan={7} textAlign="center" py={8}>
                        <Text color="gray.500">Tidak ada penghuni ditemukan</Text>
                      </Td>
                    </Tr>
                  )}
                </Tbody>
              </Table>
            </Box>
            {/* Pagination */}
            {!loading && tenants.length > 0 && (
              <Flex justify="space-between" align="center" p={4} borderTop="1px" borderColor="gray.200">
                <Text fontSize="sm" color="gray.600">
                  Menampilkan {((pagination.page - 1) * pagination.limit) + 1} sampai{' '}
                  {Math.min(pagination.page * pagination.limit, pagination.total)} dari{' '}
                  {pagination.total} hasil
                </Text>
                <HStack spacing={2}>
                  <Button
                    size="sm"
                    variant="outline"
                    isDisabled={pagination.page === 1}
                    onClick={() => setPagination(prev => ({ ...prev, page: prev.page - 1 }))}
                  >
                    Sebelumnya
                  </Button>
                  <Button
                    size="sm"
                    variant="outline"
                    isDisabled={pagination.page * pagination.limit >= pagination.total}
                    onClick={() => setPagination(prev => ({ ...prev, page: prev.page + 1 }))}
                  >
                    Berikutnya
                  </Button>
                </HStack>
              </Flex>
            )}
          </CardBody>
        </Card>
        {/* Tenant Detail Modal */}
        <TenantDetailModal
          isOpen={isOpen}
          onClose={onClose}
          tenant={selectedTenant}
          onUpdate={handleUpdateTenant}
        />
      </VStack>
    </AdminLayout>
  );
};

export default TenantManagement;
