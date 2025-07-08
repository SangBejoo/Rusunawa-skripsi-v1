# 🏠 Alur Pemilihan & Booking Kamar - Detailed Technical Documentation

## 📋 Overview

Sistem pemilihan dan booking kamar menggunakan dynamic pricing algorithm, real-time availability checking, gender-based filtering, dan PostGIS integration untuk distance calculations. Frontend menggunakan React dengan real-time updates dan backend mengimplementasikan complex business logic.

---

## 🏗️ Arsitektur Booking System

### **Frontend Components**
```
Room Discovery Flow
├── RoomsList.jsx (Browse & Filter)
├── RoomDetail.jsx (Room Information)
├── DynamicRoomBooking.jsx (Main Booking)
├── BookingConfirmation.jsx (Review & Submit)
└── EnhancedBookingsList.jsx (Management)
```

### **Backend Services**
```
Room & Booking Services
├── RoomService (gRPC)
│   ├── GetRooms()
│   ├── GetRoomRates()
│   └── GetRoomAvailability()
└── BookingService (gRPC)
    ├── CreateBooking()
    ├── GetBooking()
    └── UpdateBookingStatus()
```

---

## 🔍 Room Discovery & Filtering Flow

### **1. Smart Room Filtering Algorithm**
```jsx
// RoomsList.jsx - Advanced filtering with real-time search
const RoomsList = () => {
  const [rooms, setRooms] = useState([]);
  const [filteredRooms, setFilteredRooms] = useState([]);
  const [filters, setFilters] = useState({
    gender: '',
    tenantType: '',
    priceRange: [0, 1000000],
    availability: 'available',
    amenities: [],
    sortBy: 'price_asc'
  });
  const [searchQuery, setSearchQuery] = useState('');
  const [isLoading, setIsLoading] = useState(true);
  
  const { tenant } = useTenantAuth();
  const toast = useToast();
  
  // Fetch rooms with initial filtering
  useEffect(() => {
    fetchRooms();
  }, [tenant?.tenantType, tenant?.gender]);
  
  const fetchRooms = async () => {
    try {
      setIsLoading(true);
      
      // Get rooms with tenant-specific filtering
      const response = await roomService.getRooms({
        tenantType: tenant?.tenantType,
        gender: tenant?.gender,
        includeUnavailable: false,
        includePricing: true
      });
      
      if (response.success) {
        // Calculate dynamic rates for each room
        const roomsWithRates = await Promise.all(
          response.rooms.map(async (room) => {
            const rates = await calculateDynamicRates(room, tenant?.tenantType);
            return {
              ...room,
              dynamicRates: rates,
              isEligible: checkRoomEligibility(room, tenant)
            };
          })
        );
        
        setRooms(roomsWithRates);
        setFilteredRooms(roomsWithRates);
      } else {
        throw new Error(response.error?.message || 'Failed to fetch rooms');
      }
    } catch (error) {
      toast({
        title: 'Error Loading Rooms',
        description: error.message,
        status: 'error',
        duration: 5000,
      });
    } finally {
      setIsLoading(false);
    }
  };
  
  // Real-time filtering algorithm
  useEffect(() => {
    let filtered = [...rooms];
    
    // Search query filter
    if (searchQuery) {
      const query = searchQuery.toLowerCase();
      filtered = filtered.filter(room => 
        room.roomNumber.toLowerCase().includes(query) ||
        room.building.toLowerCase().includes(query) ||
        room.floor.toString().includes(query)
      );
    }
    
    // Gender compatibility filter
    if (filters.gender) {
      filtered = filtered.filter(room => 
        room.gender === filters.gender || 
        room.gender === 'VIP' || 
        room.gender === 'ruang_rapat'
      );
    }
    
    // Price range filter
    if (filters.priceRange[0] > 0 || filters.priceRange[1] < 1000000) {
      filtered = filtered.filter(room => {
        const price = room.dynamicRates?.monthly || room.dynamicRates?.daily || 0;
        return price >= filters.priceRange[0] && price <= filters.priceRange[1];
      });
    }
    
    // Availability filter
    if (filters.availability === 'available') {
      filtered = filtered.filter(room => room.availableSlots > 0);
    }
    
    // Amenities filter
    if (filters.amenities.length > 0) {
      filtered = filtered.filter(room => 
        filters.amenities.every(amenity => 
          room.amenities?.includes(amenity)
        )
      );
    }
    
    // Eligibility filter (important for business logic)
    filtered = filtered.filter(room => room.isEligible);
    
    // Sorting algorithm
    filtered.sort((a, b) => {
      switch (filters.sortBy) {
        case 'price_asc':
          return (a.dynamicRates?.monthly || 0) - (b.dynamicRates?.monthly || 0);
        case 'price_desc':
          return (b.dynamicRates?.monthly || 0) - (a.dynamicRates?.monthly || 0);
        case 'availability':
          return b.availableSlots - a.availableSlots;
        case 'building':
          return a.building.localeCompare(b.building);
        case 'floor':
          return a.floor - b.floor;
        default:
          return 0;
      }
    });
    
    setFilteredRooms(filtered);
  }, [rooms, searchQuery, filters]);
  
  const checkRoomEligibility = (room, tenant) => {
    if (!tenant) return false;
    
    // Gender matching (except for VIP and meeting rooms)
    if (room.gender !== 'VIP' && room.gender !== 'ruang_rapat') {
      const tenantGender = tenant.gender === 'L' ? 'laki_laki' : 'perempuan';
      if (room.gender !== tenantGender) {
        return false;
      }
    }
    
    // VIP rooms typically for non-students
    if (room.gender === 'VIP' && tenant.tenantType === 'mahasiswa') {
      return false; // Business rule: students cannot book VIP rooms
    }
    
    // Check distance eligibility (from registration)
    if (tenant.distanceFromCampus > 25) {
      return false;
    }
    
    // Check verification status for certain room types
    if (!tenant.emailVerified) {
      return false;
    }
    
    return true;
  };
  
  // Dynamic rate calculation
  const calculateDynamicRates = async (room, tenantType) => {
    try {
      const response = await roomService.getRoomRates({
        roomId: room.roomId,
        tenantType: tenantType || 'mahasiswa'
      });
      
      if (response.success) {
        return response.rates;
      } else {
        // Fallback to frontend calculation
        return calculateFrontendRates(room, tenantType);
      }
    } catch (error) {
      console.warn('Backend rate calculation failed, using frontend fallback');
      return calculateFrontendRates(room, tenantType);
    }
  };
  
  const calculateFrontendRates = (room, tenantType) => {
    const baseRates = {
      mahasiswa: {
        laki_laki: { daily: 100000, monthly: 300000 },
        perempuan: { daily: 100000, monthly: 350000 },
        VIP: { daily: 150000, monthly: 500000 },
        ruang_rapat: { daily: 500000, monthly: null }
      },
      non_mahasiswa: {
        laki_laki: { daily: 150000, monthly: 500000 },
        perempuan: { daily: 150000, monthly: 500000 },
        VIP: { daily: 150000, monthly: 500000 },
        ruang_rapat: { daily: 500000, monthly: null }
      }
    };

    const rates = baseRates[tenantType]?.[room.gender] || baseRates['mahasiswa']['laki_laki'];
    
    // Apply room-specific multipliers
    let multiplier = 1;
    if (room.floor > 3) multiplier += 0.1; // Higher floors cost more
    if (room.amenities?.includes('AC')) multiplier += 0.15;
    if (room.amenities?.includes('Private Bathroom')) multiplier += 0.2;
    
    return {
      daily: Math.round((rates.daily || 0) * multiplier),
      monthly: rates.monthly ? Math.round(rates.monthly * multiplier) : null
    };
  };
  
  // Filter UI component
  const FilterControls = () => (
    <Card mb={6}>
      <CardBody>
        <VStack spacing={4}>
          {/* Search */}
          <InputGroup>
            <InputLeftElement>
              <SearchIcon color="gray.400" />
            </InputLeftElement>
            <Input
              placeholder="Search rooms by number, building, or floor..."
              value={searchQuery}
              onChange={(e) => setSearchQuery(e.target.value)}
            />
          </InputGroup>
          
          {/* Filters Row */}
          <SimpleGrid columns={{ base: 1, md: 2, lg: 4 }} spacing={4} w="100%">
            {/* Gender Filter */}
            <FormControl>
              <FormLabel fontSize="sm">Room Type</FormLabel>
              <Select
                value={filters.gender}
                onChange={(e) => setFilters(prev => ({ ...prev, gender: e.target.value }))}
                size="sm"
              >
                <option value="">All Types</option>
                <option value="laki_laki">Male Rooms</option>
                <option value="perempuan">Female Rooms</option>
                <option value="VIP">VIP Rooms</option>
                <option value="ruang_rapat">Meeting Rooms</option>
              </Select>
            </FormControl>
            
            {/* Price Range */}
            <FormControl>
              <FormLabel fontSize="sm">Price Range (Monthly)</FormLabel>
              <RangeSlider
                value={filters.priceRange}
                onChange={(value) => setFilters(prev => ({ ...prev, priceRange: value }))}
                min={0}
                max={1000000}
                step={50000}
              >
                <RangeSliderTrack>
                  <RangeSliderFilledTrack />
                </RangeSliderTrack>
                <RangeSliderThumb index={0} />
                <RangeSliderThumb index={1} />
              </RangeSlider>
              <HStack justify="space-between" fontSize="xs" color="gray.500">
                <Text>{formatCurrency(filters.priceRange[0])}</Text>
                <Text>{formatCurrency(filters.priceRange[1])}</Text>
              </HStack>
            </FormControl>
            
            {/* Availability */}
            <FormControl>
              <FormLabel fontSize="sm">Availability</FormLabel>
              <Select
                value={filters.availability}
                onChange={(e) => setFilters(prev => ({ ...prev, availability: e.target.value }))}
                size="sm"
              >
                <option value="all">All Rooms</option>
                <option value="available">Available Only</option>
                <option value="limited">Limited Slots</option>
              </Select>
            </FormControl>
            
            {/* Sort By */}
            <FormControl>
              <FormLabel fontSize="sm">Sort By</FormLabel>
              <Select
                value={filters.sortBy}
                onChange={(e) => setFilters(prev => ({ ...prev, sortBy: e.target.value }))}
                size="sm"
              >
                <option value="price_asc">Price: Low to High</option>
                <option value="price_desc">Price: High to Low</option>
                <option value="availability">Most Available</option>
                <option value="building">Building Name</option>
                <option value="floor">Floor Number</option>
              </Select>
            </FormControl>
          </SimpleGrid>
        </VStack>
      </CardBody>
    </Card>
  );
  
  return (
    <TenantLayout>
      <Container maxW="container.xl" py={8}>
        <VStack spacing={6} align="stretch">
          {/* Header */}
          <Box>
            <Heading size="lg" mb={2}>Available Rooms</Heading>
            <Text color="gray.600">
              Find the perfect room for your stay. Prices are calculated based on your profile.
            </Text>
          </Box>
          
          {/* Filters */}
          <FilterControls />
          
          {/* Results Summary */}
          <HStack justify="space-between" align="center">
            <Text color="gray.600">
              Showing {filteredRooms.length} of {rooms.length} rooms
            </Text>
            <Badge colorScheme="blue" fontSize="sm" px={3} py={1}>
              {tenant?.tenantType === 'mahasiswa' ? 'Student Pricing' : 'Regular Pricing'}
            </Badge>
          </HStack>
          
          {/* Room Grid */}
          {isLoading ? (
            <SimpleGrid columns={{ base: 1, md: 2, lg: 3 }} spacing={6}>
              {[...Array(6)].map((_, i) => (
                <Skeleton key={i} height="300px" borderRadius="lg" />
              ))}
            </SimpleGrid>
          ) : filteredRooms.length === 0 ? (
            <Center py={12}>
              <VStack spacing={4}>
                <Icon as={FaHome} boxSize={12} color="gray.400" />
                <Heading size="md" color="gray.500">No Rooms Found</Heading>
                <Text color="gray.400" textAlign="center">
                  Try adjusting your filters or search terms
                </Text>
                <Button 
                  colorScheme="brand" 
                  variant="outline"
                  onClick={() => {
                    setSearchQuery('');
                    setFilters({
                      gender: '',
                      tenantType: '',
                      priceRange: [0, 1000000],
                      availability: 'available',
                      amenities: [],
                      sortBy: 'price_asc'
                    });
                  }}
                >
                  Clear Filters
                </Button>
              </VStack>
            </Center>
          ) : (
            <SimpleGrid columns={{ base: 1, md: 2, lg: 3 }} spacing={6}>
              {filteredRooms.map(room => (
                <RoomCard key={room.roomId} room={room} tenant={tenant} />
              ))}
            </SimpleGrid>
          )}
        </VStack>
      </Container>
    </TenantLayout>
  );
};
```

### **2. Dynamic Room Card Component**
```jsx
// RoomCard.jsx - Interactive room display with real-time pricing
const RoomCard = ({ room, tenant }) => {
  const [availability, setAvailability] = useState(null);
  const [loadingAvailability, setLoadingAvailability] = useState(false);
  const navigate = useNavigate();
  const toast = useToast();
  
  useEffect(() => {
    checkAvailability();
  }, [room.roomId]);
  
  const checkAvailability = async () => {
    setLoadingAvailability(true);
    try {
      const response = await roomService.getRoomAvailability({
        roomId: room.roomId,
        checkInDate: new Date().toISOString().split('T')[0],
        months: 1
      });
      
      if (response.success) {
        setAvailability(response.availability);
      }
    } catch (error) {
      console.error('Failed to check availability:', error);
    } finally {
      setLoadingAvailability(false);
    }
  };
  
  const handleBookRoom = () => {
    if (!room.isEligible) {
      toast({
        title: 'Room Not Available',
        description: 'This room is not compatible with your profile.',
        status: 'warning',
        duration: 5000,
      });
      return;
    }
    
    if (availability?.availableSlots === 0) {
      toast({
        title: 'Room Full',
        description: 'This room is currently at full capacity.',
        status: 'error',
        duration: 5000,
      });
      return;
    }
    
    navigate(`/tenant/rooms/${room.roomId}/book`);
  };
  
  const getAvailabilityStatus = () => {
    if (!availability) return { color: 'gray', text: 'Checking...' };
    
    const { availableSlots, totalCapacity } = availability;
    const percentage = (availableSlots / totalCapacity) * 100;
    
    if (percentage === 0) return { color: 'red', text: 'Full' };
    if (percentage < 25) return { color: 'orange', text: 'Limited' };
    if (percentage < 75) return { color: 'yellow', text: 'Available' };
    return { color: 'green', text: 'Many Available' };
  };
  
  const availabilityStatus = getAvailabilityStatus();
  
  return (
    <Card 
      overflow="hidden" 
      cursor="pointer"
      transition="all 0.2s"
      _hover={{ 
        transform: 'translateY(-4px)', 
        shadow: 'xl',
        borderColor: room.isEligible ? 'brand.200' : 'gray.200'
      }}
      opacity={room.isEligible ? 1 : 0.7}
      border="2px"
      borderColor={room.isEligible ? 'transparent' : 'gray.200'}
    >
      {/* Room Image */}
      <Box position="relative" h="200px" bg="gray.100">
        {room.imageUrl ? (
          <Image 
            src={room.imageUrl} 
            alt={`Room ${room.roomNumber}`}
            w="100%" 
            h="100%" 
            objectFit="cover"
          />
        ) : (
          <Center h="100%" color="gray.400">
            <VStack>
              <Icon as={FaHome} boxSize={8} />
              <Text fontSize="sm">No Image</Text>
            </VStack>
          </Center>
        )}
        
        {/* Availability Badge */}
        <Badge
          position="absolute"
          top={3}
          right={3}
          colorScheme={availabilityStatus.color}
          fontSize="xs"
          px={2}
          py={1}
        >
          {loadingAvailability ? 'Loading...' : availabilityStatus.text}
        </Badge>
        
        {/* Eligibility Indicator */}
        {!room.isEligible && (
          <Box
            position="absolute"
            top={0}
            left={0}
            right={0}
            bottom={0}
            bg="rgba(0,0,0,0.6)"
            display="flex"
            alignItems="center"
            justifyContent="center"
          >
            <VStack color="white" textAlign="center">
              <Icon as={FaLock} boxSize={6} />
              <Text fontSize="sm" fontWeight="semibold">Not Eligible</Text>
            </VStack>
          </Box>
        )}
      </Box>
      
      <CardBody>
        <VStack align="start" spacing={3}>
          {/* Room Header */}
          <HStack justify="space-between" w="100%">
            <VStack align="start" spacing={1}>
              <Heading size="md">Room {room.roomNumber}</Heading>
              <Text fontSize="sm" color="gray.600">
                {room.building} • Floor {room.floor}
              </Text>
            </VStack>
            <Badge 
              colorScheme={room.gender === 'VIP' ? 'purple' : 
                          room.gender === 'ruang_rapat' ? 'blue' : 'gray'}
            >
              {room.gender === 'laki_laki' ? 'Male' :
               room.gender === 'perempuan' ? 'Female' :
               room.gender === 'VIP' ? 'VIP' : 'Meeting'}
            </Badge>
          </HStack>
          
          {/* Pricing */}
          <Box w="100%">
            <HStack justify="space-between" mb={2}>
              <Text fontSize="sm" color="gray.600">Pricing for you:</Text>
              <Badge colorScheme="blue" fontSize="xs">
                {tenant?.tenantType === 'mahasiswa' ? 'Student' : 'Regular'}
              </Badge>
            </HStack>
            
            <VStack align="start" spacing={1}>
              {room.dynamicRates?.monthly && (
                <HStack>
                  <Text fontWeight="bold" color="brand.500">
                    {formatCurrency(room.dynamicRates.monthly)}
                  </Text>
                  <Text fontSize="sm" color="gray.500">/month</Text>
                </HStack>
              )}
              {room.dynamicRates?.daily && (
                <HStack>
                  <Text fontWeight="semibold">
                    {formatCurrency(room.dynamicRates.daily)}
                  </Text>
                  <Text fontSize="sm" color="gray.500">/day</Text>
                </HStack>
              )}
            </VStack>
          </Box>
          
          {/* Capacity */}
          <HStack w="100%">
            <Icon as={FaUsers} color="gray.400" />
            <Text fontSize="sm" color="gray.600">
              Capacity: {room.capacity} people
            </Text>
            {availability && (
              <Text fontSize="sm" color={availabilityStatus.color + '.500'}>
                ({availability.availableSlots} available)
              </Text>
            )}
          </HStack>
          
          {/* Amenities */}
          {room.amenities && room.amenities.length > 0 && (
            <Box w="100%">
              <Text fontSize="sm" color="gray.600" mb={2}>Amenities:</Text>
              <Wrap spacing={1}>
                {room.amenities.slice(0, 3).map((amenity, index) => (
                  <WrapItem key={index}>
                    <Badge variant="outline" fontSize="xs">
                      {amenity}
                    </Badge>
                  </WrapItem>
                ))}
                {room.amenities.length > 3 && (
                  <WrapItem>
                    <Badge variant="outline" fontSize="xs">
                      +{room.amenities.length - 3} more
                    </Badge>
                  </WrapItem>
                )}
              </Wrap>
            </Box>
          )}
        </VStack>
      </CardBody>
      
      <CardFooter pt={0}>
        <HStack w="100%" spacing={3}>
          <Button
            variant="outline"
            size="sm"
            flex={1}
            onClick={() => navigate(`/tenant/rooms/${room.roomId}`)}
          >
            View Details
          </Button>
          <Button
            colorScheme="brand"
            size="sm"
            flex={1}
            onClick={handleBookRoom}
            isDisabled={!room.isEligible || availability?.availableSlots === 0}
          >
            {!room.isEligible ? 'Not Eligible' :
             availability?.availableSlots === 0 ? 'Full' : 'Book Now'}
          </Button>
        </HStack>
      </CardFooter>
    </Card>
  );
};
```

---

## 📅 Dynamic Booking Flow

### **1. Main Booking Component**
```jsx
// DynamicRoomBooking.jsx - Advanced booking with cost calculation
const DynamicRoomBooking = () => {
  const { roomId } = useParams();
  const { tenant } = useTenantAuth();
  const navigate = useNavigate();
  const toast = useToast();
  
  // States
  const [room, setRoom] = useState(null);
  const [dynamicRates, setDynamicRates] = useState({ daily: 0, monthly: 0 });
  const [selectedRentalType, setSelectedRentalType] = useState(2); // 1=daily, 2=monthly
  const [selectedMonths, setSelectedMonths] = useState(1);
  const [checkInDate, setCheckInDate] = useState('');
  const [checkOutDate, setCheckOutDate] = useState('');
  const [costCalculation, setCostCalculation] = useState(null);
  const [loading, setLoading] = useState(true);
  const [calculating, setCalculating] = useState(false);
  const [booking, setBooking] = useState(false);
  
  // Load room data
  useEffect(() => {
    if (roomId) {
      loadRoomData();
    }
  }, [roomId, tenant?.tenantType]);
  
  // Calculate costs when parameters change
  useEffect(() => {
    if (room && dynamicRates && (checkInDate || selectedMonths)) {
      calculateCosts();
    }
  }, [room, dynamicRates, selectedRentalType, selectedMonths, checkInDate, checkOutDate]);
  
  const loadRoomData = async () => {
    try {
      setLoading(true);
      
      // Fetch room details
      const roomResponse = await roomService.getRoom({ roomId });
      if (!roomResponse.success) {
        throw new Error('Room not found');
      }
      
      const roomData = roomResponse.room;
      setRoom(roomData);
      
      // Check room eligibility
      if (!checkRoomEligibility(roomData, tenant)) {
        toast({
          title: 'Room Not Available',
          description: 'This room is not compatible with your profile.',
          status: 'error',
          duration: 5000,
        });
        navigate('/tenant/rooms');
        return;
      }
      
      // Fetch dynamic rates
      const ratesResponse = await roomService.getRoomRates({
        roomId,
        tenantType: tenant?.tenantType || 'mahasiswa'
      });
      
      if (ratesResponse.success) {
        setDynamicRates(ratesResponse.rates);
      } else {
        // Fallback calculation
        const fallbackRates = calculateFallbackRates(roomData, tenant?.tenantType);
        setDynamicRates(fallbackRates);
      }
      
      // Set default dates
      const today = new Date();
      const tomorrow = new Date(today);
      tomorrow.setDate(tomorrow.getDate() + 1);
      
      setCheckInDate(today.toISOString().split('T')[0]);
      setCheckOutDate(tomorrow.toISOString().split('T')[0]);
      
    } catch (error) {
      toast({
        title: 'Error Loading Room',
        description: error.message,
        status: 'error',
        duration: 5000,
      });
      navigate('/tenant/rooms');
    } finally {
      setLoading(false);
    }
  };
  
  const calculateCosts = async () => {
    if (!room || !dynamicRates) return;
    
    setCalculating(true);
    try {
      let calculationPayload;
      
      if (selectedRentalType === 1) { // Daily rental
        if (!checkInDate || !checkOutDate) return;
        
        const startDate = new Date(checkInDate);
        const endDate = new Date(checkOutDate);
        const daysDiff = Math.ceil((endDate - startDate) / (1000 * 60 * 60 * 24));
        
        if (daysDiff <= 0) {
          toast({
            title: 'Invalid Dates',
            description: 'Check-out date must be after check-in date.',
            status: 'warning'
          });
          return;
        }
        
        calculationPayload = {
          roomId,
          tenantId: tenant.tenantId,
          rentalType: 1,
          checkInDate,
          checkOutDate,
          totalDays: daysDiff
        };
      } else { // Monthly rental
        if (selectedMonths <= 0) return;
        
        const startDate = new Date(checkInDate);
        const endDate = new Date(startDate);
        endDate.setMonth(endDate.getMonth() + selectedMonths);
        
        calculationPayload = {
          roomId,
          tenantId: tenant.tenantId,
          rentalType: 2,
          checkInDate,
          checkOutDate: endDate.toISOString().split('T')[0],
          totalMonths: selectedMonths
        };
      }
      
      // Calculate costs (backend call or frontend calculation)
      const costResponse = await bookingService.calculateBookingCost(calculationPayload);
      
      if (costResponse.success) {
        setCostCalculation(costResponse.calculation);
      } else {
        // Frontend fallback calculation
        const fallbackCalculation = calculateCostsFrontend(calculationPayload);
        setCostCalculation(fallbackCalculation);
      }
      
    } catch (error) {
      console.error('Cost calculation error:', error);
      // Use frontend calculation as fallback
      const fallbackCalculation = calculateCostsFrontend(calculationPayload);
      setCostCalculation(fallbackCalculation);
    } finally {
      setCalculating(false);
    }
  };
  
  const calculateCostsFrontend = (payload) => {
    const baseRate = selectedRentalType === 1 ? 
      dynamicRates.daily * payload.totalDays :
      dynamicRates.monthly * payload.totalMonths;
    
    // Additional fees
    const serviceFee = Math.round(baseRate * 0.05); // 5% service fee
    const tax = Math.round(baseRate * 0.11); // 11% PPN
    const securityDeposit = tenant?.tenantType === 'mahasiswa' ? 500000 : 1000000;
    
    // Discounts
    let affirmativeDiscount = 0;
    if (tenant?.tenantType === 'mahasiswa' && tenant?.isAfirmasi) {
      affirmativeDiscount = Math.round(baseRate * 0.20); // 20% for affirmative action
    }
    
    // Long-term discount for monthly rentals
    let longTermDiscount = 0;
    if (selectedRentalType === 2 && selectedMonths >= 6) {
      longTermDiscount = Math.round(baseRate * 0.10); // 10% for 6+ months
    }
    
    const subtotal = baseRate + serviceFee + tax + securityDeposit;
    const totalDiscounts = affirmativeDiscount + longTermDiscount;
    const totalAmount = subtotal - totalDiscounts;
    
    return {
      baseAmount: baseRate,
      serviceFee,
      tax,
      securityDeposit,
      affirmativeDiscount,
      longTermDiscount,
      totalDiscounts,
      subtotal,
      totalAmount,
      breakdown: {
        rate: selectedRentalType === 1 ? dynamicRates.daily : dynamicRates.monthly,
        quantity: selectedRentalType === 1 ? payload.totalDays : payload.totalMonths,
        unit: selectedRentalType === 1 ? 'days' : 'months'
      }
    };
  };
  
  const handleBookingSubmit = async () => {
    if (!costCalculation) {
      toast({
        title: 'Calculation Required',
        description: 'Please wait for cost calculation to complete.',
        status: 'warning'
      });
      return;
    }
    
    // Final availability check
    const availabilityCheck = await roomService.getRoomAvailability({
      roomId,
      checkInDate,
      checkOutDate: selectedRentalType === 1 ? checkOutDate : 
        new Date(new Date(checkInDate).setMonth(new Date(checkInDate).getMonth() + selectedMonths)).toISOString().split('T')[0],
      rentalType: selectedRentalType
    });
    
    if (!availabilityCheck.success || availabilityCheck.availability.availableSlots === 0) {
      toast({
        title: 'Room No Longer Available',
        description: 'This room was booked by someone else. Please try another room.',
        status: 'error',
        duration: 7000,
      });
      navigate('/tenant/rooms');
      return;
    }
    
    setBooking(true);
    try {
      const bookingPayload = {
        roomId,
        tenantId: tenant.tenantId,
        rentalType: selectedRentalType,
        checkInDate,
        checkOutDate: selectedRentalType === 1 ? checkOutDate :
          new Date(new Date(checkInDate).setMonth(new Date(checkInDate).getMonth() + selectedMonths)).toISOString().split('T')[0],
        totalAmount: costCalculation.totalAmount,
        costBreakdown: costCalculation,
        // Additional metadata
        totalDays: selectedRentalType === 1 ? 
          Math.ceil((new Date(checkOutDate) - new Date(checkInDate)) / (1000 * 60 * 60 * 24)) : null,
        totalMonths: selectedRentalType === 2 ? selectedMonths : null,
        specialRequests: formData.specialRequests || ''
      };
      
      const response = await bookingService.createBooking(bookingPayload);
      
      if (response.success) {
        toast({
          title: 'Booking Created Successfully!',
          description: 'Your booking has been created. Proceed to payment.',
          status: 'success',
          duration: 5000,
        });
        
        // Navigate to booking detail or payment
        navigate(`/tenant/bookings/${response.bookingId}`, {
          state: { newBooking: true }
        });
      } else {
        throw new Error(response.error?.message || 'Booking creation failed');
      }
      
    } catch (error) {
      toast({
        title: 'Booking Failed',
        description: error.message,
        status: 'error',
        duration: 7000,
      });
    } finally {
      setBooking(false);
    }
  };
  
  if (loading) {
    return (
      <TenantLayout>
        <Container maxW="container.lg" py={8}>
          <Center>
            <VStack spacing={4}>
              <Spinner size="xl" color="brand.500" />
              <Text>Loading room details...</Text>
            </VStack>
          </Center>
        </Container>
      </TenantLayout>
    );
  }
  
  return (
    <TenantLayout>
      <Container maxW="container.lg" py={8}>
        <VStack spacing={8} align="stretch">
          {/* Header */}
          <HStack>
            <IconButton
              icon={<ChevronLeftIcon />}
              onClick={() => navigate(-1)}
              variant="ghost"
              size="lg"
            />
            <VStack align="start" spacing={1}>
              <Heading size="lg">Book Room {room?.roomNumber}</Heading>
              <Text color="gray.600">
                {room?.building} • Floor {room?.floor} • {room?.capacity} capacity
              </Text>
            </VStack>
          </HStack>
          
          <Grid templateColumns={{ base: '1fr', lg: '2fr 1fr' }} gap={8}>
            {/* Main Booking Form */}
            <VStack spacing={6} align="stretch">
              {/* Rental Type Selection */}
              <Card>
                <CardHeader>
                  <Heading size="md">Rental Type</Heading>
                </CardHeader>
                <CardBody>
                  <RadioGroup
                    value={selectedRentalType.toString()}
                    onChange={(value) => setSelectedRentalType(parseInt(value))}
                  >
                    <VStack align="stretch" spacing={4}>
                      <Radio value="2" size="lg">
                        <VStack align="start" spacing={1}>
                          <Text fontWeight="semibold">Monthly Rental</Text>
                          <Text fontSize="sm" color="gray.600">
                            Best for long-term stays. {formatCurrency(dynamicRates.monthly)}/month
                          </Text>
                        </VStack>
                      </Radio>
                      {dynamicRates.daily && (
                        <Radio value="1" size="lg">
                          <VStack align="start" spacing={1}>
                            <Text fontWeight="semibold">Daily Rental</Text>
                            <Text fontSize="sm" color="gray.600">
                              Flexible short-term stays. {formatCurrency(dynamicRates.daily)}/day
                            </Text>
                          </VStack>
                        </Radio>
                      )}
                    </VStack>
                  </RadioGroup>
                </CardBody>
              </Card>
              
              {/* Date/Duration Selection */}
              <Card>
                <CardHeader>
                  <Heading size="md">
                    {selectedRentalType === 1 ? 'Check-in & Check-out Dates' : 'Duration'}
                  </Heading>
                </CardHeader>
                <CardBody>
                  <VStack spacing={4} align="stretch">
                    <FormControl isRequired>
                      <FormLabel>Check-in Date</FormLabel>
                      <Input
                        type="date"
                        value={checkInDate}
                        onChange={(e) => setCheckInDate(e.target.value)}
                        min={new Date().toISOString().split('T')[0]}
                      />
                    </FormControl>
                    
                    {selectedRentalType === 1 ? (
                      <FormControl isRequired>
                        <FormLabel>Check-out Date</FormLabel>
                        <Input
                          type="date"
                          value={checkOutDate}
                          onChange={(e) => setCheckOutDate(e.target.value)}
                          min={checkInDate || new Date().toISOString().split('T')[0]}
                        />
                      </FormControl>
                    ) : (
                      <FormControl isRequired>
                        <FormLabel>Number of Months</FormLabel>
                        <HStack>
                          <NumberInput
                            value={selectedMonths}
                            onChange={(_, value) => setSelectedMonths(value)}
                            min={1}
                            max={12}
                            flex={1}
                          >
                            <NumberInputField />
                            <NumberInputStepper>
                              <NumberIncrementStepper />
                              <NumberDecrementStepper />
                            </NumberInputStepper>
                          </NumberInput>
                          <Text color="gray.600">months</Text>
                        </HStack>
                        <Text fontSize="sm" color="gray.500" mt={2}>
                          Check-out: {new Date(new Date(checkInDate).setMonth(
                            new Date(checkInDate).getMonth() + selectedMonths
                          )).toLocaleDateString()}
                        </Text>
                      </FormControl>
                    )}
                  </VStack>
                </CardBody>
              </Card>
            </VStack>
            
            {/* Cost Summary Sidebar */}
            <Box position="sticky" top="20px">
              <Card>
                <CardHeader>
                  <Heading size="md">Cost Summary</Heading>
                </CardHeader>
                <CardBody>
                  {calculating ? (
                    <Center py={4}>
                      <VStack spacing={2}>
                        <Spinner color="brand.500" />
                        <Text fontSize="sm">Calculating...</Text>
                      </VStack>
                    </Center>
                  ) : costCalculation ? (
                    <VStack spacing={4} align="stretch">
                      {/* Base Cost */}
                      <HStack justify="space-between">
                        <VStack align="start" spacing={0}>
                          <Text fontWeight="semibold">Base Rate</Text>
                          <Text fontSize="sm" color="gray.600">
                            {formatCurrency(costCalculation.breakdown.rate)} × {costCalculation.breakdown.quantity} {costCalculation.breakdown.unit}
                          </Text>
                        </VStack>
                        <Text fontWeight="semibold">
                          {formatCurrency(costCalculation.baseAmount)}
                        </Text>
                      </HStack>
                      
                      {/* Additional Fees */}
                      <VStack spacing={2} align="stretch">
                        <HStack justify="space-between">
                          <Text>Service Fee (5%)</Text>
                          <Text>{formatCurrency(costCalculation.serviceFee)}</Text>
                        </HStack>
                        <HStack justify="space-between">
                          <Text>Tax (11%)</Text>
                          <Text>{formatCurrency(costCalculation.tax)}</Text>
                        </HStack>
                        <HStack justify="space-between">
                          <Text>Security Deposit</Text>
                          <Text>{formatCurrency(costCalculation.securityDeposit)}</Text>
                        </HStack>
                      </VStack>
                      
                      {/* Discounts */}
                      {costCalculation.totalDiscounts > 0 && (
                        <>
                          <Divider />
                          <VStack spacing={2} align="stretch">
                            <Text fontWeight="semibold" color="green.600">Discounts</Text>
                            {costCalculation.affirmativeDiscount > 0 && (
                              <HStack justify="space-between">
                                <Text fontSize="sm" color="green.600">Affirmative Action (20%)</Text>
                                <Text fontSize="sm" color="green.600">
                                  -{formatCurrency(costCalculation.affirmativeDiscount)}
                                </Text>
                              </HStack>
                            )}
                            {costCalculation.longTermDiscount > 0 && (
                              <HStack justify="space-between">
                                <Text fontSize="sm" color="green.600">Long Term (10%)</Text>
                                <Text fontSize="sm" color="green.600">
                                  -{formatCurrency(costCalculation.longTermDiscount)}
                                </Text>
                              </HStack>
                            )}
                          </VStack>
                        </>
                      )}
                      
                      <Divider />
                      
                      {/* Total */}
                      <HStack justify="space-between">
                        <Text fontSize="lg" fontWeight="bold">Total</Text>
                        <Text fontSize="lg" fontWeight="bold" color="brand.500">
                          {formatCurrency(costCalculation.totalAmount)}
                        </Text>
                      </HStack>
                      
                      {/* Book Button */}
                      <Button
                        colorScheme="brand"
                        size="lg"
                        onClick={handleBookingSubmit}
                        isLoading={booking}
                        loadingText="Creating Booking..."
                        w="100%"
                        mt={4}
                      >
                        Book Now
                      </Button>
                      
                      <Text fontSize="xs" color="gray.500" textAlign="center">
                        By booking, you agree to our terms and conditions
                      </Text>
                    </VStack>
                  ) : (
                    <Text color="gray.500" textAlign="center">
                      Please select dates to see pricing
                    </Text>
                  )}
                </CardBody>
              </Card>
            </Box>
          </Grid>
        </VStack>
      </Container>
    </TenantLayout>
  );
};
```

---

## 🧮 Backend Business Logic

### **Room Availability Algorithm**
```go
// Availability checking dengan complex business rules
func (s *RoomService) GetRoomAvailability(
    ctx context.Context,
    req *pb.GetRoomAvailabilityRequest,
) (*pb.GetRoomAvailabilityResponse, error) {
    
    roomID := req.RoomId
    checkInDate, _ := time.Parse("2006-01-02", req.CheckInDate)
    checkOutDate, _ := time.Parse("2006-01-02", req.CheckOutDate)
    rentalType := req.RentalType // 1=daily, 2=monthly
    
    // Get room details
    room, err := s.repo.GetRoom(ctx, roomID)
    if err != nil {
        return nil, status.Errorf(codes.NotFound, "room not found: %v", err)
    }
    
    // Calculate availability
    availability, err := s.calculateAvailability(ctx, room, checkInDate, checkOutDate, rentalType)
    if err != nil {
        return nil, status.Errorf(codes.Internal, "availability calculation failed: %v", err)
    }
    
    return &pb.GetRoomAvailabilityResponse{
        Success: true,
        Availability: &pb.RoomAvailability{
            RoomId:          roomID,
            TotalCapacity:   int32(room.Capacity),
            AvailableSlots:  int32(availability.AvailableSlots),
            OccupiedSlots:   int32(availability.OccupiedSlots),
            PendingBookings: int32(availability.PendingBookings),
            ConflictingDates: availability.ConflictingDates,
        },
    }, nil
}

func (s *RoomService) calculateAvailability(
    ctx context.Context,
    room *entity.Room,
    checkIn, checkOut time.Time,
    rentalType int32,
) (*AvailabilityResult, error) {
    
    var query string
    var args []interface{}
    
    if rentalType == 1 { // Daily rental
        // Check for overlapping daily bookings
        query = `
        SELECT COUNT(*) 
        FROM bookings b
        WHERE b.room_id = $1 
        AND b.status IN ('pending', 'approved', 'confirmed')
        AND b.rental_type = 1
        AND (
            (b.check_in_date <= $3 AND b.check_out_date > $2) OR
            (b.check_in_date < $3 AND b.check_out_date >= $2) OR
            (b.check_in_date >= $2 AND b.check_out_date <= $3)
        )`
        args = []interface{}{room.RoomID, checkIn, checkOut}
    } else { // Monthly rental
        // Monthly rentals are more restrictive
        query = `
        SELECT COUNT(*) 
        FROM bookings b
        WHERE b.room_id = $1 
        AND b.status IN ('pending', 'approved', 'confirmed')
        AND (
            (b.rental_type = 2) OR -- Any monthly booking conflicts
            (b.rental_type = 1 AND (
                (b.check_in_date <= $3 AND b.check_out_date > $2)
            ))
        )
        AND (
            (b.check_in_date <= $3 AND b.check_out_date > $2) OR
            (b.check_in_date < $3 AND b.check_out_date >= $2) OR
            (b.check_in_date >= $2 AND b.check_out_date <= $3)
        )`
        args = []interface{}{room.RoomID, checkIn, checkOut}
    }
    
    var conflictingBookings int
    err := s.db.QueryRowContext(ctx, query, args...).Scan(&conflictingBookings)
    if err != nil {
        return nil, err
    }
    
    // Calculate available slots
    availableSlots := room.Capacity - conflictingBookings
    if availableSlots < 0 {
        availableSlots = 0
    }
    
    // Get pending bookings count
    pendingQuery := `
    SELECT COUNT(*) 
    FROM bookings b
    WHERE b.room_id = $1 
    AND b.status = 'pending'
    AND b.check_in_date <= $3 
    AND b.check_out_date > $2`
    
    var pendingBookings int
    err = s.db.QueryRowContext(ctx, pendingQuery, room.RoomID, checkIn, checkOut).Scan(&pendingBookings)
    if err != nil {
        pendingBookings = 0
    }
    
    return &AvailabilityResult{
        AvailableSlots:  availableSlots,
        OccupiedSlots:   conflictingBookings,
        PendingBookings: pendingBookings,
        ConflictingDates: []string{}, // TODO: implement if needed
    }, nil
}
```

### **Dynamic Pricing Calculation**
```go
// Backend dynamic pricing dengan complex business rules
func (s *RoomService) GetRoomRates(
    ctx context.Context,
    req *pb.GetRoomRatesRequest,
) (*pb.GetRoomRatesResponse, error) {
    
    roomID := req.RoomId
    tenantType := req.TenantType
    
    // Get room details
    room, err := s.repo.GetRoom(ctx, roomID)
    if err != nil {
        return nil, status.Errorf(codes.NotFound, "room not found")
    }
    
    // Calculate base rates
    baseRates := s.getBaseRates(room.Gender, tenantType)
    
    // Apply multipliers
    finalRates := s.applyPricingMultipliers(baseRates, room)
    
    return &pb.GetRoomRatesResponse{
        Success: true,
        Rates: &pb.RoomRates{
            DailyRate:   int64(finalRates.Daily),
            MonthlyRate: int64(finalRates.Monthly),
            Currency:    "IDR",
            TenantType:  tenantType,
            ValidUntil:  time.Now().Add(24 * time.Hour).Unix(),
        },
    }, nil
}

func (s *RoomService) getBaseRates(roomGender, tenantType string) *RoomRates {
    baseRates := map[string]map[string]*RoomRates{
        "mahasiswa": {
            "laki_laki":   {Daily: 100000, Monthly: 300000},
            "perempuan":   {Daily: 100000, Monthly: 350000},
            "VIP":         {Daily: 150000, Monthly: 500000},
            "ruang_rapat": {Daily: 500000, Monthly: 0}, // No monthly rate
        },
        "non_mahasiswa": {
            "laki_laki":   {Daily: 150000, Monthly: 500000},
            "perempuan":   {Daily: 150000, Monthly: 500000},
            "VIP":         {Daily: 150000, Monthly: 500000},
            "ruang_rapat": {Daily: 500000, Monthly: 0},
        },
    }
    
    if rates, exists := baseRates[tenantType][roomGender]; exists {
        return rates
    }
    
    // Fallback to mahasiswa laki_laki rates
    return baseRates["mahasiswa"]["laki_laki"]
}

func (s *RoomService) applyPricingMultipliers(baseRates *RoomRates, room *entity.Room) *RoomRates {
    multiplier := 1.0
    
    // Floor multiplier (higher floors cost more)
    if room.Floor > 3 {
        multiplier += 0.1
    }
    
    // Amenities multiplier
    if len(room.Amenities) > 0 {
        for _, amenity := range room.Amenities {
            switch amenity {
            case "AC":
                multiplier += 0.15
            case "Private Bathroom":
                multiplier += 0.20
            case "WiFi":
                multiplier += 0.05
            case "Balcony":
                multiplier += 0.10
            }
        }
    }
    
    // Building quality multiplier
    if room.Building == "Tower A" || room.Building == "Tower B" {
        multiplier += 0.10 // Premium buildings
    }
    
    // Capacity multiplier (larger rooms cost more per person)
    if room.Capacity > 2 {
        multiplier += float64(room.Capacity-2) * 0.05
    }
    
    return &RoomRates{
        Daily:   int(float64(baseRates.Daily) * multiplier),
        Monthly: int(float64(baseRates.Monthly) * multiplier),
    }
}
```

---

## 🎯 Advanced Features

### **Room Recommendation Algorithm**
```javascript
// Smart room recommendation based on tenant profile
const generateRoomRecommendations = (rooms, tenant, preferences) => {
  return rooms
    .filter(room => room.isEligible)
    .map(room => ({
      ...room,
      score: calculateRecommendationScore(room, tenant, preferences)
    }))
    .sort((a, b) => b.score - a.score)
    .slice(0, 5); // Top 5 recommendations
};

const calculateRecommendationScore = (room, tenant, preferences) => {
  let score = 0;
  
  // Base eligibility score
  score += 50;
  
  // Distance from campus (closer is better for students)
  if (tenant.tenantType === 'mahasiswa') {
    const distanceScore = Math.max(0, 25 - tenant.distanceFromCampus) * 2;
    score += distanceScore;
  }
  
  // Price preference (if specified)
  if (preferences.maxBudget) {
    const priceScore = room.dynamicRates.monthly <= preferences.maxBudget ? 20 : 0;
    score += priceScore;
  }
  
  // Amenities matching
  if (preferences.preferredAmenities?.length > 0) {
    const amenityMatches = preferences.preferredAmenities.filter(amenity =>
      room.amenities?.includes(amenity)
    ).length;
    score += amenityMatches * 5;
  }
  
  // Floor preference
  if (preferences.floorPreference) {
    if (preferences.floorPreference === 'high' && room.floor > 3) score += 10;
    if (preferences.floorPreference === 'low' && room.floor <= 3) score += 10;
  }
  
  // Availability bonus (more available slots = higher score)
  score += (room.availableSlots / room.capacity) * 15;
  
  // Building quality bonus
  if (room.building === 'Tower A' || room.building === 'Tower B') {
    score += 10;
  }
  
  return Math.round(score);
};
```

### **Booking Conflict Detection**
```sql
-- Advanced booking conflict detection
CREATE OR REPLACE FUNCTION check_booking_conflicts(
    p_room_id INTEGER,
    p_check_in_date DATE,
    p_check_out_date DATE,
    p_rental_type INTEGER,
    p_exclude_booking_id INTEGER DEFAULT NULL
) RETURNS TABLE (
    conflict_type TEXT,
    conflicting_booking_id INTEGER,
    tenant_name TEXT,
    conflict_start DATE,
    conflict_end DATE
) AS $$
BEGIN
    RETURN QUERY
    SELECT 
        CASE 
            WHEN b.rental_type = 2 THEN 'monthly_rental'
            WHEN b.rental_type = 1 THEN 'daily_rental'
            ELSE 'unknown'
        END as conflict_type,
        b.booking_id as conflicting_booking_id,
        t.name as tenant_name,
        b.check_in_date as conflict_start,
        b.check_out_date as conflict_end
    FROM bookings b
    JOIN tenants t ON b.tenant_id = t.tenant_id
    WHERE b.room_id = p_room_id
    AND b.status IN ('pending', 'approved', 'confirmed')
    AND (p_exclude_booking_id IS NULL OR b.booking_id != p_exclude_booking_id)
    AND (
        -- Check for date overlaps
        (b.check_in_date <= p_check_out_date AND b.check_out_date > p_check_in_date) OR
        (b.check_in_date < p_check_out_date AND b.check_out_date >= p_check_in_date) OR
        (b.check_in_date >= p_check_in_date AND b.check_out_date <= p_check_out_date)
    )
    -- Additional business rules
    AND (
        -- Monthly rentals conflict with everything
        (p_rental_type = 2 OR b.rental_type = 2) OR
        -- Daily rentals only conflict with overlapping periods
        (p_rental_type = 1 AND b.rental_type = 1)
    )
    ORDER BY b.check_in_date;
END;
$$ LANGUAGE plpgsql;
```

---

**🎯 Summary**: Sistem pemilihan dan booking kamar ini mengintegrasikan dynamic pricing, real-time availability checking, smart filtering, dan complex business logic untuk memberikan pengalaman booking yang optimal. Frontend menyediakan UI yang intuitif dengan real-time calculations, sementara backend mengimplementasikan algoritma bisnis yang robust dengan performance optimization.
