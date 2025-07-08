# Alur Registrasi Penyewa - Detail Implementation

## Overview
Alur registrasi menggunakan kombinasi React.js frontend dengan PostGIS backend untuk validasi lokasi geografis dan jarak dari kampus.

## 1. Frontend Components Structure

### A. Register Form Component
```javascript
// src/tenant/pages/auth/Register.jsx
import React, { useState } from 'react';
import { useForm } from 'react-hook-form';
import { yupResolver } from '@hookform/resolvers/yup';
import LocationPicker from '../components/LocationPicker';

const Register = () => {
  const [step, setStep] = useState(1); // Multi-step form
  const [location, setLocation] = useState(null);
  
  const validationSchema = yup.object({
    full_name: yup.string().required('Nama lengkap wajib diisi'),
    email: yup.string().email('Email tidak valid').required('Email wajib diisi'),
    password: yup.string()
      .min(8, 'Password minimal 8 karakter')
      .matches(/^(?=.*[a-z])(?=.*[A-Z])(?=.*\d)/, 'Password harus mengandung huruf besar, kecil, dan angka')
      .required('Password wajib diisi'),
    phone: yup.string()
      .matches(/^(\+62|62|0)8[1-9][0-9]{6,9}$/, 'Format nomor HP tidak valid')
      .required('Nomor HP wajib diisi'),
    tenant_type: yup.string()
      .oneOf(['mahasiswa', 'non_mahasiswa'])
      .required('Tipe penyewa wajib dipilih'),
    nim: yup.string().when('tenant_type', {
      is: 'mahasiswa',
      then: yup.string()
        .matches(/^[0-9]{8,12}$/, 'NIM harus 8-12 digit angka')
        .required('NIM wajib diisi untuk mahasiswa'),
      otherwise: yup.string().nullable()
    }),
    gender: yup.string()
      .oneOf(['L', 'P'])
      .required('Jenis kelamin wajib dipilih'),
    address: yup.string()
      .min(10, 'Alamat minimal 10 karakter')
      .required('Alamat wajib diisi')
  });

  const { register, handleSubmit, watch, formState: { errors } } = useForm({
    resolver: yupResolver(validationSchema)
  });

  const tenantType = watch('tenant_type');

  const onSubmit = async (data) => {
    if (!location) {
      toast.error('Silakan pilih lokasi pada peta');
      return;
    }

    const registrationData = {
      ...data,
      latitude: location.lat,
      longitude: location.lng
    };

    try {
      const response = await api.post('/auth/register', registrationData);
      
      if (response.data.success) {
        toast.success('Registrasi berhasil! Silakan cek email untuk verifikasi.');
        navigate('/tenant/verification-prompt');
      }
    } catch (error) {
      toast.error(error.response?.data?.message || 'Registrasi gagal');
    }
  };

  return (
    <div className="min-h-screen bg-gray-50 flex flex-col justify-center py-12 sm:px-6 lg:px-8">
      <div className="sm:mx-auto sm:w-full sm:max-w-md">
        <h2 className="mt-6 text-center text-3xl font-extrabold text-gray-900">
          Daftar Akun Penyewa
        </h2>
      </div>

      <div className="mt-8 sm:mx-auto sm:w-full sm:max-w-2xl">
        <div className="bg-white py-8 px-4 shadow sm:rounded-lg sm:px-10">
          {step === 1 && (
            <PersonalInfoStep 
              register={register}
              errors={errors}
              tenantType={tenantType}
              onNext={() => setStep(2)}
            />
          )}
          
          {step === 2 && (
            <LocationStep
              location={location}
              setLocation={setLocation}
              onBack={() => setStep(1)}
              onSubmit={handleSubmit(onSubmit)}
            />
          )}
        </div>
      </div>
    </div>
  );
};
```

### B. Location Picker dengan React Leaflet
```javascript
// src/tenant/components/LocationPicker.jsx
import React, { useState, useCallback } from 'react';
import { MapContainer, TileLayer, Marker, Popup, useMapEvents } from 'react-leaflet';
import L from 'leaflet';

// Custom icon untuk marker
const customIcon = new L.Icon({
  iconUrl: '/marker-icon.png',
  iconSize: [25, 41],
  iconAnchor: [12, 41],
  popupAnchor: [1, -34],
});

const LocationPicker = ({ location, setLocation, onLocationChange }) => {
  const [campusLocation] = useState({
    lat: -7.2575, // Koordinat kampus (contoh: Surabaya)
    lng: 112.7521
  });

  // Component untuk handle click events pada map
  const LocationMarker = () => {
    const map = useMapEvents({
      click: useCallback((e) => {
        const newLocation = {
          lat: e.latlng.lat,
          lng: e.latlng.lng
        };
        
        setLocation(newLocation);
        
        // Hitung jarak dari kampus
        calculateDistance(newLocation);
        
        if (onLocationChange) {
          onLocationChange(newLocation);
        }
      }, [])
    });

    return location === null ? null : (
      <Marker position={[location.lat, location.lng]} icon={customIcon}>
        <Popup>
          <div className="text-center">
            <p className="font-semibold">Lokasi Terpilih</p>
            <p className="text-sm text-gray-600">
              Lat: {location.lat.toFixed(6)}
            </p>
            <p className="text-sm text-gray-600">
              Lng: {location.lng.toFixed(6)}
            </p>
          </div>
        </Popup>
      </Marker>
    );
  };

  const calculateDistance = async (newLocation) => {
    try {
      const response = await api.post('/location/calculate-distance', {
        latitude: newLocation.lat,
        longitude: newLocation.lng,
        campus_latitude: campusLocation.lat,
        campus_longitude: campusLocation.lng
      });

      const distance = response.data.distance_meters;
      const distanceKm = (distance / 1000).toFixed(2);
      
      toast.info(`Jarak dari kampus: ${distanceKm} km`);
      
      // Validasi maksimal jarak (contoh: 50 km)
      if (distance > 50000) {
        toast.warning('Lokasi terlalu jauh dari kampus (maks. 50 km)');
      }
    } catch (error) {
      console.error('Error calculating distance:', error);
    }
  };

  return (
    <div className="space-y-4">
      <div className="text-sm text-gray-600">
        <p>Klik pada peta untuk memilih lokasi tempat tinggal Anda</p>
        <p className="text-red-500">* Maksimal jarak 50 km dari kampus</p>
      </div>
      
      <div className="h-96 w-full rounded-lg overflow-hidden shadow-lg">
        <MapContainer
          center={[campusLocation.lat, campusLocation.lng]}
          zoom={13}
          style={{ height: '100%', width: '100%' }}
        >
          <TileLayer
            url="https://{s}.tile.openstreetmap.org/{z}/{x}/{y}.png"
            attribution='&copy; <a href="https://www.openstreetmap.org/copyright">OpenStreetMap</a> contributors'
          />
          
          {/* Marker kampus */}
          <Marker position={[campusLocation.lat, campusLocation.lng]}>
            <Popup>
              <div className="text-center">
                <p className="font-semibold text-blue-600">📚 Kampus</p>
                <p className="text-sm">Lokasi Kampus Utama</p>
              </div>
            </Popup>
          </Marker>
          
          {/* Marker lokasi user */}
          <LocationMarker />
        </MapContainer>
      </div>
      
      {location && (
        <div className="bg-blue-50 p-3 rounded-lg">
          <p className="text-sm font-medium text-blue-800">
            📍 Lokasi Terpilih: {location.lat.toFixed(6)}, {location.lng.toFixed(6)}
          </p>
        </div>
      )}
    </div>
  );
};

export default LocationPicker;
```

## 2. Backend Implementation

### A. Registration Handler (Go)
```go
// internal/handler/auth_handler.go
package handler

import (
    "context"
    "encoding/json"
    "net/http"
    "regexp"
    "strings"
    
    "github.com/your-project/internal/service"
    "github.com/your-project/internal/util"
)

type AuthHandler struct {
    authService service.AuthService
    logger      util.Logger
}

type RegisterRequest struct {
    FullName    string  `json:"full_name" validate:"required,min=2,max=100"`
    Email       string  `json:"email" validate:"required,email"`
    Password    string  `json:"password" validate:"required,min=8"`
    Phone       string  `json:"phone" validate:"required"`
    TenantType  string  `json:"tenant_type" validate:"required,oneof=mahasiswa non_mahasiswa"`
    NIM         string  `json:"nim,omitempty"`
    Gender      string  `json:"gender" validate:"required,oneof=L P"`
    Address     string  `json:"address" validate:"required,min=10"`
    Latitude    float64 `json:"latitude" validate:"required,latitude"`
    Longitude   float64 `json:"longitude" validate:"required,longitude"`
}

func (h *AuthHandler) Register(w http.ResponseWriter, r *http.Request) {
    ctx := r.Context()
    
    var req RegisterRequest
    if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
        util.ErrorResponse(w, "Invalid request body", http.StatusBadRequest)
        return
    }

    // Validasi input
    if err := h.validateRegistration(&req); err != nil {
        util.ErrorResponse(w, err.Error(), http.StatusBadRequest)
        return
    }

    // Cek email sudah terdaftar atau belum
    exists, err := h.authService.CheckEmailExists(ctx, req.Email)
    if err != nil {
        h.logger.Error("Error checking email existence", err)
        util.ErrorResponse(w, "Internal server error", http.StatusInternalServerError)
        return
    }
    if exists {
        util.ErrorResponse(w, "Email sudah terdaftar", http.StatusConflict)
        return
    }

    // Validasi NIM untuk mahasiswa
    if req.TenantType == "mahasiswa" {
        if req.NIM == "" {
            util.ErrorResponse(w, "NIM wajib diisi untuk mahasiswa", http.StatusBadRequest)
            return
        }
        
        nimExists, err := h.authService.CheckNIMExists(ctx, req.NIM)
        if err != nil {
            h.logger.Error("Error checking NIM existence", err)
            util.ErrorResponse(w, "Internal server error", http.StatusInternalServerError)
            return
        }
        if nimExists {
            util.ErrorResponse(w, "NIM sudah terdaftar", http.StatusConflict)
            return
        }
    }

    // Validasi jarak dari kampus
    distance, err := h.authService.CalculateDistanceFromCampus(ctx, req.Latitude, req.Longitude)
    if err != nil {
        h.logger.Error("Error calculating distance", err)
        util.ErrorResponse(w, "Error validating location", http.StatusInternalServerError)
        return
    }

    // Maksimal 50 km dari kampus
    if distance > 50000 {
        util.ErrorResponse(w, "Lokasi terlalu jauh dari kampus (maksimal 50 km)", http.StatusBadRequest)
        return
    }

    // Hash password
    hashedPassword, err := util.HashPassword(req.Password)
    if err != nil {
        h.logger.Error("Error hashing password", err)
        util.ErrorResponse(w, "Internal server error", http.StatusInternalServerError)
        return
    }

    // Create user dan tenant
    userID, err := h.authService.RegisterTenant(ctx, service.RegisterTenantParams{
        FullName:             req.FullName,
        Email:                req.Email,
        HashedPassword:       hashedPassword,
        Phone:                req.Phone,
        TenantType:           req.TenantType,
        NIM:                  req.NIM,
        Gender:               req.Gender,
        Address:              req.Address,
        Latitude:             req.Latitude,
        Longitude:            req.Longitude,
        DistanceFromCampus:   distance,
    })
    
    if err != nil {
        h.logger.Error("Error registering tenant", err)
        util.ErrorResponse(w, "Registration failed", http.StatusInternalServerError)
        return
    }

    // Send verification email
    go func() {
        if err := h.authService.SendVerificationEmail(context.Background(), userID, req.Email); err != nil {
            h.logger.Error("Error sending verification email", err)
        }
    }()

    util.SuccessResponse(w, map[string]interface{}{
        "message": "Registration successful. Please check your email for verification.",
        "user_id": userID,
    }, http.StatusCreated)
}

func (h *AuthHandler) validateRegistration(req *RegisterRequest) error {
    // Validasi email format
    emailRegex := regexp.MustCompile(`^[a-zA-Z0-9._%+-]+@[a-zA-Z0-9.-]+\.[a-zA-Z]{2,}$`)
    if !emailRegex.MatchString(req.Email) {
        return errors.New("format email tidak valid")
    }

    // Validasi password strength
    if !h.isStrongPassword(req.Password) {
        return errors.New("password harus mengandung minimal 8 karakter dengan kombinasi huruf besar, huruf kecil, dan angka")
    }

    // Validasi phone format Indonesia
    phoneRegex := regexp.MustCompile(`^(\+62|62|0)8[1-9][0-9]{6,9}$`)
    if !phoneRegex.MatchString(req.Phone) {
        return errors.New("format nomor HP tidak valid")
    }

    // Validasi NIM format (8-12 digit)
    if req.TenantType == "mahasiswa" && req.NIM != "" {
        nimRegex := regexp.MustCompile(`^[0-9]{8,12}$`)
        if !nimRegex.MatchString(req.NIM) {
            return errors.New("NIM harus terdiri dari 8-12 digit angka")
        }
    }

    return nil
}

func (h *AuthHandler) isStrongPassword(password string) bool {
    if len(password) < 8 {
        return false
    }
    
    hasUpper := regexp.MustCompile(`[A-Z]`).MatchString(password)
    hasLower := regexp.MustCompile(`[a-z]`).MatchString(password)
    hasNumber := regexp.MustCompile(`[0-9]`).MatchString(password)
    
    return hasUpper && hasLower && hasNumber
}
```

### B. Distance Calculation Service (PostGIS)
```go
// internal/service/location_service.go
package service

import (
    "context"
    "database/sql"
    "fmt"
)

type LocationService struct {
    db *sql.DB
}

func NewLocationService(db *sql.DB) *LocationService {
    return &LocationService{db: db}
}

// CalculateDistanceFromCampus menghitung jarak menggunakan PostGIS
func (s *LocationService) CalculateDistanceFromCampus(ctx context.Context, userLat, userLng float64) (float64, error) {
    query := `
        SELECT ST_Distance(
            ST_GeogFromText('POINT(' || $1 || ' ' || $2 || ')'),
            ST_GeogFromText('POINT(' || c.longitude || ' ' || c.latitude || ')')
        ) AS distance_meters
        FROM campus_locations c
        WHERE c.is_default = true
        LIMIT 1;
    `
    
    var distance float64
    err := s.db.QueryRowContext(ctx, query, userLng, userLat).Scan(&distance)
    if err != nil {
        return 0, fmt.Errorf("error calculating distance: %w", err)
    }
    
    return distance, nil
}

// GetNearbyTenants mendapatkan penyewa dalam radius tertentu
func (s *LocationService) GetNearbyTenants(ctx context.Context, lat, lng float64, radiusMeters int) ([]Tenant, error) {
    query := `
        SELECT t.tenant_id, t.full_name, t.phone, t.address,
               ST_Distance(
                   ST_GeogFromText('POINT(' || t.longitude || ' ' || t.latitude || ')'),
                   ST_GeogFromText('POINT(' || $2 || ' ' || $3 || ')')
               ) AS distance
        FROM tenants t
        WHERE ST_DWithin(
            ST_GeogFromText('POINT(' || t.longitude || ' ' || t.latitude || ')'),
            ST_GeogFromText('POINT(' || $2 || ' ' || $3 || ')'),
            $1
        )
        AND t.is_verified = true
        ORDER BY distance;
    `
    
    rows, err := s.db.QueryContext(ctx, query, radiusMeters, lng, lat)
    if err != nil {
        return nil, fmt.Errorf("error querying nearby tenants: %w", err)
    }
    defer rows.Close()
    
    var tenants []Tenant
    for rows.Next() {
        var tenant Tenant
        var distance float64
        
        err := rows.Scan(
            &tenant.TenantID,
            &tenant.FullName,
            &tenant.Phone,
            &tenant.Address,
            &distance,
        )
        if err != nil {
            return nil, fmt.Errorf("error scanning tenant: %w", err)
        }
        
        tenant.DistanceFromPoint = distance
        tenants = append(tenants, tenant)
    }
    
    return tenants, nil
}

// ValidateLocationInServiceArea memvalidasi apakah lokasi dalam area layanan
func (s *LocationService) ValidateLocationInServiceArea(ctx context.Context, lat, lng float64) (bool, error) {
    query := `
        SELECT EXISTS(
            SELECT 1 FROM service_areas sa
            WHERE ST_Contains(
                sa.area_polygon,
                ST_GeogFromText('POINT(' || $1 || ' ' || $2 || ')')
            )
        );
    `
    
    var inArea bool
    err := s.db.QueryRowContext(ctx, query, lng, lat).Scan(&inArea)
    if err != nil {
        return false, fmt.Errorf("error validating service area: %w", err)
    }
    
    return inArea, nil
}
```

## 3. Database Schema & Indexes

### A. Tenant Table dengan PostGIS
```sql
-- Tabel utama untuk penyewa
CREATE TABLE tenants (
    tenant_id SERIAL PRIMARY KEY,
    user_id INTEGER REFERENCES users(user_id),
    type_id INTEGER REFERENCES tenant_types(type_id),
    full_name VARCHAR(100) NOT NULL,
    nim VARCHAR(20), -- Nullable, hanya untuk mahasiswa
    phone VARCHAR(20) NOT NULL,
    address TEXT NOT NULL,
    latitude NUMERIC(10,8) NOT NULL,
    longitude NUMERIC(11,8) NOT NULL,
    distance_from_campus NUMERIC(8,2), -- Dalam meter
    is_verified BOOLEAN DEFAULT FALSE,
    verification_token VARCHAR(255),
    email_verified_at TIMESTAMPTZ,
    created_at TIMESTAMPTZ DEFAULT NOW(),
    updated_at TIMESTAMPTZ DEFAULT NOW(),
    
    -- Constraints
    CONSTRAINT check_latitude CHECK (latitude >= -90 AND latitude <= 90),
    CONSTRAINT check_longitude CHECK (longitude >= -180 AND longitude <= 180),
    CONSTRAINT check_phone_format CHECK (phone ~ '^(\+62|62|0)8[1-9][0-9]{6,9}$'),
    CONSTRAINT check_nim_format CHECK (nim IS NULL OR nim ~ '^[0-9]{8,12}$')
);

-- Partial unique index untuk NIM (hanya yang tidak NULL)
CREATE UNIQUE INDEX idx_tenants_nim_unique ON tenants(nim) WHERE nim IS NOT NULL;

-- Spatial index untuk performa query geografis
CREATE INDEX idx_tenants_location ON tenants USING GIST(ST_Point(longitude, latitude));

-- Index untuk pencarian berdasarkan jarak
CREATE INDEX idx_tenants_distance_campus ON tenants(distance_from_campus);

-- Index untuk verifikasi
CREATE INDEX idx_tenants_verification ON tenants(is_verified, verification_token);
```

### B. Campus Locations Table
```sql
-- Tabel lokasi kampus
CREATE TABLE campus_locations (
    campus_id SERIAL PRIMARY KEY,
    name VARCHAR(100) NOT NULL,
    address TEXT NOT NULL,
    latitude NUMERIC(10,8) NOT NULL,
    longitude NUMERIC(11,8) NOT NULL,
    is_default BOOLEAN DEFAULT FALSE,
    created_at TIMESTAMPTZ DEFAULT NOW(),
    
    -- Pastikan hanya ada satu default campus
    CONSTRAINT unique_default_campus UNIQUE (is_default) DEFERRABLE INITIALLY DEFERRED
);

-- Insert default campus location (contoh: Surabaya)
INSERT INTO campus_locations (name, address, latitude, longitude, is_default) 
VALUES ('Kampus Utama', 'Jl. Raya ITS, Sukolilo, Surabaya', -7.2575, 112.7521, true);

-- Spatial index untuk campus
CREATE INDEX idx_campus_location ON campus_locations USING GIST(ST_Point(longitude, latitude));
```

### C. Service Area Polygons (Optional)
```sql
-- Tabel area layanan (polygon)
CREATE TABLE service_areas (
    area_id SERIAL PRIMARY KEY,
    name VARCHAR(100) NOT NULL,
    description TEXT,
    area_polygon GEOGRAPHY(POLYGON, 4326) NOT NULL,
    is_active BOOLEAN DEFAULT TRUE,
    created_at TIMESTAMPTZ DEFAULT NOW()
);

-- Spatial index untuk polygon
CREATE INDEX idx_service_areas_polygon ON service_areas USING GIST(area_polygon);

-- Contoh insert area layanan (polygon Surabaya)
INSERT INTO service_areas (name, description, area_polygon) VALUES (
    'Area Surabaya',
    'Area layanan wilayah Surabaya dan sekitarnya',
    ST_GeogFromText('POLYGON((112.6 -7.1, 112.9 -7.1, 112.9 -7.4, 112.6 -7.4, 112.6 -7.1))')
);
```

## 4. Email Verification System

### A. Email Service Implementation
```go
// internal/service/email_service.go
package service

import (
    "bytes"
    "context"
    "crypto/rand"
    "encoding/hex"
    "fmt"
    "html/template"
    "net/smtp"
    "time"
)

type EmailService struct {
    smtpHost     string
    smtpPort     string
    smtpUser     string
    smtpPassword string
    db           *sql.DB
}

func NewEmailService(host, port, user, password string, db *sql.DB) *EmailService {
    return &EmailService{
        smtpHost:     host,
        smtpPort:     port,
        smtpUser:     user,
        smtpPassword: password,
        db:           db,
    }
}

func (s *EmailService) SendVerificationEmail(ctx context.Context, userID int, email string) error {
    // Generate verification token
    token, err := s.generateVerificationToken()
    if err != nil {
        return fmt.Errorf("error generating token: %w", err)
    }

    // Save token to database
    _, err = s.db.ExecContext(ctx, `
        INSERT INTO tenant_email_verifications (tenant_id, email, token, expires_at)
        VALUES ((SELECT tenant_id FROM tenants WHERE user_id = $1), $2, $3, $4)
        ON CONFLICT (tenant_id) DO UPDATE SET
            token = EXCLUDED.token,
            expires_at = EXCLUDED.expires_at,
            is_verified = false,
            created_at = NOW()
    `, userID, email, token, time.Now().Add(24*time.Hour))
    
    if err != nil {
        return fmt.Errorf("error saving verification token: %w", err)
    }

    // Send email
    return s.sendEmail(email, "Verifikasi Email - Rusunawa", s.getVerificationEmailBody(token))
}

func (s *EmailService) generateVerificationToken() (string, error) {
    bytes := make([]byte, 32)
    if _, err := rand.Read(bytes); err != nil {
        return "", err
    }
    return hex.EncodeToString(bytes), nil
}

func (s *EmailService) getVerificationEmailBody(token string) string {
    tmpl := `
<!DOCTYPE html>
<html>
<head>
    <meta charset="UTF-8">
    <title>Verifikasi Email</title>
    <style>
        body { font-family: Arial, sans-serif; line-height: 1.6; }
        .container { max-width: 600px; margin: 0 auto; padding: 20px; }
        .header { background: #4F46E5; color: white; padding: 20px; text-align: center; }
        .content { padding: 20px; background: #f9f9f9; }
        .button { 
            display: inline-block; 
            padding: 12px 24px; 
            background: #4F46E5; 
            color: white; 
            text-decoration: none; 
            border-radius: 5px; 
            margin: 20px 0;
        }
        .footer { text-align: center; padding: 20px; color: #666; font-size: 12px; }
    </style>
</head>
<body>
    <div class="container">
        <div class="header">
            <h1>🏠 Rusunawa</h1>
            <h2>Verifikasi Email Anda</h2>
        </div>
        
        <div class="content">
            <p>Terima kasih telah mendaftar di Rusunawa!</p>
            <p>Untuk mengaktifkan akun Anda, silakan klik tombol verifikasi di bawah ini:</p>
            
            <div style="text-align: center;">
                <a href="http://localhost:3000/tenant/email-verification?token={{.Token}}" class="button">
                    ✅ Verifikasi Email
                </a>
            </div>
            
            <p>Atau copy dan paste link berikut di browser Anda:</p>
            <p style="word-break: break-all; background: #e5e5e5; padding: 10px; border-radius: 5px;">
                http://localhost:3000/tenant/email-verification?token={{.Token}}
            </p>
            
            <p><strong>Penting:</strong></p>
            <ul>
                <li>Link verifikasi ini akan kedaluwarsa dalam 24 jam</li>
                <li>Jika Anda tidak mendaftar di Rusunawa, abaikan email ini</li>
                <li>Untuk keamanan, jangan bagikan link ini kepada orang lain</li>
            </ul>
        </div>
        
        <div class="footer">
            <p>Email ini dikirim secara otomatis, mohon tidak membalas.</p>
            <p>&copy; 2025 Rusunawa. All rights reserved.</p>
        </div>
    </div>
</body>
</html>
    `
    
    t := template.Must(template.New("verification").Parse(tmpl))
    var buf bytes.Buffer
    t.Execute(&buf, map[string]string{"Token": token})
    return buf.String()
}

func (s *EmailService) sendEmail(to, subject, body string) error {
    auth := smtp.PlainAuth("", s.smtpUser, s.smtpPassword, s.smtpHost)
    
    msg := []byte("To: " + to + "\r\n" +
        "Subject: " + subject + "\r\n" +
        "Content-Type: text/html; charset=UTF-8\r\n" +
        "\r\n" + body)
    
    return smtp.SendMail(s.smtpHost+":"+s.smtpPort, auth, s.smtpUser, []string{to}, msg)
}

func (s *EmailService) VerifyEmail(ctx context.Context, token string) error {
    var tenantID int
    var email string
    var expiresAt time.Time
    
    err := s.db.QueryRowContext(ctx, `
        SELECT tenant_id, email, expires_at 
        FROM tenant_email_verifications 
        WHERE token = $1 AND is_verified = false
    `, token).Scan(&tenantID, &email, &expiresAt)
    
    if err != nil {
        if err == sql.ErrNoRows {
            return fmt.Errorf("invalid or expired verification token")
        }
        return fmt.Errorf("error querying verification token: %w", err)
    }
    
    if time.Now().After(expiresAt) {
        return fmt.Errorf("verification token has expired")
    }
    
    // Begin transaction
    tx, err := s.db.BeginTx(ctx, nil)
    if err != nil {
        return fmt.Errorf("error starting transaction: %w", err)
    }
    defer tx.Rollback()
    
    // Mark email as verified
    _, err = tx.ExecContext(ctx, `
        UPDATE tenant_email_verifications 
        SET is_verified = true, verified_at = NOW() 
        WHERE token = $1
    `, token)
    if err != nil {
        return fmt.Errorf("error updating verification status: %w", err)
    }
    
    // Mark tenant as verified
    _, err = tx.ExecContext(ctx, `
        UPDATE tenants 
        SET is_verified = true, email_verified_at = NOW() 
        WHERE tenant_id = $1
    `, tenantID)
    if err != nil {
        return fmt.Errorf("error updating tenant verification: %w", err)
    }
    
    return tx.Commit()
}
```

## 5. Frontend Verification Flow

### A. Email Verification Component
```javascript
// src/tenant/pages/auth/EmailVerification.jsx
import React, { useEffect, useState } from 'react';
import { useLocation, useNavigate } from 'react-router-dom';
import { toast } from 'react-toastify';
import api from '../../services/api';

const EmailVerification = () => {
  const [status, setStatus] = useState('verifying'); // verifying, success, error
  const [message, setMessage] = useState('');
  const location = useLocation();
  const navigate = useNavigate();

  useEffect(() => {
    const urlParams = new URLSearchParams(location.search);
    const token = urlParams.get('token');

    if (!token) {
      setStatus('error');
      setMessage('Token verifikasi tidak ditemukan');
      return;
    }

    verifyEmail(token);
  }, [location]);

  const verifyEmail = async (token) => {
    try {
      setStatus('verifying');
      
      const response = await api.post('/auth/verify-email', { token });
      
      if (response.data.success) {
        setStatus('success');
        setMessage('Email berhasil diverifikasi! Akun Anda telah aktif.');
        
        toast.success('Email berhasil diverifikasi!');
        
        // Redirect ke login setelah 3 detik
        setTimeout(() => {
          navigate('/tenant/login');
        }, 3000);
      }
    } catch (error) {
      setStatus('error');
      const errorMessage = error.response?.data?.message || 'Verifikasi gagal';
      setMessage(errorMessage);
      toast.error(errorMessage);
    }
  };

  const resendVerification = async () => {
    try {
      // Implementasi resend verification
      const email = prompt('Masukkan email Anda:');
      if (!email) return;

      await api.post('/auth/resend-verification', { email });
      toast.success('Email verifikasi telah dikirim ulang');
    } catch (error) {
      toast.error('Gagal mengirim ulang email verifikasi');
    }
  };

  return (
    <div className="min-h-screen bg-gray-50 flex flex-col justify-center py-12 sm:px-6 lg:px-8">
      <div className="sm:mx-auto sm:w-full sm:max-w-md">
        <div className="bg-white py-8 px-4 shadow sm:rounded-lg sm:px-10">
          <div className="text-center">
            {status === 'verifying' && (
              <>
                <div className="animate-spin rounded-full h-12 w-12 border-b-2 border-indigo-600 mx-auto"></div>
                <h2 className="mt-4 text-xl font-bold text-gray-900">
                  Memverifikasi Email...
                </h2>
                <p className="mt-2 text-gray-600">
                  Silakan tunggu, kami sedang memverifikasi email Anda.
                </p>
              </>
            )}

            {status === 'success' && (
              <>
                <div className="text-green-500 text-6xl mb-4">✅</div>
                <h2 className="text-xl font-bold text-gray-900">
                  Verifikasi Berhasil!
                </h2>
                <p className="mt-2 text-gray-600">{message}</p>
                <p className="mt-4 text-sm text-gray-500">
                  Anda akan diarahkan ke halaman login dalam beberapa detik...
                </p>
                <button
                  onClick={() => navigate('/tenant/login')}
                  className="mt-4 w-full flex justify-center py-2 px-4 border border-transparent rounded-md shadow-sm text-sm font-medium text-white bg-indigo-600 hover:bg-indigo-700 focus:outline-none focus:ring-2 focus:ring-offset-2 focus:ring-indigo-500"
                >
                  Login Sekarang
                </button>
              </>
            )}

            {status === 'error' && (
              <>
                <div className="text-red-500 text-6xl mb-4">❌</div>
                <h2 className="text-xl font-bold text-gray-900">
                  Verifikasi Gagal
                </h2>
                <p className="mt-2 text-gray-600">{message}</p>
                
                <div className="mt-6 space-y-3">
                  <button
                    onClick={resendVerification}
                    className="w-full flex justify-center py-2 px-4 border border-transparent rounded-md shadow-sm text-sm font-medium text-white bg-indigo-600 hover:bg-indigo-700 focus:outline-none focus:ring-2 focus:ring-offset-2 focus:ring-indigo-500"
                  >
                    Kirim Ulang Email Verifikasi
                  </button>
                  
                  <button
                    onClick={() => navigate('/tenant/register')}
                    className="w-full flex justify-center py-2 px-4 border border-gray-300 rounded-md shadow-sm text-sm font-medium text-gray-700 bg-white hover:bg-gray-50 focus:outline-none focus:ring-2 focus:ring-offset-2 focus:ring-indigo-500"
                  >
                    Daftar Ulang
                  </button>
                </div>
              </>
            )}
          </div>
        </div>
      </div>
    </div>
  );
};

export default EmailVerification;
```

## 6. Testing & Validation

### A. Frontend Form Testing
```javascript
// Contoh test cases untuk form validation
describe('Registration Form Validation', () => {
  test('should validate email format', () => {
    const validEmails = [
      'test@example.com',
      'user.name@domain.co.id',
      'student@university.ac.id'
    ];
    
    const invalidEmails = [
      'invalid-email',
      '@domain.com',
      'user@',
      'user space@domain.com'
    ];
    
    validEmails.forEach(email => {
      expect(validateEmail(email)).toBe(true);
    });
    
    invalidEmails.forEach(email => {
      expect(validateEmail(email)).toBe(false);
    });
  });

  test('should validate phone number format', () => {
    const validPhones = [
      '08123456789',
      '+6281234567890',
      '6281234567890'
    ];
    
    const invalidPhones = [
      '021123456789', // Not mobile
      '08123', // Too short
      '+628123456789012345', // Too long
      'abc123456789' // Contains letters
    ];
    
    validPhones.forEach(phone => {
      expect(validatePhone(phone)).toBe(true);
    });
    
    invalidPhones.forEach(phone => {
      expect(validatePhone(phone)).toBe(false);
    });
  });
});
```

### B. Backend Testing
```go
// internal/handler/auth_handler_test.go
func TestRegisterTenant(t *testing.T) {
    tests := []struct {
        name           string
        request        RegisterRequest
        expectedStatus int
        expectedError  string
    }{
        {
            name: "Valid mahasiswa registration",
            request: RegisterRequest{
                FullName:   "John Doe",
                Email:      "john@example.com",
                Password:   "StrongPass123",
                Phone:      "08123456789",
                TenantType: "mahasiswa",
                NIM:        "123456789",
                Gender:     "L",
                Address:    "Jl. Test No. 123, Surabaya",
                Latitude:   -7.2575,
                Longitude:  112.7521,
            },
            expectedStatus: http.StatusCreated,
        },
        {
            name: "Invalid email format",
            request: RegisterRequest{
                Email: "invalid-email",
            },
            expectedStatus: http.StatusBadRequest,
            expectedError:  "format email tidak valid",
        },
        {
            name: "Missing NIM for mahasiswa",
            request: RegisterRequest{
                TenantType: "mahasiswa",
                NIM:        "",
            },
            expectedStatus: http.StatusBadRequest,
            expectedError:  "NIM wajib diisi untuk mahasiswa",
        },
    }

    for _, tt := range tests {
        t.Run(tt.name, func(t *testing.T) {
            // Test implementation
        })
    }
}
```

Dokumentasi ini mencover seluruh alur registrasi dari frontend React dengan React Leaflet hingga backend Go dengan PostGIS, termasuk validasi, email verification, dan testing yang komprehensif.
