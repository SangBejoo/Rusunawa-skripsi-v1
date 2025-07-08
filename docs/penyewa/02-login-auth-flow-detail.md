# 🔐 Alur Login & Autentikasi Penyewa - Detailed Technical Documentation

## 📋 Overview

Sistem autentikasi penyewa menggunakan JWT-based authentication dengan email verification, session management yang aman, dan multi-layer security. Frontend mengintegrasikan context-based state management dengan backend gRPC services.

---

## 🏗️ Arsitektur Autentikasi

### **Frontend Authentication Stack**
```
TenantAuthContext
├── Login.jsx
├── EmailVerification.jsx
├── ForgotPassword.jsx
├── ResetPassword.jsx
└── ProtectedRoute.jsx
```

### **Backend Authentication Services**
```
TenantAuth gRPC Service
├── TenantLogin()
├── TenantVerifyToken()
├── TenantForgotPassword()
├── TenantResetPassword()
└── VerifyEmail()
```

---

## 🔑 Login Flow Implementation

### **1. Login Form dengan Real-time Validation**
```jsx
// Login.jsx - Comprehensive login implementation
const Login = () => {
  const [formData, setFormData] = useState({
    email: '',
    password: '',
    rememberMe: false
  });
  const [errors, setErrors] = useState({});
  const [isLoading, setIsLoading] = useState(false);
  const [showPassword, setShowPassword] = useState(false);
  
  const { login, isAuthenticated } = useTenantAuth();
  const navigate = useNavigate();
  const location = useLocation();
  const toast = useToast();
  
  // Redirect authenticated users
  useEffect(() => {
    if (isAuthenticated) {
      const from = location.state?.from?.pathname || '/tenant/dashboard';
      navigate(from, { replace: true });
    }
  }, [isAuthenticated, navigate, location]);
  
  // Real-time validation
  const validateField = (name, value) => {
    switch (name) {
      case 'email':
        const emailRegex = /^[^\s@]+@[^\s@]+\.[^\s@]+$/;
        return emailRegex.test(value) 
          ? null 
          : 'Please enter a valid email address';
          
      case 'password':
        return value.length >= 8 
          ? null 
          : 'Password must be at least 8 characters';
          
      default:
        return null;
    }
  };
  
  const handleInputChange = (e) => {
    const { name, value, type, checked } = e.target;
    const inputValue = type === 'checkbox' ? checked : value;
    
    setFormData(prev => ({
      ...prev,
      [name]: inputValue
    }));
    
    // Real-time validation
    if (name !== 'rememberMe') {
      const error = validateField(name, inputValue);
      setErrors(prev => ({
        ...prev,
        [name]: error
      }));
    }
  };
  
  const handleSubmit = async (e) => {
    e.preventDefault();
    
    // Validate all fields
    const newErrors = {};
    Object.keys(formData).forEach(key => {
      if (key !== 'rememberMe') {
        const error = validateField(key, formData[key]);
        if (error) newErrors[key] = error;
      }
    });
    
    if (Object.keys(newErrors).length > 0) {
      setErrors(newErrors);
      return;
    }
    
    setIsLoading(true);
    setErrors({});
    
    try {
      const loginResult = await login({
        email: formData.email,
        password: formData.password,
        rememberMe: formData.rememberMe
      });
      
      if (loginResult.success) {
        toast({
          title: 'Login Successful',
          description: `Welcome back, ${loginResult.tenant.name}!`,
          status: 'success',
          duration: 3000,
        });
        
        // Redirect to intended page or dashboard
        const from = location.state?.from?.pathname || '/tenant/dashboard';
        navigate(from, { replace: true });
      } else {
        // Handle specific login errors
        handleLoginError(loginResult.error);
      }
    } catch (error) {
      handleLoginError(error);
    } finally {
      setIsLoading(false);
    }
  };
  
  const handleLoginError = (error) => {
    const errorMessages = {
      'INVALID_CREDENTIALS': 'Invalid email or password. Please try again.',
      'EMAIL_NOT_VERIFIED': 'Please verify your email before logging in.',
      'ACCOUNT_LOCKED': 'Account temporarily locked due to multiple failed attempts.',
      'ACCOUNT_DISABLED': 'Account has been disabled. Please contact support.',
      'NETWORK_ERROR': 'Network error. Please check your connection.',
    };
    
    const message = errorMessages[error.code] || error.message || 'Login failed. Please try again.';
    
    if (error.code === 'EMAIL_NOT_VERIFIED') {
      toast({
        title: 'Email Verification Required',
        description: (
          <VStack align="start" spacing={2}>
            <Text>{message}</Text>
            <Button 
              size="sm" 
              colorScheme="blue" 
              variant="link"
              onClick={() => navigate('/tenant/verification-prompt', {
                state: { email: formData.email }
              })}
            >
              Resend verification email
            </Button>
          </VStack>
        ),
        status: 'warning',
        duration: 10000,
        isClosable: true,
      });
    } else {
      toast({
        title: 'Login Failed',
        description: message,
        status: 'error',
        duration: 5000,
        isClosable: true,
      });
    }
    
    // Clear password on error
    setFormData(prev => ({ ...prev, password: '' }));
  };

  // Login form JSX with modern UI
  return (
    <Container maxW="md" py={12}>
      <Card bg="white" shadow="xl" borderRadius="2xl">
        <CardBody p={8}>
          <VStack spacing={8}>
            {/* Logo and header */}
            <VStack spacing={4}>
              <Image src={rusunavaLogo} alt="Rusunawa" h="60px" />
              <Heading size="lg" color="gray.800">Welcome Back</Heading>
              <Text color="gray.600" textAlign="center">
                Sign in to your tenant account
              </Text>
            </VStack>
            
            {/* Verification success message */}
            {location.state?.message && (
              <Alert status="success" borderRadius="md">
                <AlertIcon />
                <Text>{location.state.message}</Text>
              </Alert>
            )}
            
            {/* Login form */}
            <Box w="100%">
              <form onSubmit={handleSubmit}>
                <VStack spacing={6}>
                  {/* Email field */}
                  <FormControl isInvalid={!!errors.email} isRequired>
                    <FormLabel>Email Address</FormLabel>
                    <InputGroup>
                      <InputLeftElement>
                        <Icon as={FaEnvelope} color="gray.400" />
                      </InputLeftElement>
                      <Input
                        name="email"
                        type="email"
                        value={formData.email}
                        onChange={handleInputChange}
                        placeholder="Enter your email"
                        bg="gray.50"
                        border="1px"
                        borderColor="gray.200"
                        _hover={{ borderColor: 'gray.300' }}
                        _focus={{ borderColor: 'brand.500', bg: 'white' }}
                        defaultValue={location.state?.email}
                      />
                    </InputGroup>
                    <FormErrorMessage>{errors.email}</FormErrorMessage>
                  </FormControl>
                  
                  {/* Password field */}
                  <FormControl isInvalid={!!errors.password} isRequired>
                    <FormLabel>Password</FormLabel>
                    <InputGroup>
                      <InputLeftElement>
                        <Icon as={FaLock} color="gray.400" />
                      </InputLeftElement>
                      <Input
                        name="password"
                        type={showPassword ? 'text' : 'password'}
                        value={formData.password}
                        onChange={handleInputChange}
                        placeholder="Enter your password"
                        bg="gray.50"
                        border="1px"
                        borderColor="gray.200"
                        _hover={{ borderColor: 'gray.300' }}
                        _focus={{ borderColor: 'brand.500', bg: 'white' }}
                      />
                      <InputRightElement>
                        <IconButton
                          variant="ghost"
                          aria-label={showPassword ? 'Hide password' : 'Show password'}
                          icon={showPassword ? <ViewOffIcon /> : <ViewIcon />}
                          onClick={() => setShowPassword(!showPassword)}
                          size="sm"
                        />
                      </InputRightElement>
                    </InputGroup>
                    <FormErrorMessage>{errors.password}</FormErrorMessage>
                  </FormControl>
                  
                  {/* Remember me and forgot password */}
                  <HStack w="100%" justify="space-between">
                    <Checkbox
                      name="rememberMe"
                      isChecked={formData.rememberMe}
                      onChange={handleInputChange}
                      colorScheme="brand"
                    >
                      Remember me
                    </Checkbox>
                    <Link
                      as={RouterLink}
                      to="/tenant/forgot-password"
                      color="brand.500"
                      fontSize="sm"
                      _hover={{ textDecoration: 'underline' }}
                    >
                      Forgot password?
                    </Link>
                  </HStack>
                  
                  {/* Submit button */}
                  <Button
                    type="submit"
                    colorScheme="brand"
                    size="lg"
                    w="100%"
                    isLoading={isLoading}
                    loadingText="Signing In..."
                    _hover={{ transform: 'translateY(-1px)', shadow: 'lg' }}
                    transition="all 0.2s"
                  >
                    Sign In
                  </Button>
                </VStack>
              </form>
            </Box>
            
            {/* Register link */}
            <Divider />
            <Text color="gray.600" textAlign="center">
              Don't have an account?{' '}
              <Link
                as={RouterLink}
                to="/tenant/register"
                color="brand.500"
                fontWeight="semibold"
                _hover={{ textDecoration: 'underline' }}
              >
                Sign up here
              </Link>
            </Text>
          </VStack>
        </CardBody>
      </Card>
    </Container>
  );
};
```

### **2. TenantAuthContext - State Management**
```jsx
// tenantAuthContext.jsx - Comprehensive authentication context
const TenantAuthContext = createContext();

export const TenantAuthProvider = ({ children }) => {
  const [tenant, setTenant] = useState(null);
  const [isAuthenticated, setIsAuthenticated] = useState(false);
  const [isLoading, setIsLoading] = useState(true);
  const [token, setToken] = useState(null);
  
  const toast = useToast();
  
  // Initialize authentication state
  useEffect(() => {
    initializeAuth();
  }, []);
  
  const initializeAuth = async () => {
    try {
      const storedToken = localStorage.getItem('tenant_token');
      const storedTenant = localStorage.getItem('tenant_data');
      
      if (storedToken && storedTenant) {
        // Verify token validity
        const isValid = await verifyToken(storedToken);
        
        if (isValid) {
          setToken(storedToken);
          setTenant(JSON.parse(storedTenant));
          setIsAuthenticated(true);
          
          // Set default authorization header
          tenantAuthService.setAuthToken(storedToken);
        } else {
          // Clear invalid tokens
          clearAuthData();
        }
      }
    } catch (error) {
      console.error('Auth initialization error:', error);
      clearAuthData();
    } finally {
      setIsLoading(false);
    }
  };
  
  const login = async (credentials) => {
    try {
      setIsLoading(true);
      
      const response = await tenantAuthService.login(credentials);
      
      if (response.success && response.token) {
        const authToken = response.token;
        const tenantData = response.tenant;
        
        // Store authentication data
        const storage = credentials.rememberMe ? localStorage : sessionStorage;
        storage.setItem('tenant_token', authToken);
        storage.setItem('tenant_data', JSON.stringify(tenantData));
        
        // Update state
        setToken(authToken);
        setTenant(tenantData);
        setIsAuthenticated(true);
        
        // Set authorization header for future requests
        tenantAuthService.setAuthToken(authToken);
        
        // Track login event
        trackAuthEvent('login_success', {
          tenant_id: tenantData.tenantId,
          tenant_type: tenantData.tenantType,
          remember_me: credentials.rememberMe
        });
        
        return { success: true, tenant: tenantData };
      } else {
        return { 
          success: false, 
          error: response.error || { code: 'LOGIN_FAILED', message: 'Login failed' }
        };
      }
    } catch (error) {
      console.error('Login error:', error);
      
      // Handle specific error types
      let errorCode = 'LOGIN_FAILED';
      if (error.message?.includes('network')) {
        errorCode = 'NETWORK_ERROR';
      } else if (error.message?.includes('credentials')) {
        errorCode = 'INVALID_CREDENTIALS';
      } else if (error.message?.includes('verified')) {
        errorCode = 'EMAIL_NOT_VERIFIED';
      }
      
      return { 
        success: false, 
        error: { code: errorCode, message: error.message }
      };
    } finally {
      setIsLoading(false);
    }
  };
  
  const logout = async () => {
    try {
      // Call backend logout if needed
      if (token) {
        await tenantAuthService.logout();
      }
      
      // Track logout event
      trackAuthEvent('logout', {
        tenant_id: tenant?.tenantId
      });
      
    } catch (error) {
      console.error('Logout error:', error);
    } finally {
      // Clear all auth data regardless of backend response
      clearAuthData();
      
      toast({
        title: 'Logged Out',
        description: 'You have been successfully logged out.',
        status: 'info',
        duration: 3000,
      });
    }
  };
  
  const verifyToken = async (tokenToVerify) => {
    try {
      const response = await tenantAuthService.verifyToken({ 
        token: tokenToVerify 
      });
      return response.valid;
    } catch (error) {
      console.error('Token verification error:', error);
      return false;
    }
  };
  
  const clearAuthData = () => {
    // Clear storage
    localStorage.removeItem('tenant_token');
    localStorage.removeItem('tenant_data');
    sessionStorage.removeItem('tenant_token');
    sessionStorage.removeItem('tenant_data');
    
    // Clear state
    setToken(null);
    setTenant(null);
    setIsAuthenticated(false);
    
    // Clear authorization header
    tenantAuthService.clearAuthToken();
  };
  
  const updateTenant = (updatedTenantData) => {
    const newTenantData = { ...tenant, ...updatedTenantData };
    setTenant(newTenantData);
    
    // Update stored data
    const storage = localStorage.getItem('tenant_token') ? localStorage : sessionStorage;
    storage.setItem('tenant_data', JSON.stringify(newTenantData));
  };
  
  const refreshToken = async () => {
    try {
      if (!token) return false;
      
      const response = await tenantAuthService.refreshToken({ token });
      
      if (response.success && response.newToken) {
        const storage = localStorage.getItem('tenant_token') ? localStorage : sessionStorage;
        storage.setItem('tenant_token', response.newToken);
        setToken(response.newToken);
        tenantAuthService.setAuthToken(response.newToken);
        return true;
      }
      
      return false;
    } catch (error) {
      console.error('Token refresh error:', error);
      return false;
    }
  };
  
  // Auto token refresh
  useEffect(() => {
    if (!token || !isAuthenticated) return;
    
    const refreshInterval = setInterval(async () => {
      const refreshed = await refreshToken();
      if (!refreshed) {
        // Token refresh failed, logout user
        logout();
      }
    }, 15 * 60 * 1000); // Refresh every 15 minutes
    
    return () => clearInterval(refreshInterval);
  }, [token, isAuthenticated]);
  
  const value = {
    tenant,
    isAuthenticated,
    isLoading,
    token,
    login,
    logout,
    updateTenant,
    verifyToken,
    refreshToken
  };
  
  return (
    <TenantAuthContext.Provider value={value}>
      {children}
    </TenantAuthContext.Provider>
  );
};

export const useTenantAuth = () => {
  const context = useContext(TenantAuthContext);
  if (!context) {
    throw new Error('useTenantAuth must be used within TenantAuthProvider');
  }
  return context;
};
```

### **3. Protected Route Implementation**
```jsx
// ProtectedRoute.jsx - Route protection dengan redirect
const ProtectedRoute = ({ children, requiredVerification = false }) => {
  const { isAuthenticated, isLoading, tenant } = useTenantAuth();
  const location = useLocation();
  
  // Show loading spinner while checking authentication
  if (isLoading) {
    return (
      <Container maxW="md" py={12}>
        <Center>
          <VStack spacing={4}>
            <Spinner size="xl" color="brand.500" thickness="4px" />
            <Text color="gray.600">Loading...</Text>
          </VStack>
        </Center>
      </Container>
    );
  }
  
  // Redirect to login if not authenticated
  if (!isAuthenticated) {
    return (
      <Navigate 
        to="/tenant/login" 
        state={{ from: location }}
        replace 
      />
    );
  }
  
  // Check email verification if required
  if (requiredVerification && !tenant?.emailVerified) {
    return (
      <Navigate 
        to="/tenant/verification-prompt" 
        state={{ 
          from: location,
          message: 'Please verify your email to access this feature.'
        }}
        replace 
      />
    );
  }
  
  // Render protected content
  return children;
};

// Usage in routes
const TenantRoutes = () => {
  return (
    <Routes>
      {/* Public routes */}
      <Route path="/login" element={<Login />} />
      <Route path="/register" element={<Register />} />
      <Route path="/forgot-password" element={<ForgotPassword />} />
      
      {/* Protected routes */}
      <Route path="/dashboard" element={
        <ProtectedRoute>
          <TenantDashboard />
        </ProtectedRoute>
      } />
      
      {/* Verification required routes */}
      <Route path="/documents" element={
        <ProtectedRoute requiredVerification={true}>
          <Documents />
        </ProtectedRoute>
      } />
      
      <Route path="/bookings" element={
        <ProtectedRoute requiredVerification={true}>
          <BookingsList />
        </ProtectedRoute>
      } />
    </Routes>
  );
};
```

---

## 🔑 Detail JWT Authentication & Payload

### 1. JWT Structure
JWT (JSON Web Token) terdiri dari tiga bagian:
- **Header**: Algoritma & tipe token
- **Payload**: Data/claims (user info, role, expiry)
- **Signature**: HMAC SHA256 hash dari header+payload+secret

Contoh JWT:
```
HEADER:ALGORITHM & TOKEN TYPE
{
  "alg": "HS256",
  "typ": "JWT"
}

PAYLOAD:DATA
{
  "user_id": 123,
  "tenant_id": 456,
  "role": "penyewa",
  "email": "tenant@email.com",
  "exp": 1719999999
}

SIGNATURE
HMACSHA256(
  base64UrlEncode(header) + "." + base64UrlEncode(payload),
  secret
)
```

### 2. Payload JWT Penyewa
```json
{
  "user_id": 123,
  "tenant_id": 456,
  "role": "penyewa",
  "email": "tenant@email.com",
  "iat": 1719990000, // issued at
  "exp": 1719999999  // expiry (unix timestamp)
}
```
- **user_id**: ID user (relasi ke tabel users)
- **tenant_id**: ID tenant (relasi ke tabel tenants)
- **role**: Selalu "penyewa" untuk flow ini
- **email**: Email penyewa
- **iat**: Waktu token dibuat
- **exp**: Waktu token kadaluarsa

### 3. Algoritma Signing
- Algoritma: HMAC SHA256 (`HS256`)
- Secret key hanya diketahui backend
- Signature = HMACSHA256(header.payload, secret)

### 4. Validasi Token (Backend)
- Cek signature valid
- Cek exp > now (belum expired)
- Cek role == "penyewa"
- Cek user_id & tenant_id valid di DB

### 5. Refresh Token
- Disimpan di httpOnly cookie atau localStorage
- Payload lebih singkat, hanya user_id/tenant_id & exp
- Digunakan untuk mendapatkan access token baru jika expired

### 6. JWT di Frontend
- Disimpan di localStorage/sessionStorage
- Dikirim di header Authorization: `Bearer <token>`
- Di-decode untuk mendapatkan info user (tanpa secret, hanya payload)

---

## 🔒 Security Best Practice
- Token harus HTTPS only
- Expiry pendek (misal 1 jam)
- Refresh token lebih panjang (misal 7 hari)
- Tidak pernah expose secret di frontend
- Selalu cek role & exp di backend

---

## 🔒 Security Features & Best Practices

### **1. Rate Limiting & Brute Force Protection**
```go
// Rate limiting untuk login attempts
type LoginAttemptTracker struct {
    attempts map[string]*AttemptInfo
    mutex    sync.RWMutex
}

type AttemptInfo struct {
    Count     int
    LastAttempt time.Time
    BlockedUntil time.Time
}

func (lat *LoginAttemptTracker) CheckRateLimit(email string) error {
    lat.mutex.RLock()
    defer lat.mutex.RUnlock()
    
    info, exists := lat.attempts[email]
    if !exists {
        return nil
    }
    
    // Check if still blocked
    if info.BlockedUntil.After(time.Now()) {
        return fmt.Errorf("too many failed attempts, try again in %v", 
            info.BlockedUntil.Sub(time.Now()).Round(time.Second))
    }
    
    // Reset if enough time has passed
    if time.Since(info.LastAttempt) > 15*time.Minute {
        delete(lat.attempts, email)
        return nil
    }
    
    // Check attempt count
    if info.Count >= 5 {
        // Block for 30 minutes
        info.BlockedUntil = time.Now().Add(30 * time.Minute)
        return fmt.Errorf("too many failed attempts, account temporarily locked")
    }
    
    return nil
}

func (lat *LoginAttemptTracker) RecordFailedAttempt(email string) {
    lat.mutex.Lock()
    defer lat.mutex.Unlock()
    
    info, exists := lat.attempts[email]
    if !exists {
        info = &AttemptInfo{}
        lat.attempts[email] = info
    }
    
    info.Count++
    info.LastAttempt = time.Now()
    
    // Progressive blocking
    if info.Count >= 3 {
        blockDuration := time.Duration(info.Count-2) * 5 * time.Minute
        info.BlockedUntil = time.Now().Add(blockDuration)
    }
}
```

### **2. Session Management & Token Refresh**
```javascript
// Frontend token refresh mechanism
class TokenManager {
  constructor() {
    this.refreshPromise = null;
    this.isRefreshing = false;
  }
  
  async getValidToken() {
    const token = localStorage.getItem('tenant_token');
    if (!token) return null;
    
    // Check if token is expired or about to expire
    if (this.isTokenExpiringSoon(token)) {
      return await this.refreshTokenIfNeeded();
    }
    
    return token;
  }
  
  isTokenExpiringSoon(token) {
    try {
      const payload = JSON.parse(atob(token.split('.')[1]));
      const exp = payload.exp * 1000; // Convert to milliseconds
      const now = Date.now();
      const timeUntilExpiry = exp - now;
      
      // Refresh if expires within 5 minutes
      return timeUntilExpiry < 5 * 60 * 1000;
    } catch (error) {
      return true; // Assume expired if can't parse
    }
  }
  
  async refreshTokenIfNeeded() {
    if this.isRefreshing) {
      return await this.refreshPromise;
    }
    
    this.isRefreshing = true;
    this.refreshPromise = this.performTokenRefresh();
    
    try {
      const newToken = await this.refreshPromise;
      return newToken;
    } finally {
      this.isRefreshing = false;
      this.refreshPromise = null;
    }
  }
  
  async performTokenRefresh() {
    const refreshToken = localStorage.getItem('tenant_refresh_token');
    if (!refreshToken) {
      throw new Error('No refresh token available');
    }
    
    try {
      const response = await fetch('/v1/tenant/auth/refresh', {
        method: 'POST',
        headers: {
          'Content-Type': 'application/json',
        },
        body: JSON.stringify({ refreshToken })
      });
      
      if (!response.ok) {
        throw new Error('Token refresh failed');
      }
      
      const data = await response.json();
      
      // Update stored tokens
      localStorage.setItem('tenant_token', data.accessToken);
      if (data.refreshToken) {
        localStorage.setItem('tenant_refresh_token', data.refreshToken);
      }
      
      return data.accessToken;
    } catch (error) {
      // Clear tokens and redirect to login
      localStorage.removeItem('tenant_token');
      localStorage.removeItem('tenant_refresh_token');
      window.location.href = '/tenant/login';
      throw error;
    }
  }
}

// HTTP interceptor untuk automatic token refresh
const setupTokenInterceptor = (authContext) => {
  const tokenManager = new TokenManager();
  
  // Request interceptor
  axios.interceptors.request.use(async (config) => {
    const token = await tokenManager.getValidToken();
    if (token) {
      config.headers.Authorization = `Bearer ${token}`;
    }
    return config;
  });
  
  // Response interceptor
  axios.interceptors.response.use(
    (response) => response,
    async (error) => {
      const originalRequest = error.config;
      
      if (error.response?.status === 401 && !originalRequest._retry) {
        originalRequest._retry = true;
        
        try {
          const newToken = await tokenManager.refreshTokenIfNeeded();
          originalRequest.headers.Authorization = `Bearer ${newToken}`;
          return axios(originalRequest);
        } catch (refreshError) {
          authContext.logout();
          return Promise.reject(refreshError);
        }
      }
      
      return Promise.reject(error);
    }
  );
};
```

---

## 📊 Authentication Analytics & Monitoring

### **Login Analytics Tracking**
```javascript
// Track authentication events
const trackAuthEvent = (eventName, data) => {
  const authAnalytics = {
    event: eventName,
    timestamp: new Date().toISOString(),
    userAgent: navigator.userAgent,
    ip: data.ip || 'unknown',
    ...data
  };
  
  // Send to analytics service
  fetch('/v1/analytics/auth-events', {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify(authAnalytics)
  }).catch(error => {
    console.warn('Analytics tracking failed:', error);
  });
};

// Authentication events
const AuthEvents = {
  LOGIN_ATTEMPT: 'login_attempt',
  LOGIN_SUCCESS: 'login_success',
  LOGIN_FAILED: 'login_failed',
  LOGOUT: 'logout',
  TOKEN_REFRESH: 'token_refresh',
  PASSWORD_RESET_REQUEST: 'password_reset_request',
  EMAIL_VERIFICATION: 'email_verification'
};
```

---

**🎯 Summary**: Sistem autentikasi ini menyediakan keamanan berlapis dengan JWT tokens, email verification, rate limiting, dan session management yang robust. Frontend menggunakan Context API untuk state management yang efisien, sementara backend mengimplementasikan security best practices dengan gRPC interceptors dan comprehensive error handling.
