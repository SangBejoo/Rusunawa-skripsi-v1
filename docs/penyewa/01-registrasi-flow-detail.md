# 🔐 Alur Registrasi Penyewa - Detailed Technical Documentation

## 📋 Overview

Alur registrasi penyewa menggunakan multi-step form dengan validasi real-time, PostGIS location picking, dan algoritma kompleks untuk membedakan mahasiswa vs non-mahasiswa. Frontend menggunakan React dengan Chakra UI dan React Leaflet untuk interactive maps.

---

## 🏗️ Arsitektur Registrasi

### **Frontend Components**
```
Register.jsx
├── Step 1: Account Information
├── Step 2: Personal Information  
├── Step 3: Location Picker (PostGIS)
├── Step 4: Review & Submit
└── Email Verification Flow
```

### **Backend Services**
```
TenantAuth gRPC Service
├── TenantRegister()
├── VerifyEmail()
├── ResendVerificationEmail()
└── TenantLogin()
```

---

## 📝 Step-by-Step Registration Flow

### **Step 1: Account Information**
```jsx
// Basic account setup
const accountFields = {
  fullName: {
    validation: ValidationChain.name,
    required: true,
    minLength: 2,
    maxLength: 100
  },
  email: {
    validation: ValidationChain.email,
    required: true,
    uniqueness: true, // Backend check
    domains: ['gmail.com', 'yahoo.com', 'student.gunadarma.ac.id']
  },
  password: {
    validation: ValidationChain.password,
    required: true,
    minLength: 8,
    strengthCheck: true
  },
  confirmPassword: {
    validation: ValidationChain.confirmPassword,
    required: true,
    mustMatch: 'password'
  }
};
```

### **Step 2: Personal Information**
```jsx
// Dynamic form based on tenant type selection
const personalInfoFlow = (tenantType) => {
  const baseFields = {
    phone: { validation: ValidationChain.phone, required: true },
    gender: { enum: ['L', 'P'], required: true },
    address: { minLength: 10, required: true }
  };

  if (tenantType === 'mahasiswa') {
    return {
      ...baseFields,
      nim: { 
        validation: ValidationChain.nim,
        required: true,
        format: /^\d{9}$/,
        uniqueness: true
      },
      jurusan: {
        enum: jurusanOptions,
        required: true
      },
      isAfirmasi: {
        type: 'boolean',
        default: false,
        description: 'Eligible for affirmative action benefits'
      }
    };
  } else {
    return {
      ...baseFields,
      workPlace: { minLength: 3, required: true },
      occupation: { minLength: 3, required: true }
    };
  }
};
```

### **Step 3: PostGIS Location Picker**
```jsx
// React Leaflet integration dengan PostGIS backend
const LocationPickerFlow = () => {
  const [selectedLocation, setSelectedLocation] = useState(null);
  const [distanceInfo, setDistanceInfo] = useState(null);

  const handleLocationSelect = (latlng) => {
    // Real-time distance calculation
    const distance = calculateHaversineDistance(
      CAMPUS_LOCATION.lat, CAMPUS_LOCATION.lng,
      latlng.lat, latlng.lng
    );

    const eligibility = {
      distance: Math.round(distance * 100) / 100,
      isEligible: distance <= 25, // 25km radius
      coordinates: { latitude: latlng.lat, longitude: latlng.lng }
    };

    setDistanceInfo(eligibility);
    setSelectedLocation(eligibility.coordinates);

    // Update form data
    updateFormData({
      latitude: latlng.lat,
      longitude: latlng.lng,
      distanceFromCampus: eligibility.distance,
      isEligibleByDistance: eligibility.isEligible
    });
  };

  return (
    <MapContainer center={CAMPUS_LOCATION} zoom={12}>
      <TileLayer url="https://{s}.tile.openstreetmap.org/{z}/{x}/{y}.png" />
      
      {/* Campus marker */}
      <Marker position={CAMPUS_LOCATION} icon={CampusIcon}>
        <Popup>Universitas Gunadarma Campus</Popup>
      </Marker>
      
      {/* Selected location marker */}
      {selectedLocation && (
        <Marker position={selectedLocation} icon={HomeIcon}>
          <Popup>
            Your Location<br />
            Distance: {distanceInfo.distance} km<br />
            Eligible: {distanceInfo.isEligible ? 'Yes' : 'No'}
          </Popup>
        </Marker>
      )}
      
      {/* Distance line */}
      {selectedLocation && (
        <Polyline 
          positions={[CAMPUS_LOCATION, selectedLocation]}
          color={distanceInfo.isEligible ? 'green' : 'red'}
          weight={3}
        />
      )}
      
      <MapClickHandler onMapClick={handleLocationSelect} />
    </MapContainer>
  );
};
```

### **Step 4: Review & Submit**
```jsx
// Final validation dan submission
const handleSubmitRegistration = async () => {
  try {
    setIsLoading(true);

    // Final validation check
    const validationResult = await validateCompleteForm(formData);
    if (!validationResult.isValid) {
      throw new Error(validationResult.errors.join(', '));
    }

    // Submit registration
    const registrationPayload = {
      // Account info
      email: formData.email,
      password: formData.password,
      fullName: formData.fullName,
      
      // Personal info
      phone: formData.phone,
      gender: formData.gender,
      address: formData.address,
      tenantType: formData.tenantType,
      
      // Location info
      latitude: formData.latitude,
      longitude: formData.longitude,
      distanceFromCampus: formData.distanceFromCampus,
      
      // Conditional fields
      ...(formData.tenantType === 'mahasiswa' ? {
        nim: formData.nim,
        jurusan: formData.jurusan,
        isAfirmasi: formData.isAfirmasi
      } : {
        workPlace: formData.workPlace,
        occupation: formData.occupation
      })
    };

    const response = await tenantAuthService.register(registrationPayload);
    
    if (response.success) {
      toast({
        title: 'Registration Successful',
        description: 'Please check your email for verification link',
        status: 'success'
      });
      
      navigate('/tenant/verification-prompt', {
        state: { email: formData.email }
      });
    }
  } catch (error) {
    toast({
      title: 'Registration Failed',
      description: error.message,
      status: 'error'
    });
  } finally {
    setIsLoading(false);
  }
};
```

---

## 🧮 Algoritma & Validasi

### **1. Haversine Distance Algorithm**
```javascript
// Precise geographical distance calculation
const calculateHaversineDistance = (lat1, lon1, lat2, lon2) => {
  const R = 6371; // Earth's radius in kilometers
  
  // Convert degrees to radians
  const toRadians = (degrees) => degrees * (Math.PI / 180);
  
  const dLat = toRadians(lat2 - lat1);
  const dLon = toRadians(lon2 - lon1);
  
  const a = Math.sin(dLat / 2) * Math.sin(dLat / 2) +
    Math.cos(toRadians(lat1)) * Math.cos(toRadians(lat2)) * 
    Math.sin(dLon / 2) * Math.sin(dLon / 2);
  
  const c = 2 * Math.atan2(Math.sqrt(a), Math.sqrt(1 - a));
  
  return R * c; // Distance in kilometers
};

// Campus eligibility validation
const CAMPUS_LOCATION = {
  lat: -6.371355292523935, // Universitas Gunadarma
  lng: 106.82418567314572
};

const validateCampusEligibility = (userLocation) => {
  const distance = calculateHaversineDistance(
    CAMPUS_LOCATION.lat, CAMPUS_LOCATION.lng,
    userLocation.lat, userLocation.lng
  );
  
  return {
    distance: Math.round(distance * 100) / 100,
    isEligible: distance <= 25, // 25km maximum distance
    campusCoordinates: CAMPUS_LOCATION
  };
};
```

### **2. Multi-Layer Validation Chain**
```javascript
const ValidationChain = {
  // Email validation dengan domain whitelist
  email: (value) => {
    if (!value) return { isValid: false, error: 'Email is required' };
    
    const emailRegex = /^[^\s@]+@[^\s@]+\.[^\s@]+$/;
    if (!emailRegex.test(value)) {
      return { isValid: false, error: 'Invalid email format' };
    }
    
    // Optional domain restriction
    const allowedDomains = [
      'gmail.com', 'yahoo.com', 'hotmail.com', 
      'student.gunadarma.ac.id', 'staff.gunadarma.ac.id'
    ];
    
    const domain = value.split('@')[1]?.toLowerCase();
    if (allowedDomains.length > 0 && !allowedDomains.includes(domain)) {
      return { 
        isValid: false, 
        error: 'Email domain not supported. Please use Gmail, Yahoo, or institutional email.' 
      };
    }
    
    return { isValid: true };
  },

  // Password strength dengan entropy calculation
  password: (value) => {
    if (!value) return { isValid: false, error: 'Password is required' };
    
    if (value.length < 8) {
      return { isValid: false, error: 'Password must be at least 8 characters' };
    }
    
    if (value.length > 128) {
      return { isValid: false, error: 'Password too long (max 128 characters)' };
    }
    
    // Character type checks
    const hasLowercase = /[a-z]/.test(value);
    const hasUppercase = /[A-Z]/.test(value);
    const hasNumbers = /\d/.test(value);
    const hasSpecialChar = /[!@#$%^&*(),.?":{}|<>]/.test(value);
    
    const strengthScore = [
      hasLowercase, hasUppercase, hasNumbers, hasSpecialChar
    ].filter(Boolean).length;
    
    if (strengthScore < 3) {
      return {
        isValid: false,
        error: 'Password must contain at least 3 of: lowercase, uppercase, numbers, special characters'
      };
    }
    
    // Check common passwords
    const commonPasswords = ['password', '12345678', 'qwerty123'];
    if (commonPasswords.includes(value.toLowerCase())) {
      return { isValid: false, error: 'Please choose a more secure password' };
    }
    
    return { 
      isValid: true, 
      strength: strengthScore === 4 ? 'Very Strong' : 'Strong'
    };
  },

  // NIM validation untuk mahasiswa
  nim: (value, tenantType) => {
    if (tenantType !== 'mahasiswa') {
      return { isValid: true }; // NIM not required for non-students
    }
    
    if (!value) {
      return { isValid: false, error: 'NIM is required for students' };
    }
    
    // NIM format: YYYCCNNNN (3 digit year + 2 digit course code + 4 digit student number)
    const nimRegex = /^\d{9}$/;
    if (!nimRegex.test(value)) {
      return { 
        isValid: false, 
        error: 'NIM must be exactly 9 digits (format: YYYCCNNNN)' 
      };
    }
    
    // Validate year (first 3 digits)
    const year = parseInt(value.substring(0, 3));
    const currentYear = new Date().getFullYear() % 1000; // Get last 3 digits of current year
    
    if (year < (currentYear - 10) || year > currentYear) {
      return { 
        isValid: false, 
        error: `Invalid year in NIM. Expected range: ${currentYear - 10} - ${currentYear}` 
      };
    }
    
    // Validate course code (digits 4-5)
    const courseCode = parseInt(value.substring(3, 5));
    const validCourseCodes = [
      11, 12, 13, 14, 15, // Engineering
      21, 22, 23, // Economics
      31, 32, // Psychology, Law
      41, 42, 43  // Computer Science, Information Systems
    ];
    
    if (!validCourseCodes.includes(courseCode)) {
      return { 
        isValid: false, 
        error: 'Invalid course code in NIM' 
      };
    }
    
    return { isValid: true };
  },

  // Phone number validation untuk Indonesia
  phone: (value) => {
    if (!value) return { isValid: false, error: 'Phone number is required' };
    
    // Remove all non-digits
    const cleanPhone = value.replace(/\D/g, '');
    
    // Indonesian phone format validation
    const phoneRegex = /^(08\d{8,11}|628\d{8,11}|\+628\d{8,11})$/;
    
    if (!phoneRegex.test(cleanPhone)) {
      return { 
        isValid: false, 
        error: 'Invalid Indonesian phone number format (08xxxxxxxx or +628xxxxxxxx)' 
      };
    }
    
    // Validate length
    if (cleanPhone.length < 10 || cleanPhone.length > 15) {
      return { 
        isValid: false, 
        error: 'Phone number must be 10-15 digits' 
      };
    }
    
    return { isValid: true, formatted: formatPhoneNumber(cleanPhone) };
  },

  // Name validation
  name: (value) => {
    if (!value) return { isValid: false, error: 'Full name is required' };
    
    if (value.length < 2) {
      return { isValid: false, error: 'Name must be at least 2 characters' };
    }
    
    if (value.length > 100) {
      return { isValid: false, error: 'Name too long (max 100 characters)' };
    }
    
    // Allow letters, spaces, apostrophes, and hyphens
    const nameRegex = /^[a-zA-Z\s'\-\.]+$/;
    if (!nameRegex.test(value)) {
      return { 
        isValid: false, 
        error: 'Name can only contain letters, spaces, apostrophes, and hyphens' 
      };
    }
    
    // Check for inappropriate content
    const inappropriateWords = ['test', 'admin', 'null', 'undefined'];
    if (inappropriateWords.some(word => 
      value.toLowerCase().includes(word.toLowerCase())
    )) {
      return { isValid: false, error: 'Please enter a valid name' };
    }
    
    return { isValid: true };
  }
};
```

### **3. Asynchronous Uniqueness Validation**
```javascript
// Backend validation untuk check uniqueness
const validateUniqueness = async (field, value) => {
  try {
    const response = await fetch(`${API_BASE_URL}/v1/tenants/validate-uniqueness`, {
      method: 'POST',
      headers: {
        'Content-Type': 'application/json',
      },
      body: JSON.stringify({ field, value })
    });
    
    if (!response.ok) {
      throw new Error('Validation service unavailable');
    }
    
    const result = await response.json();
    
    return {
      isValid: result.isUnique,
      error: result.isUnique ? null : `${field} already exists`
    };
  } catch (error) {
    console.error('Uniqueness validation error:', error);
    return {
      isValid: false,
      error: 'Unable to verify uniqueness. Please try again.'
    };
  }
};

// Debounced validation untuk real-time checking
const useDebounceValidation = (value, validator, delay = 500) => {
  const [validationResult, setValidationResult] = useState(null);
  const [isValidating, setIsValidating] = useState(false);
  
  useEffect(() => {
    if (!value) {
      setValidationResult(null);
      return;
    }
    
    setIsValidating(true);
    
    const timeoutId = setTimeout(async () => {
      try {
        const result = await validator(value);
        setValidationResult(result);
      } catch (error) {
        setValidationResult({
          isValid: false,
          error: 'Validation error occurred'
        });
      } finally {
        setIsValidating(false);
      }
    }, delay);
    
    return () => clearTimeout(timeoutId);
  }, [value, validator, delay]);
  
  return { validationResult, isValidating };
};
```

---

## 🗄️ Backend Implementation

### **PostGIS Database Schema**
```sql
-- Enhanced tenants table dengan PostGIS
CREATE TABLE tenants (
    tenant_id SERIAL PRIMARY KEY,
    user_id INTEGER REFERENCES users(user_id),
    
    -- Personal information
    name VARCHAR(100) NOT NULL,
    email VARCHAR(255) UNIQUE NOT NULL,
    phone VARCHAR(20) NOT NULL,
    gender gender_type NOT NULL, -- 'L', 'P', 'U'
    address TEXT NOT NULL,
    
    -- Tenant type specific fields
    tenant_type tenant_type NOT NULL, -- 'mahasiswa', 'non_mahasiswa'
    nim VARCHAR(20) UNIQUE, -- For students only
    jurusan VARCHAR(100), -- For students only
    is_afirmasi BOOLEAN DEFAULT FALSE, -- For students only
    work_place VARCHAR(100), -- For non-students only
    occupation VARCHAR(100), -- For non-students only
    
    -- PostGIS location fields
    latitude DECIMAL(10, 8) NOT NULL,
    longitude DECIMAL(11, 8) NOT NULL,
    location GEOMETRY(POINT, 4326), -- PostGIS point
    distance_from_campus DECIMAL(5, 2), -- Calculated distance in km
    
    -- Status fields
    email_verified BOOLEAN DEFAULT FALSE,
    email_verified_at TIMESTAMPTZ,
    verification_token VARCHAR(255),
    verification_token_expires_at TIMESTAMPTZ,
    
    -- Audit fields
    created_at TIMESTAMPTZ DEFAULT NOW(),
    updated_at TIMESTAMPTZ DEFAULT NOW()
);

-- PostGIS indexes for performance
CREATE INDEX idx_tenants_location ON tenants USING GIST(location);
CREATE INDEX idx_tenants_distance ON tenants(distance_from_campus);
CREATE INDEX idx_tenants_email_verified ON tenants(email_verified);
CREATE INDEX idx_tenants_tenant_type ON tenants(tenant_type);

-- Trigger untuk auto-calculate PostGIS location
CREATE OR REPLACE FUNCTION update_tenant_location()
RETURNS TRIGGER AS $$
DECLARE
    campus_point GEOMETRY;
    distance_km DECIMAL;
BEGIN
    -- Create PostGIS point from coordinates
    NEW.location := ST_SetSRID(ST_MakePoint(NEW.longitude, NEW.latitude), 4326);
    
    -- Calculate distance from campus using PostGIS
    campus_point := ST_SetSRID(ST_MakePoint(106.82418567314572, -6.371355292523935), 4326);
    
    -- Calculate distance in kilometers
    distance_km := ST_Distance(
        ST_Transform(campus_point, 3857),
        ST_Transform(NEW.location, 3857)
    ) / 1000.0;
    
    NEW.distance_from_campus := ROUND(distance_km::numeric, 2);
    NEW.updated_at := NOW();
    
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

CREATE TRIGGER trigger_update_tenant_location
    BEFORE INSERT OR UPDATE OF latitude, longitude ON tenants
    FOR EACH ROW
    EXECUTE FUNCTION update_tenant_location();
```

### **gRPC Service Implementation (Go)**
```go
// TenantAuth service implementation
func (s *TenantAuthService) TenantRegister(
    ctx context.Context, 
    req *pb.TenantRegisterRequest,
) (*pb.TenantRegisterResponse, error) {
    
    // Validate request
    if err := s.validateRegistrationRequest(req); err != nil {
        return nil, status.Errorf(codes.InvalidArgument, "validation failed: %v", err)
    }
    
    // Check email uniqueness
    exists, err := s.repo.EmailExists(ctx, req.Email)
    if err != nil {
        return nil, status.Errorf(codes.Internal, "database error: %v", err)
    }
    if exists {
        return nil, status.Errorf(codes.AlreadyExists, "email already registered")
    }
    
    // Check NIM uniqueness for students
    if req.TenantType == "mahasiswa" && req.Nim != "" {
        nimExists, err := s.repo.NIMExists(ctx, req.Nim)
        if err != nil {
            return nil, status.Errorf(codes.Internal, "database error: %v", err)
        }
        if nimExists {
            return nil, status.Errorf(codes.AlreadyExists, "NIM already registered")
        }
    }
    
    // Hash password
    hashedPassword, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
    if err != nil {
        return nil, status.Errorf(codes.Internal, "password hashing failed: %v", err)
    }
    
    // Generate verification token
    verificationToken := generateVerificationToken()
    tokenExpiry := time.Now().Add(24 * time.Hour) // 24 hour expiry
    
    // Create tenant record
    tenant := &entity.Tenant{
        Name:        req.FullName,
        Email:       req.Email,
        Password:    string(hashedPassword),
        Phone:       req.Phone,
        Gender:      req.Gender,
        Address:     req.Address,
        TenantType:  req.TenantType,
        Latitude:    req.Latitude,
        Longitude:   req.Longitude,
        
        // Student-specific fields
        NIM:         req.Nim,
        Jurusan:     req.Jurusan,
        IsAfirmasi:  req.IsAfirmasi,
        
        // Non-student specific fields
        WorkPlace:   req.WorkPlace,
        Occupation:  req.Occupation,
        
        // Verification fields
        EmailVerified:              false,
        VerificationToken:          verificationToken,
        VerificationTokenExpiresAt: tokenExpiry,
    }
    
    // Save to database with transaction
    tx, err := s.db.BeginTx(ctx, nil)
    if err != nil {
        return nil, status.Errorf(codes.Internal, "transaction error: %v", err)
    }
    defer tx.Rollback()
    
    tenantID, err := s.repo.CreateTenant(ctx, tx, tenant)
    if err != nil {
        return nil, status.Errorf(codes.Internal, "failed to create tenant: %v", err)
    }
    
    // Send verification email
    verificationURL := fmt.Sprintf("%s/tenant/verify-email?token=%s", 
        s.config.FrontendURL, verificationToken)
    
    emailData := &EmailVerificationData{
        Name:            req.FullName,
        Email:           req.Email,
        VerificationURL: verificationURL,
        ExpiryHours:     24,
    }
    
    if err := s.emailService.SendVerificationEmail(ctx, emailData); err != nil {
        // Log error but don't fail registration
        log.Printf("Failed to send verification email: %v", err)
    }
    
    // Commit transaction
    if err := tx.Commit(); err != nil {
        return nil, status.Errorf(codes.Internal, "commit error: %v", err)
    }
    
    return &pb.TenantRegisterResponse{
        Success:   true,
        Message:   "Registration successful. Please check your email for verification.",
        TenantId:  tenantID,
        Email:     req.Email,
    }, nil
}

// Validation helper
func (s *TenantAuthService) validateRegistrationRequest(req *pb.TenantRegisterRequest) error {
    // Email validation
    if !isValidEmail(req.Email) {
        return fmt.Errorf("invalid email format")
    }
    
    // Password validation
    if len(req.Password) < 8 {
        return fmt.Errorf("password must be at least 8 characters")
    }
    
    // Tenant type validation
    if req.TenantType != "mahasiswa" && req.TenantType != "non_mahasiswa" {
        return fmt.Errorf("invalid tenant type")
    }
    
    // Student-specific validation
    if req.TenantType == "mahasiswa" {
        if req.Nim == "" {
            return fmt.Errorf("NIM is required for students")
        }
        if !isValidNIM(req.Nim) {
            return fmt.Errorf("invalid NIM format")
        }
        if req.Jurusan == "" {
            return fmt.Errorf("jurusan is required for students")
        }
    }
    
    // Location validation
    if req.Latitude < -90 || req.Latitude > 90 {
        return fmt.Errorf("invalid latitude")
    }
    if req.Longitude < -180 || req.Longitude > 180 {
        return fmt.Errorf("invalid longitude")
    }
    
    // Distance validation (optional business rule)
    distance := calculateDistance(
        req.Latitude, req.Longitude,
        -6.371355292523935, 106.82418567314572, // Campus coordinates
    )
    if distance > 25 { // 25km limit
        return fmt.Errorf("location too far from campus (%.2f km)", distance)
    }
    
    return nil
}
```

---

## 📧 Email Verification Flow

### **Frontend Email Verification**
```jsx
// Email verification page
const EmailVerification = () => {
  const [searchParams] = useSearchParams();
  const [verifying, setVerifying] = useState(true);
  const [result, setResult] = useState(null);
  const navigate = useNavigate();
  const toast = useToast();
  
  useEffect(() => {
    const token = searchParams.get('token');
    if (!token) {
      setResult({ success: false, message: 'Invalid verification link' });
      setVerifying(false);
      return;
    }
    
    verifyEmail(token);
  }, [searchParams]);
  
  const verifyEmail = async (token) => {
    try {
      const response = await tenantAuthService.verifyEmail({ token });
      
      if (response.success) {
        setResult({ 
          success: true, 
          message: 'Email verified successfully! You can now login.' 
        });
        
        // Auto-redirect to login after 3 seconds
        setTimeout(() => {
          navigate('/tenant/login', {
            state: { 
              message: 'Email verified! Please login to continue.',
              email: response.email 
            }
          });
        }, 3000);
      } else {
        setResult({ 
          success: false, 
          message: response.message || 'Verification failed' 
        });
      }
    } catch (error) {
      setResult({ 
        success: false, 
        message: 'Verification failed. Please try again.' 
      });
    } finally {
      setVerifying(false);
    }
  };
  
  if (verifying) {
    return (
      <Container maxW="md" py={12}>
        <VStack spacing={8}>
          <Spinner size="xl" color="brand.500" />
          <Text>Verifying your email...</Text>
        </VStack>
      </Container>
    );
  }
  
  return (
    <Container maxW="md" py={12}>
      <Card>
        <CardBody textAlign="center">
          <VStack spacing={6}>
            <Icon 
              as={result.success ? CheckCircleIcon : WarningIcon}
              boxSize={12}
              color={result.success ? 'green.500' : 'red.500'}
            />
            <Heading size="lg">
              {result.success ? 'Verification Successful!' : 'Verification Failed'}
            </Heading>
            <Text color="gray.600">{result.message}</Text>
            
            {!result.success && (
              <Button 
                as={RouterLink} 
                to="/tenant/register"
                colorScheme="brand"
              >
                Register Again
              </Button>
            )}
          </VStack>
        </CardBody>
      </Card>
    </Container>
  );
};
```

---

## 🔧 Error Handling & UX

### **Frontend Error Handling**
```jsx
// Comprehensive error handling untuk registration
const RegistrationErrorHandler = {
  handleValidationErrors: (errors) => {
    // Group errors by field
    const fieldErrors = {};
    errors.forEach(error => {
      if (!fieldErrors[error.field]) {
        fieldErrors[error.field] = [];
      }
      fieldErrors[error.field].push(error.message);
    });
    
    // Show field-specific errors
    Object.entries(fieldErrors).forEach(([field, messages]) => {
      setFieldError(field, messages.join(', '));
    });
  },

  handleNetworkErrors: (error) => {
    if (error.code === 'NETWORK_ERROR') {
      toast({
        title: 'Connection Error',
        description: 'Please check your internet connection and try again.',
        status: 'error',
        duration: 5000,
      });
    } else if (error.code === 'TIMEOUT') {
      toast({
        title: 'Request Timeout',
        description: 'The request took too long. Please try again.',
        status: 'warning',
        duration: 5000,
      });
    }
  },

  handleBusinessLogicErrors: (error) => {
    const errorMessages = {
      'EMAIL_EXISTS': 'This email is already registered. Please use a different email or try logging in.',
      'NIM_EXISTS': 'This NIM is already registered. Please check your NIM or contact support.',
      'LOCATION_TOO_FAR': 'Your location is too far from campus. Please select a location within 25km.',
      'INVALID_DOMAIN': 'Please use a valid email domain (Gmail, Yahoo, or institutional email).',
    };
    
    const message = errorMessages[error.code] || error.message || 'An error occurred during registration.';
    
    toast({
      title: 'Registration Error',
      description: message,
      status: 'error',
      duration: 7000,
      isClosable: true,
    });
  }
};
```

### **Progressive Enhancement**
```jsx
// Progressive loading states untuk better UX
const useRegistrationProgress = () => {
  const [progress, setProgress] = useState({
    currentStep: 0,
    completedSteps: [],
    stepValidation: {},
    overallProgress: 0
  });
  
  const completeStep = (stepIndex) => {
    setProgress(prev => ({
      ...prev,
      completedSteps: [...prev.completedSteps, stepIndex],
      overallProgress: ((prev.completedSteps.length + 1) / steps.length) * 100
    }));
  };
  
  const validateStep = async (stepIndex, data) => {
    try {
      const validation = await validateStepData(stepIndex, data);
      setProgress(prev => ({
        ...prev,
        stepValidation: {
          ...prev.stepValidation,
          [stepIndex]: validation
        }
      }));
      return validation.isValid;
    } catch (error) {
      return false;
    }
  };
  
  return { progress, completeStep, validateStep };
};
```

---

## 📊 Monitoring & Analytics

### **Registration Analytics**
```javascript
// Track registration funnel
const trackRegistrationEvent = (eventName, data) => {
  // Send to analytics service
  analytics.track('Tenant Registration', {
    event: eventName,
    step: data.step,
    tenant_type: data.tenantType,
    location_distance: data.distanceFromCampus,
    timestamp: new Date().toISOString(),
    user_agent: navigator.userAgent,
    referrer: document.referrer
  });
};

// Registration funnel events
const RegistrationEvents = {
  STARTED: 'registration_started',
  STEP_COMPLETED: 'step_completed',
  VALIDATION_ERROR: 'validation_error',
  LOCATION_SELECTED: 'location_selected',
  COMPLETED: 'registration_completed',
  EMAIL_VERIFIED: 'email_verified'
};
```

---

**🎯 Summary**: Alur registrasi ini mengintegrasikan validasi multi-layer, PostGIS geographical calculations, dan user experience yang seamless untuk memastikan data penyewa yang akurat dan pengalaman registrasi yang smooth bagi semua jenis tenant (mahasiswa dan non-mahasiswa).
