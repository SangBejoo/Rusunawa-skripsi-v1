# Alur Pemilihan Kamar Penyewa - Detail Implementation

## Overview
Alur pemilihan kamar menggunakan dynamic pricing system dengan filter multi-criteria dan real-time availability checking. Sistem mempertimbangkan tipe penyewa, gender matching, dan kapasitas kamar.

## 1. Room Discovery & Listing Flow

### A. Room Listing Process
Proses dimulai dari halaman utama dimana penyewa dapat melihat daftar kamar yang tersedia. Sistem menampilkan preview kamar dengan informasi dasar seperti harga, kapasitas, dan fasilitas utama. Data ditampilkan dengan pagination untuk performa yang optimal.

### B. Advanced Filtering System
```javascript
// Advanced filtering dengan multiple criteria
const applyFilters = (rooms, filters) => {
  return rooms.filter(room => {
    // Gender matching validation
    const genderMatch = validateGenderMatch(userGender, room.classification);
    
    // Price range filtering
    const priceInRange = room.calculatedPrice >= filters.minPrice && 
                        room.calculatedPrice <= filters.maxPrice;
    
    // Capacity validation
    const capacityMatch = room.capacity >= filters.requiredCapacity;
    
    // Amenities filtering
    const amenitiesMatch = filters.amenities.every(required => 
      room.amenities.some(available => available.name === required)
    );
    
    // Availability for selected dates
    const isAvailable = checkRoomAvailability(room.room_id, filters.checkIn, filters.checkOut);
    
    return genderMatch && priceInRange && capacityMatch && amenitiesMatch && isAvailable;
  });
};
```

## 2. Dynamic Pricing Algorithm

### A. Real-time Price Calculation
Sistem menggunakan matrix pricing yang menghitung harga secara real-time berdasarkan kombinasi faktor:

```go
// Dynamic pricing calculation
func CalculateRoomPrice(tenantType, roomClassification, rentalType string, duration int) (float64, error) {
    baseRates := map[string]map[string]map[string]float64{
        "mahasiswa": {
            "laki_laki": {"bulanan": 300000, "harian": 100000},
            "perempuan": {"bulanan": 350000, "harian": 100000},
        },
        "non_mahasiswa": {
            "laki_laki":   {"bulanan": 500000, "harian": 150000},
            "perempuan":   {"bulanan": 500000, "harian": 150000},
            "VIP":         {"bulanan": 500000, "harian": 150000},
            "ruang_rapat": {"harian": 500000},
        },
    }
    
    baseRate := baseRates[tenantType][roomClassification][rentalType]
    
    // Apply duration-based discounts
    discountFactor := calculateDiscountFactor(duration, rentalType)
    
    // Apply seasonal adjustments
    seasonalMultiplier := getSeasonalMultiplier(time.Now())
    
    finalPrice := baseRate * discountFactor * seasonalMultiplier
    
    return finalPrice, nil
}

// Discount calculation for long-term rentals
func calculateDiscountFactor(duration int, rentalType string) float64 {
    if rentalType == "bulanan" && duration >= 6 {
        return 0.9 // 10% discount for 6+ months
    } else if rentalType == "bulanan" && duration >= 12 {
        return 0.8 // 20% discount for 12+ months
    }
    return 1.0 // No discount
}
```

### B. Price Display Logic
Frontend menampilkan harga dengan breakdown yang jelas, termasuk diskon jika ada:

```javascript
const PriceDisplay = ({ room, duration, rentalType }) => {
  const basePrice = calculateBasePrice(room, rentalType);
  const discount = calculateDiscount(duration, rentalType);
  const finalPrice = basePrice * (1 - discount);
  
  return (
    <div className="price-breakdown">
      <div className="base-price">
        Harga dasar: Rp {basePrice.toLocaleString()}
      </div>
      {discount > 0 && (
        <div className="discount">
          Diskon ({(discount * 100).toFixed(0)}%): -Rp {(basePrice * discount).toLocaleString()}
        </div>
      )}
      <div className="final-price">
        Total: Rp {finalPrice.toLocaleString()}
      </div>
    </div>
  );
};
```

## 3. Room Availability Algorithm

### A. Conflict Detection System
Sistem menggunakan algoritma overlap detection yang sophisticated untuk mendeteksi konflik booking:

```sql
-- Advanced availability checking dengan status consideration
WITH booking_conflicts AS (
    SELECT b.room_id, b.check_in, b.check_out, b.status
    FROM bookings b
    WHERE b.room_id = :target_room_id
    AND b.status IN ('approved', 'pending', 'checked_in')
    AND (
        -- Check all possible overlap scenarios
        (b.check_in <= :new_check_in AND b.check_out > :new_check_in) OR
        (b.check_in < :new_check_out AND b.check_out >= :new_check_out) OR
        (b.check_in >= :new_check_in AND b.check_out <= :new_check_out) OR
        (b.check_in <= :new_check_in AND b.check_out >= :new_check_out)
    )
),
maintenance_blocks AS (
    SELECT m.room_id, m.start_date, m.end_date
    FROM room_maintenance m
    WHERE m.room_id = :target_room_id
    AND m.is_active = true
    AND (
        (m.start_date <= :new_check_in AND m.end_date > :new_check_in) OR
        (m.start_date < :new_check_out AND m.end_date >= :new_check_out) OR
        (m.start_date >= :new_check_in AND m.end_date <= :new_check_out)
    )
)
SELECT 
    CASE 
        WHEN EXISTS (SELECT 1 FROM booking_conflicts) 
             OR EXISTS (SELECT 1 FROM maintenance_blocks) 
        THEN false 
        ELSE true 
    END as is_available;
```

### B. Real-time Availability Updates
Frontend menggunakan polling atau WebSocket untuk update availability real-time:

```javascript
const useRoomAvailability = (roomId, checkIn, checkOut) => {
  const [isAvailable, setIsAvailable] = useState(null);
  const [isLoading, setIsLoading] = useState(true);
  
  useEffect(() => {
    const checkAvailability = async () => {
      setIsLoading(true);
      try {
        const response = await api.get(`/rooms/${roomId}/availability`, {
          params: { check_in: checkIn, check_out: checkOut }
        });
        setIsAvailable(response.data.available);
      } catch (error) {
        console.error('Availability check failed:', error);
        setIsAvailable(false);
      } finally {
        setIsLoading(false);
      }
    };
    
    checkAvailability();
    
    // Poll every 30 seconds for updates
    const interval = setInterval(checkAvailability, 30000);
    return () => clearInterval(interval);
  }, [roomId, checkIn, checkOut]);
  
  return { isAvailable, isLoading };
};
```

## 4. Gender Matching & Validation

### A. Gender Compatibility Rules
Sistem memiliki aturan strict untuk gender matching:

```go
func ValidateGenderMatch(tenantGender, roomClassification string) (bool, error) {
    genderRules := map[string][]string{
        "laki_laki": {"L"},           // Hanya laki-laki
        "perempuan": {"P"},           // Hanya perempuan
        "VIP":       {"L", "P"},      // Both genders allowed
        "ruang_rapat": {"L", "P", "U"}, // Universal access
    }
    
    allowedGenders, exists := genderRules[roomClassification]
    if !exists {
        return false, fmt.Errorf("unknown room classification: %s", roomClassification)
    }
    
    for _, allowed := range allowedGenders {
        if tenantGender == allowed {
            return true, nil
        }
    }
    
    return false, nil
}
```

### B. Frontend Gender Validation
```javascript
const GenderCompatibilityIndicator = ({ room, userGender }) => {
  const isCompatible = checkGenderCompatibility(userGender, room.classification);
  
  if (!isCompatible) {
    return (
      <div className="bg-red-100 border border-red-400 text-red-700 px-4 py-3 rounded">
        <span className="block sm:inline">
          ⚠️ Kamar ini tidak sesuai dengan jenis kelamin Anda
        </span>
      </div>
    );
  }
  
  return (
    <div className="bg-green-100 border border-green-400 text-green-700 px-4 py-3 rounded">
      <span className="block sm:inline">
        ✅ Kamar ini sesuai untuk Anda
      </span>
    </div>
  );
};
```

## 5. Room Detail & Preview System

### A. Interactive Room Gallery
Sistem menampilkan galeri foto interaktif dengan preview 360° jika tersedia:

```javascript
const RoomGallery = ({ images, room360Url }) => {
  const [currentImage, setCurrentImage] = useState(0);
  const [showVirtual, setShowVirtual] = useState(false);
  
  return (
    <div className="room-gallery">
      <div className="main-image">
        <img 
          src={images[currentImage]?.url} 
          alt={`Room view ${currentImage + 1}`}
          className="w-full h-96 object-cover rounded-lg"
        />
        {room360Url && (
          <button 
            onClick={() => setShowVirtual(true)}
            className="absolute top-4 right-4 bg-blue-500 text-white px-4 py-2 rounded"
          >
            360° View
          </button>
        )}
      </div>
      
      <div className="thumbnail-grid grid grid-cols-4 gap-2 mt-4">
        {images.map((image, index) => (
          <img
            key={index}
            src={image.thumbnail}
            alt={`Thumbnail ${index + 1}`}
            className={`cursor-pointer rounded ${
              index === currentImage ? 'ring-2 ring-blue-500' : ''
            }`}
            onClick={() => setCurrentImage(index)}
          />
        ))}
      </div>
      
      {showVirtual && room360Url && (
        <Virtual360Viewer url={room360Url} onClose={() => setShowVirtual(false)} />
      )}
    </div>
  );
};
```

### B. Amenities & Facilities Display
```javascript
const AmenitiesGrid = ({ amenities }) => {
  const amenityIcons = {
    'wifi': '📶',
    'ac': '❄️',
    'tv': '📺',
    'kulkas': '🧊',
    'lemari': '🚪',
    'meja_belajar': '📚',
    'kamar_mandi_dalam': '🚿',
    'balkon': '🏞️',
    'parking': '🅿️'
  };
  
  return (
    <div className="amenities-grid grid grid-cols-2 md:grid-cols-3 gap-4">
      {amenities.map((amenity, index) => (
        <div key={index} className="flex items-center space-x-2 p-3 bg-gray-50 rounded-lg">
          <span className="text-2xl">{amenityIcons[amenity.type] || '✨'}</span>
          <span className="text-sm font-medium">{amenity.name}</span>
        </div>
      ))}
    </div>
  );
};
```

## 6. Smart Recommendation System

### A. Similar Rooms Algorithm
```go
func GetSimilarRooms(targetRoom *Room, userPreferences *UserPreferences) ([]*Room, error) {
    query := `
        SELECT r.*, 
               -- Calculate similarity score
               (
                   -- Price similarity (weight: 30%)
                   (1 - ABS(r.base_price - $2) / GREATEST(r.base_price, $2)) * 0.3 +
                   
                   -- Capacity similarity (weight: 20%)
                   (1 - ABS(r.capacity - $3) / GREATEST(r.capacity, $3)) * 0.2 +
                   
                   -- Amenities overlap (weight: 25%)
                   (
                       SELECT COUNT(DISTINCT ra1.amenity_type) * 1.0 / COUNT(DISTINCT ra2.amenity_type)
                       FROM room_amenities ra1
                       JOIN room_amenities ra2 ON ra1.amenity_type = ra2.amenity_type
                       WHERE ra1.room_id = r.room_id AND ra2.room_id = $1
                   ) * 0.25 +
                   
                   -- Distance from campus similarity (weight: 15%)
                   (1 - ABS(r.distance_from_campus - $4) / GREATEST(r.distance_from_campus, $4)) * 0.15 +
                   
                   -- Floor preference (weight: 10%)
                   CASE WHEN r.floor_number = $5 THEN 0.1 ELSE 0 END
                   
               ) as similarity_score
        FROM rooms r
        WHERE r.room_id != $1
        AND r.classification = $6
        AND r.is_available = true
        ORDER BY similarity_score DESC
        LIMIT 5;
    `
    
    rows, err := db.Query(query, 
        targetRoom.ID, 
        targetRoom.BasePrice, 
        targetRoom.Capacity,
        targetRoom.DistanceFromCampus,
        userPreferences.PreferredFloor,
        targetRoom.Classification,
    )
    
    // Process results...
    return similarRooms, nil
}
```

### B. Personalized Recommendations
```javascript
const PersonalizedRecommendations = ({ userId, currentRoom }) => {
  const [recommendations, setRecommendations] = useState([]);
  
  useEffect(() => {
    const fetchRecommendations = async () => {
      try {
        const response = await api.get(`/recommendations/rooms`, {
          params: {
            user_id: userId,
            current_room_id: currentRoom?.id,
            limit: 4
          }
        });
        setRecommendations(response.data.rooms);
      } catch (error) {
        console.error('Failed to fetch recommendations:', error);
      }
    };
    
    fetchRecommendations();
  }, [userId, currentRoom?.id]);
  
  return (
    <div className="recommendations-section">
      <h3 className="text-lg font-semibold mb-4">Rekomendasi Untuk Anda</h3>
      <div className="grid grid-cols-1 md:grid-cols-2 gap-4">
        {recommendations.map(room => (
          <RecommendationCard 
            key={room.id} 
            room={room} 
            reason={room.recommendation_reason}
          />
        ))}
      </div>
    </div>
  );
};
```

## 7. Advanced Search & Filters

### A. Multi-criteria Search Engine
```javascript
const AdvancedSearchFilters = ({ onFilterChange }) => {
  const [filters, setFilters] = useState({
    priceRange: [0, 1000000],
    capacity: 1,
    amenities: [],
    classification: '',
    floor: '',
    availability: 'available_now',
    sortBy: 'price_low_to_high'
  });
  
  const handleFilterChange = (key, value) => {
    const newFilters = { ...filters, [key]: value };
    setFilters(newFilters);
    onFilterChange(newFilters);
  };
  
  return (
    <div className="filters-panel bg-white p-6 rounded-lg shadow">
      {/* Price Range Slider */}
      <div className="filter-group mb-6">
        <label className="block text-sm font-medium text-gray-700 mb-2">
          Rentang Harga
        </label>
        <PriceRangeSlider
          min={0}
          max={1000000}
          value={filters.priceRange}
          onChange={(value) => handleFilterChange('priceRange', value)}
        />
      </div>
      
      {/* Amenities Multi-select */}
      <div className="filter-group mb-6">
        <label className="block text-sm font-medium text-gray-700 mb-2">
          Fasilitas
        </label>
        <AmenitiesSelector
          selected={filters.amenities}
          onChange={(amenities) => handleFilterChange('amenities', amenities)}
        />
      </div>
      
      {/* Quick Filters */}
      <div className="quick-filters">
        <button 
          onClick={() => handleFilterChange('availability', 'available_now')}
          className={`filter-btn ${filters.availability === 'available_now' ? 'active' : ''}`}
        >
          Tersedia Sekarang
        </button>
        <button 
          onClick={() => handleFilterChange('sortBy', 'price_low_to_high')}
          className={`filter-btn ${filters.sortBy === 'price_low_to_high' ? 'active' : ''}`}
        >
          Harga Terendah
        </button>
      </div>
    </div>
  );
};
```

## 8. Performance Optimizations

### A. Lazy Loading & Pagination
```javascript
const RoomListWithPagination = () => {
  const [rooms, setRooms] = useState([]);
  const [page, setPage] = useState(1);
  const [hasMore, setHasMore] = useState(true);
  const [loading, setLoading] = useState(false);
  
  const loadMoreRooms = useCallback(async () => {
    if (loading || !hasMore) return;
    
    setLoading(true);
    try {
      const response = await api.get('/rooms', {
        params: { page, limit: 12, ...filters }
      });
      
      const newRooms = response.data.rooms;
      setRooms(prev => [...prev, ...newRooms]);
      setHasMore(newRooms.length === 12);
      setPage(prev => prev + 1);
    } catch (error) {
      console.error('Failed to load rooms:', error);
    } finally {
      setLoading(false);
    }
  }, [page, filters, loading, hasMore]);
  
  // Infinite scroll implementation
  useEffect(() => {
    const handleScroll = () => {
      if (window.innerHeight + window.scrollY >= document.body.offsetHeight - 1000) {
        loadMoreRooms();
      }
    };
    
    window.addEventListener('scroll', handleScroll);
    return () => window.removeEventListener('scroll', handleScroll);
  }, [loadMoreRooms]);
  
  return (
    <div className="room-list">
      <div className="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-3 gap-6">
        {rooms.map(room => (
          <RoomCard key={room.id} room={room} />
        ))}
      </div>
      {loading && <LoadingSpinner />}
    </div>
  );
};
```

### B. Image Optimization & Caching
```javascript
const OptimizedRoomImage = ({ src, alt, className }) => {
  const [imageSrc, setImageSrc] = useState('');
  const [isLoading, setIsLoading] = useState(true);
  const imgRef = useRef();
  
  useEffect(() => {
    const observer = new IntersectionObserver(
      ([entry]) => {
        if (entry.isIntersecting) {
          // Load optimized image based on viewport
          const width = imgRef.current?.offsetWidth || 300;
          const optimizedSrc = `${src}?w=${width}&q=80&f=webp`;
          
          const img = new Image();
          img.onload = () => {
            setImageSrc(optimizedSrc);
            setIsLoading(false);
          };
          img.src = optimizedSrc;
          
          observer.disconnect();
        }
      },
      { threshold: 0.1 }
    );
    
    if (imgRef.current) {
      observer.observe(imgRef.current);
    }
    
    return () => observer.disconnect();
  }, [src]);
  
  return (
    <div ref={imgRef} className={`relative ${className}`}>
      {isLoading && (
        <div className="absolute inset-0 bg-gray-200 animate-pulse rounded" />
      )}
      {imageSrc && (
        <img
          src={imageSrc}
          alt={alt}
          className={`transition-opacity duration-300 ${
            isLoading ? 'opacity-0' : 'opacity-100'
          } ${className}`}
        />
      )}
    </div>
  );
};
```

Alur pemilihan kamar ini mengintegrasikan berbagai algoritma sophisticated untuk memberikan experience yang optimal bagi penyewa, mulai dari filtering cerdas hingga rekomendasi personal yang akurat.
