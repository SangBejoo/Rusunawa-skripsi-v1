import React, { useState, useEffect } from 'react';
import {
  Box,
  Button,
  Container,
  Flex,
  Heading,
  Text,
  SimpleGrid,
  VStack,
  Checkbox,
  CheckboxGroup,
  RangeSlider,
  RangeSliderTrack,
  RangeSliderFilledTrack,
  RangeSliderThumb,
  HStack,
  Divider,
  Select,
  useColorModeValue,
  Spinner,
  Alert,
  AlertIcon,
  Input,
  InputGroup,
  InputLeftElement
} from '@chakra-ui/react';
import { FaSearch, FaFilter } from 'react-icons/fa';
import { useSearchParams } from 'react-router-dom';
import TenantLayout from '../../components/layout/TenantLayout';
import RoomCard from '../../components/room/RoomCard';
import roomService from '../../services/roomService';

const RoomListing = () => {
  const [searchParams, setSearchParams] = useSearchParams();
  const [rooms, setRooms] = useState([]);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState(null);
  const [filters, setFilters] = useState({
    classification: searchParams.get('classification') || '',
    rentalType: searchParams.get('rentalType') || '',
    minPrice: 0,
    maxPrice: 10000000,
    capacity: searchParams.get('capacity') || '',
    checkIn: searchParams.get('checkIn') || '',
    checkOut: searchParams.get('checkOut') || '',
    searchQuery: searchParams.get('q') || '',
  });

  const [priceRange, setPriceRange] = useState([0, 100]);
  const maxPriceValue = 10000000; // 10 million IDR

  useEffect(() => {
    fetchRooms();
  }, [searchParams]);

  const fetchRooms = async () => {
    setLoading(true);
    try {
      // Convert search params to API parameters
      const apiParams = {
        classification: searchParams.get('classification') || '',
        rental_type: searchParams.get('rentalType') || '',
        min_price: searchParams.get('minPrice') || 0,
        max_price: searchParams.get('maxPrice') || maxPriceValue,
        capacity: searchParams.get('capacity') || '',
        // Additional parameters if needed
      };

      const response = await roomService.getRooms(apiParams);
      setRooms(response.rooms || []);
    } catch (error) {
      console.error('Failed to fetch rooms:', error);
      setError('Failed to load rooms. Please try again later.');
    } finally {
      setLoading(false);
    }
  };

  const handleFilterChange = (field, value) => {
    setFilters({
      ...filters,
      [field]: value
    });
  };

  const handlePriceRangeChange = (values) => {
    setPriceRange(values);
    // Convert percentage to actual price values
    const minPrice = Math.floor((values[0] / 100) * maxPriceValue);
    const maxPrice = Math.floor((values[1] / 100) * maxPriceValue);
    
    setFilters({
      ...filters,
      minPrice,
      maxPrice
    });
  };

  const applyFilters = () => {
    const newParams = new URLSearchParams();
    
    if (filters.classification) newParams.append('classification', filters.classification);
    if (filters.rentalType) newParams.append('rentalType', filters.rentalType);
    if (filters.minPrice > 0) newParams.append('minPrice', filters.minPrice);
    if (filters.maxPrice < maxPriceValue) newParams.append('maxPrice', filters.maxPrice);
    if (filters.capacity) newParams.append('capacity', filters.capacity);
    if (filters.checkIn) newParams.append('checkIn', filters.checkIn);
    if (filters.checkOut) newParams.append('checkOut', filters.checkOut);
    if (filters.searchQuery) newParams.append('q', filters.searchQuery);
    
    setSearchParams(newParams);
  };

  // Filter locally for quick response
  const filteredRooms = rooms.filter(room => {
    // Filter by search query
    if (filters.searchQuery && !room.name.toLowerCase().includes(filters.searchQuery.toLowerCase()) &&
        !room.description.toLowerCase().includes(filters.searchQuery.toLowerCase())) {
      return false;
    }
    
    // Filter by min/max price
    if (room.rate < filters.minPrice || room.rate > filters.maxPrice) {
      return false;
    }
    
    // Filter by capacity
    if (filters.capacity && room.capacity < parseInt(filters.capacity)) {
      return false;
    }

    return true;
  });

  return (
    <TenantLayout>
      <Container maxW="container.xl" py={8}>
        <Heading as="h1" size="xl" mb={4}>
          Find Your Perfect Room
        </Heading>
        
        {/* Search and filter controls */}
        <Flex 
          direction={{ base: 'column', md: 'row' }} 
          gap={4} 
          mb={8}
          align="center"
        >
          <InputGroup maxW={{ base: '100%', md: '400px' }}>
            <InputLeftElement pointerEvents="none">
              <FaSearch color="gray.300" />
            </InputLeftElement>
            <Input 
              placeholder="Search by name or description" 
              value={filters.searchQuery}
              onChange={(e) => handleFilterChange('searchQuery', e.target.value)}
              onKeyPress={(e) => {
                if (e.key === 'Enter') applyFilters();
              }}
            />
          </InputGroup>
          
          <Button 
            onClick={applyFilters}
            colorScheme="brand"
            leftIcon={<FaSearch />}
          >
            Search
          </Button>
        </Flex>
        
        <Flex gap={8} direction={{ base: 'column', lg: 'row' }}>
          {/* Filters sidebar */}
          <Box 
            w={{ base: 'full', lg: '280px' }} 
            bg={useColorModeValue('white', 'gray.800')} 
            p={5} 
            borderRadius="md" 
            boxShadow="sm"
            position={{ base: 'static', lg: 'sticky' }}
            top="100px"
            height={{ base: 'auto', lg: 'fit-content' }}
          >
            <VStack align="start" spacing={5} divider={<Divider />}>
              <Box w="full">
                <Flex justify="space-between" align="center" mb={2}>
                  <Heading size="sm">Filters</Heading>
                  <Button 
                    variant="link" 
                    colorScheme="brand" 
                    size="sm"
                    onClick={() => {
                      setFilters({
                        classification: '',
                        rentalType: '',
                        minPrice: 0,
                        maxPrice: maxPriceValue,
                        capacity: '',
                        checkIn: '',
                        checkOut: '',
                        searchQuery: '',
                      });
                      setPriceRange([0, 100]);
                      setSearchParams({});
                    }}
                  >
                    Clear All
                  </Button>
                </Flex>
              </Box>
              
              <Box w="full">
                <Text fontWeight="medium" mb={2}>Room Type</Text>
                <Select
                  placeholder="Any room type"
                  value={filters.classification}
                  onChange={(e) => handleFilterChange('classification', e.target.value)}
                >
                  <option value="perempuan">Female Students</option>
                  <option value="laki_laki">Male Students</option>
                  <option value="VIP">VIP Room</option>
                  <option value="ruang_rapat">Meeting Room</option>
                </Select>
              </Box>
              
              <Box w="full">
                <Text fontWeight="medium" mb={2}>Rental Type</Text>
                <Select
                  placeholder="Any rental type"
                  value={filters.rentalType}
                  onChange={(e) => handleFilterChange('rentalType', e.target.value)}
                >
                  <option value="harian">Daily</option>
                  <option value="bulanan">Monthly</option>
                </Select>
              </Box>
              
              <Box w="full">
                <Text fontWeight="medium" mb={2}>Price Range</Text>
                <RangeSlider
                  aria-label={['min', 'max']}
                  defaultValue={[0, 100]}
                  value={priceRange}
                  onChange={handlePriceRangeChange}
                  my={4}
                >
                  <RangeSliderTrack>
                    <RangeSliderFilledTrack bg="brand.500" />
                  </RangeSliderTrack>
                  <RangeSliderThumb index={0} />
                  <RangeSliderThumb index={1} />
                </RangeSlider>
                <Flex justify="space-between">
                  <Text fontSize="sm">
                    Rp {new Intl.NumberFormat('id').format(filters.minPrice)}
                  </Text>
                  <Text fontSize="sm">
                    Rp {new Intl.NumberFormat('id').format(filters.maxPrice)}
                  </Text>
                </Flex>
              </Box>
              
              <Box w="full">
                <Text fontWeight="medium" mb={2}>Capacity</Text>
                <Select
                  placeholder="Any capacity"
                  value={filters.capacity}
                  onChange={(e) => handleFilterChange('capacity', e.target.value)}
                >
                  <option value="1">1 person</option>
                  <option value="2">2+ people</option>
                  <option value="4">4+ people</option>
                  <option value="8">8+ people</option>
                </Select>
              </Box>
              
              <Box w="full">
                <Text fontWeight="medium" mb={2}>Dates</Text>
                <VStack spacing={3} align="stretch">
                  <Box>
                    <Text fontSize="sm" mb={1}>Check-in</Text>
                    <Input
                      type="date"
                      value={filters.checkIn}
                      onChange={(e) => handleFilterChange('checkIn', e.target.value)}
                    />
                  </Box>
                  <Box>
                    <Text fontSize="sm" mb={1}>Check-out</Text>
                    <Input
                      type="date"
                      value={filters.checkOut}
                      onChange={(e) => handleFilterChange('checkOut', e.target.value)}
                    />
                  </Box>
                </VStack>
              </Box>
              
              <Button
                colorScheme="brand"
                width="full"
                leftIcon={<FaFilter />}
                onClick={applyFilters}
              >
                Apply Filters
              </Button>
            </VStack>
          </Box>
          
          {/* Main content - room listings */}
          <Box flex="1">
            {loading ? (
              <Flex justify="center" my={10}>
                <Spinner size="xl" color="brand.500" />
              </Flex>
            ) : error ? (
              <Alert status="error" borderRadius="md">
                <AlertIcon />
                {error}
              </Alert>
            ) : filteredRooms.length === 0 ? (
              <Box textAlign="center" py={10}>
                <Text fontSize="lg" mb={4}>
                  No rooms found matching your criteria.
                </Text>
                <Button 
                  colorScheme="brand" 
                  variant="outline"
                  onClick={() => {
                    setFilters({
                      classification: '',
                      rentalType: '',
                      minPrice: 0,
                      maxPrice: maxPriceValue,
                      capacity: '',
                      checkIn: '',
                      checkOut: '',
                      searchQuery: '',
                    });
                    setPriceRange([0, 100]);
                    setSearchParams({});
                  }}
                >
                  Clear Filters
                </Button>
              </Box>
            ) : (
              <Box>
                <Text mb={4} fontSize="lg" fontWeight="medium">
                  Showing {filteredRooms.length} rooms
                </Text>
                <SimpleGrid columns={{ base: 1, md: 2, xl: 3 }} spacing={6}>
                  {filteredRooms.map(room => (
                    <RoomCard key={room.room_id} room={room} />
                  ))}
                </SimpleGrid>
              </Box>
            )}
          </Box>
        </Flex>
      </Container>
    </TenantLayout>
  );
};

export default RoomListing;
