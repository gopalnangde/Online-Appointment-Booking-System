# Online Appointment Booking System — Comprehensive Architecture & Overview

## 1. Executive Summary

The **Online Appointment Booking System** is a full-stack web application built to connect **Customers** (patients/clients) with **Service Providers** (doctors, consultants, contractors, etc.). It facilitates provider discovery, dynamic appointment scheduling based on real-time availability, appointment status tracking, rating & review feedback loops, and automated SMTP email notifications.

---

## 2. Technology Stack & Key Libraries

### Backend Architecture
- **Language & Runtime**: Go (Golang 1.26+)
- **HTTP Framework**: [Gin Web Framework (`github.com/gin-gonic/gin`)](https://github.com/gin-gonic/gin) — High-performance HTTP router and middleware engine.
- **ORM & Database**: [GORM (`gorm.io/gorm`)](https://gorm.io/) with MySQL Driver — Object-Relational Mapping for schema auto-migration and database operations.
- **Security & Authentication**:
  - `golang.org/x/crypto/bcrypt` for secure password hashing.
  - `github.com/golang-jwt/jwt/v5` for JSON Web Tokens (JWT) payload signing and claims validation.
- **Validation & Environment**: `go-playground/validator/v10` for DTO request validation; `joho/godotenv` for runtime environment configuration loading.

### Frontend Architecture
- **Framework**: Vue 3 (Composition API / Options API) powered by Vite.
- **Routing**: Vue Router 4 with client-side navigation guards (checking JWT authentication and role-based permissions).
- **UI Components & Icons**: PrimeVue (`^3.53`) and PrimeIcons (`^8.0`).
- **HTTP Client**: Native `fetch` wrapper encapsulated in `src/services/api.js` with centralized token injection and error handling.

---

## 3. Core System Modules & Features

```mermaid
graph TD
    Client[Vue 3 SPA Frontend] -->|REST API Requests / JWT| Gin[Gin Backend API]
    Gin --> Auth[Auth Middleware]
    Auth --> Controllers[Controllers Layer]
    Controllers --> Services[Services Layer]
    Services --> Repos[Repository Layer]
    Services --> SMTP[SMTP Email Engine]
    Repos --> DB[(MySQL Database)]
```

### A. Authentication & User Management (`Auth`)
- **Roles**: Dual role support — `Customer` and `ServiceProvider`.
- **JWT Auth**: Issues signed JWT tokens upon login containing User ID and Role.
- **Password Reset Flow**: Uses 6-digit One-Time Passwords (OTPs) sent via SMTP email with expiration validation (`password_reset_otps` table).
- **User Profiles**: Allows users to manage personal info (Name, Email, Phone) and password updates.

### B. Service Provider Profiles & Availability (`Provider`)
- **Provider Onboarding**: Providers construct a profile detailing their specialization, years of experience, address/city/pincode, bio description, and workable time slots.
- **Dynamic Slot Management**: Available time slots are saved per provider and presented dynamically during customer booking.

### C. Appointment Engine & Workflow (`Appointment`)
- **Booking Flow**: Customers select a provider, date, available time slot, and provide booking notes/reasons.
- **Lifecycle Management**:
  - `Pending`: Newly created appointment awaiting provider action.
  - `Confirmed`: Accepted by the service provider.
  - `Completed`: Marked finished after service delivery.
  - `Cancelled`: Terminated by either customer or provider.
- **Automated Emails**: System sends automated SMTP email notifications to both customer and provider upon booking creation and status updates.
- **Pagination & Filters**: Client-side & server-assisted paginated tables for managing appointments.

### D. Reviews & Ratings System (`Review`)
- **Feedback Loops**: Customers can leave 1-to-5 star ratings and reviews for providers upon appointment completion.
- **Rating Summaries**: Providers display aggregated average rating scores and review counts on their profile card/view.

### E. Platform Analytics & Dashboard (`Stats`)
- **Provider Dashboard**: Provider-specific metrics (Total Appointments, Confirmed, Pending, Completed, Cancelled counts).
- **System Metrics**: Overview stats for administrative or dashboard insights.

---

## 4. Database Schema & Data Models

```mermaid
erDiagram
    USERS ||--o| SERVICE_PROVIDER_PROFILES : "has profile"
    USERS ||--o{ APPOINTMENTS : "books / receives"
    APPOINTMENTS ||--o| REVIEWS : "generates"
    USERS ||--o{ PASSWORD_RESET_OTPS : "requests"

    USERS {
        uint id PK
        string name
        string email
        string phone
        string password
        string role
        datetime created_at
    }

    SERVICE_PROVIDER_PROFILES {
        uint id PK
        uint user_id FK
        string specialization
        text description
        string address
        string city
        string state
        string pin_code
        int experience
        text available_slots
    }

    APPOINTMENTS {
        uint id PK
        uint customer_id FK
        uint provider_id FK
        string service_title
        string booking_date
        string booking_time
        text notes
        string status
        datetime created_at
    }

    REVIEWS {
        uint id PK
        uint appointment_id FK
        uint customer_id FK
        uint provider_id FK
        int rating
        text comment
        datetime created_at
    }

    PASSWORD_RESET_OTPS {
        uint id PK
        string email
        string otp
        datetime expires_at
        bool is_used
    }
```

---

## 5. Directory Structure Overview

### Backend Directory (`/backend`)
```
backend/
├── config/           # Environment variable loading & config structures
├── constants/        # System constants & error codes
├── controllers/      # HTTP handlers converting requests/responses
├── database/         # Database connection init & GORM AutoMigrate
├── dto/              # Data Transfer Objects for API request validation
├── middleware/       # CORS setup, JWT Auth, Role checking middleware
├── models/           # GORM entity models (User, Appointment, Provider, Review, OTP)
├── repository/       # Data access layer interacting with database
├── routes/           # Gin route definitions & endpoints grouping
├── services/         # Core business logic layer (Auth, Appointment, Email, Stats)
├── utils/            # JWT signing, Bcrypt hashing, SMTP mailers
├── main.go           # Application entrypoint & dependency injection wireup
└── .env              # Environment configurations (Port, DB credentials, SMTP, JWT)
```

### Frontend Directory (`/frontend`)
```
frontend/
├── src/
│   ├── assets/       # CSS styles & static assets
│   ├── components/   # Reusable UI components & modals (BookingModal, Navbar, Footer, etc.)
│   ├── router/       # Vue Router navigation setup & auth guards
│   ├── services/     # API fetch layer (`api.js`) for communicating with Go backend
│   ├── views/        # Page views (Home, Login, Register, Profile, Appointments, ProviderDashboard, Providers)
│   ├── App.vue       # Root component wrapper
│   └── main.js       # App entrypoint initializing Vue, Router, PrimeVue
├── index.html        # HTML layout shell
├── package.json      # Dependencies & scripts configuration
└── vite.config.js    # Vite build & dev server config
```

---

## 6. End-to-End Execution Flow

1. **User Authentication**:
   - User logs in via `/api/auth/login`. Gin backend validates credentials against `users` table via bcrypt and returns JWT token + user profile.
   - Frontend stores token in `localStorage` and injects it into `Authorization: Bearer <token>` for all API calls.

2. **Provider Discovery & Booking**:
   - Customer searches providers on `/providers`.
   - Clicks on a provider to open `ProviderProfile.vue` or opens `BookingModal.vue`.
   - Selects from available dynamic slots defined in `service_provider_profiles.available_slots`.
   - Submits booking request to `POST /api/appointments`.

3. **Status Update & Email Dispatch**:
   - Service Provider sees appointment on `ProviderDashboard.vue`.
   - Updates status (e.g. `Confirmed` or `Completed`) via `PATCH /api/appointments/:id/status`.
   - `AppointmentService` updates the database record and triggers `SendAppointmentStatusEmail` via SMTP mailer to notify the customer.
