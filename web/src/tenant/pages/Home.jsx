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
  HStack,
  Icon,
  Image,
  Input,
  Select,
  FormControl,
  FormLabel,
  useColorModeValue,
  useBreakpointValue
} from '@chakra-ui/react';
import { FaSearch, FaBed, FaUsers, FaWifi, FaShower, FaLock } from 'react-icons/fa';
import { useNavigate } from 'react-router-dom';
import TenantLayout from '../components/layout/TenantLayout';
import RoomCard from '../components/room/RoomCard';
import roomService from '../services/roomService';

const Home = () => {
  const [popularRooms, setPopularRooms] = useState([]);
  const [loading, setLoading] = useState(true);
  const [searchParams, setSearchParams] = useState({
    classification: '',
    checkIn: '',
    checkOut: ''
  });
  const navigate = useNavigate();
  
  const handleSearchChange = (e) => {
    const { name, value } = e.target;
    setSearchParams(prev => ({ ...prev, [name]: value }));
  };
  
  const handleSearch = () => {
    // Build query string for search
    const params = new URLSearchParams();
    if (searchParams.classification) {
      params.append('classification', searchParams.classification);
    }
    if (searchParams.checkIn) {
      params.append('checkIn', searchParams.checkIn);
    }
    if (searchParams.checkOut) {
      params.append('checkOut', searchParams.checkOut);
    }
    
    navigate(`/tenant/rooms?${params.toString()}`);
  };
  
  useEffect(() => {
    const fetchPopularRooms = async () => {
      setLoading(true);
      try {
        // Get featured/popular rooms
        const response = await roomService.getRooms({ limit: 3 });
        setPopularRooms(response.rooms || []);
      } catch (error) {
        console.error('Failed to fetch popular rooms:', error);
      } finally {
        setLoading(false);
      }
    };
    
    fetchPopularRooms();
  }, []);
  
  return (
    <TenantLayout showHero>
      {/* Search Bar Section */}
      <Box
        position="relative"
        top="-100px"
        mx="auto"
        maxW="container.lg"
        px={4}
        zIndex={10}
      >
        <Box 
          bg={useColorModeValue('white', 'gray.800')} 
          p={6} 
          borderRadius="lg"
          boxShadow="xl"
        >
          <Heading as="h2" size="md" mb={4}>Find Your Perfect Room</Heading>
          <Flex 
            direction={{ base: 'column', md: 'row' }}
            gap={4}
            align="flex-end"
          >
            <FormControl>
              <FormLabel>Room Type</FormLabel>
              <Select 
                name="classification"
                placeholder="Any type"
                value={searchParams.classification}
                onChange={handleSearchChange}
              >
                <option value="perempuan">Female Students</option>
                <option value="laki_laki">Male Students</option>
                <option value="VIP">VIP Room</option>
                <option value="ruang_rapat">Meeting Room</option>
              </Select>
            </FormControl>
            
            <FormControl>
              <FormLabel>Check In</FormLabel>
              <Input 
                name="checkIn"
                type="date"
                value={searchParams.checkIn}
                onChange={handleSearchChange}
              />
            </FormControl>
            
            <FormControl>
              <FormLabel>Check Out</FormLabel>
              <Input 
                name="checkOut"
                type="date"
                value={searchParams.checkOut}
                onChange={handleSearchChange}
              />
            </FormControl>
            
            <Button
              colorScheme="brand"
              size="lg"
              leftIcon={<FaSearch />}
              onClick={handleSearch}
              width={{ base: '100%', md: 'auto' }}
            >
              Search
            </Button>
          </Flex>
        </Box>
      </Box>
      
      {/* Featured Rooms Section */}
      <Container maxW="container.xl" mt={{ base: '-50px', md: '-80px' }}>
        <Box py={10}>
          <Heading as="h2" size="xl" mb={6}>Featured Rooms</Heading>
          <SimpleGrid columns={{ base: 1, md: 2, lg: 3 }} spacing={8}>
            {popularRooms.map(room => (
              <RoomCard key={room.room_id} room={room} />
            ))}
          </SimpleGrid>
          
          <Flex justify="center" mt={8}>
            <Button 
              as="a" 
              href="/tenant/rooms" 
              colorScheme="brand" 
              variant="outline" 
              size="lg"
            >
              View All Rooms
            </Button>
          </Flex>
        </Box>
        
        {/* Features Section */}
        <Box py={12}>
          <Heading as="h2" size="xl" mb={10} textAlign="center">
            Why Choose Our Rusunawa?
          </Heading>
          
          <SimpleGrid columns={{ base: 1, md: 2, lg: 3 }} spacing={10}>
            <Feature 
              icon={FaBed}
              title="Comfortable Rooms"
              text="Our rooms are designed with comfort in mind, featuring quality furniture and ample space."
            />
            <Feature 
              icon={FaWifi}
              title="Free WiFi"
              text="Stay connected with high-speed internet access available in all our facilities."
            />
            <Feature 
              icon={FaUsers}
              title="Student Community"
              text="Join a vibrant community of students and professionals from diverse backgrounds."
            />
            <Feature 
              icon={FaShower}
              title="Clean Facilities"
              text="We maintain high standards of cleanliness throughout our shared spaces."
            />
            <Feature 
              icon={FaLock}
              title="Secure Environment"
              text="Your safety is our priority with 24/7 security personnel and CCTV monitoring."
            />
          </SimpleGrid>
        </Box>
        
        {/* Testimonials Section */}
        <Box py={12}>
          <Heading as="h2" size="xl" mb={8} textAlign="center">
            What Our Tenants Say
          </Heading>
          
          <SimpleGrid columns={{ base: 1, md: 3 }} spacing={10}>
            <Testimonial 
              name="Andi Saputra"
              role="Student"
              content="The rooms are clean and comfortable. I've been living here for 2 years and it feels like home."
              avatar="https://images.unsplash.com/photo-1500648767791-00dcc994a43e?ixlib=rb-4.0.3"
            />
            <Testimonial 
              name="Siti Nuraini"
              role="Student"
              content="The community is amazing. I've made so many friends here, and the facilities are well-maintained."
              avatar="https://images.unsplash.com/photo-1494790108377-be9c29b29330?ixlib=rb-4.0.3"
            />
            <Testimonial 
              name="Budi Santoso"
              role="Working Professional"
              content="The location is perfect, and the rooms are affordable. Great value for the price!"
              avatar="https://images.unsplash.com/photo-1599566150163-29194dcaad36?ixlib=rb-4.0.3"
            />
          </SimpleGrid>
        </Box>
      </Container>
    </TenantLayout>
  );
};

// Feature component for homepage
const Feature = ({ icon, title, text }) => {
  return (
    <VStack spacing={4} align="center" textAlign="center">
      <Flex
        w={16}
        h={16}
        align={'center'}
        justify={'center'}
        color={'white'}
        rounded={'full'}
        bg={'brand.500'}
        mb={1}
      >
        <Icon as={icon} w={8} h={8} />
      </Flex>
      <Text fontWeight={600} fontSize="lg">{title}</Text>
      <Text color={'gray.600'}>{text}</Text>
    </VStack>
  );
};

// Testimonial component for homepage
const Testimonial = ({ content, avatar, name, role }) => {
  return (
    <Box
      boxShadow={'lg'}
      maxW={'640px'}
      direction={{ base: 'column-reverse', md: 'row' }}
      width={'full'}
      rounded={'xl'}
      p={10}
      justifyContent={'space-between'}
      position={'relative'}
      bg={useColorModeValue('white', 'gray.800')}
    >
      <Flex
        direction={'column'}
        textAlign={'left'}
        justifyContent={'space-between'}
      >
        <Text
          fontSize={'xl'}
          fontWeight={400}
          mb={4}
        >
          "{content}"
        </Text>
        <HStack spacing={4} align={'center'}>
          <Image
            alt={'Avatar'}
            borderRadius={'full'}
            boxSize={'50px'}
            src={avatar}
          />
          <VStack spacing={0} align={'flex-start'}>
            <Text fontWeight={600}>{name}</Text>
            <Text fontSize={'sm'} color={useColorModeValue('gray.600', 'gray.400')}>
              {role}
            </Text>
          </VStack>
        </HStack>
      </Flex>
    </Box>
  );
};

export default Home;
