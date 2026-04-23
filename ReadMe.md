# RFID Attendance Tracking System

A comprehensive multi-tenant RFID-based attendance tracking system built with Go, PostgreSQL, and Gin. Track employee/member attendance in real-time using RFID cards.

## 📋 Table of Contents

- [Features](#features)
- [Architecture](#architecture)
- [Tech Stack](#tech-stack)
- [Quick Start](#quick-start)
- [API Documentation](#api-documentation)
- [Database Schema](#database-schema)
- [Development](#development)

## ✨ Features

### Core Attendance Tracking
- **RFID Scan Processing** - Automatic check-in/check-out detection
- **Real-time Processing** - Instant attendance recording on RFID scan
- **Scan Logging** - Track all RFID scans (recognized and unrecognized)
- **Multi-tenant Support** - Multiple organizations with isolated data schemas

### Attendance Management
- **Attendance Records** - Store and query attendance data
- **Member Management** - Create, update, and manage members
- **Device Management** - RFID device tracking per organization
- **Role-based Access** - Super admin and org-level admin roles

### Reporting & Analytics
- **Member Summaries** - Attendance statistics per member
- **Daily Reports** - Organization-wide daily summaries
- **Attendance Trends** - Analyze patterns over date ranges
- **Detailed Reports** - Comprehensive member reports with history
- **Late Tracking** - Identify late arrivals and early leaves

### Security
- **JWT Authentication** - Secure token-based auth
- **Multi-tenant Isolation** - Database schema separation per org
- **Role-based Authorization** - Permission control via roles
- **Password Hashing** - Bcrypt-based password security

## 🏗️ Architecture

### Clean Layered Architecture
```
HTTP Request
    ↓
Handlers (HTTP concerns)
    ↓
Services (Business logic)
    ↓
Repositories (Data access)
    ↓
GORM Models
    ↓
PostgreSQL Database
```

### Project Structure
```
rfid_attendance_server/
├── handlers/                    # HTTP request handlers
│   ├── admin.go                # Admin operations
│   ├── attendance.go           # Attendance endpoints
│   ├── members.go              # Member management
│   ├── organization.go         # Org operations
│   ├── scan.go                 # RFID scan handling
│   └── dto/                    # Data transfer objects
├── internal/
│   ├── services/               # Business logic layer
│   │   ├── attendance_service.go
│   │   ├── attendance_report_service.go
│   │   ├── auth_service.go
│   │   └── member_service.go
│   ├── models/                 # GORM models
│   │   ├── public/             # Public schema models
│   │   └── tenant/             # Tenant schema models
│   ├── db/                     # Database connection & migrations
│   ├── middleware/             # Authentication & tenant middleware
│   ├── my_queries/             # Generated GORM queries
│   └── config/                 # Configuration
├── repo/                       # Repository layer (data access)
│   ├── attendance_repo.go
│   ├── admin_repo.go
│   ├── member_repo.go
│   └── scan_log_repo.go
├── routes/                     # Route setup & dependency injection
├── utils/                      # Utility functions
├── scripts/                    # Database scripts
├── main.go                     # Application entry point
├── go.mod                      # Go module file
└── docker-compose.yml          # Docker compose for local development
```

## 🛠️ Tech Stack

- **Language**: Go 1.24.1
- **Web Framework**: Gin 1.10.1
- **Database**: PostgreSQL with GORM ORM
- **Authentication**: JWT (golang-jwt)
- **Hashing**: Bcrypt
- **UUID**: google/uuid
- **Environment**: godotenv

## 🚀 Quick Start

### Prerequisites
- Go 1.24.1 or higher
- PostgreSQL 12+
- Docker & Docker Compose (optional)

### Setup

1. **Clone the repository**
   ```bash
   git clone <repository-url>
   cd rfid_attendance_server
   ```

2. **Create environment file**
   ```bash
   cp .env.example .env
   # Edit .env with your database credentials
   ```

3. **Install dependencies**
   ```bash
   go mod download
   ```

4. **Run database migrations**
   ```bash
   # Migrations run automatically on startup
   go run main.go
   ```

5. **Start the server**
   ```bash
   go run main.go
   # Server starts on http://localhost:3000
   ```

### Using Docker Compose
```bash
docker-compose up -d
go run main.go
```

## 📡 API Documentation

### Authentication

**Login**
```
POST /api/auth/login
Content-Type: application/json

{
  "email": "admin@example.com",
  "password": "password123"
}

Response:
{
  "token": "eyJhbGc...",
  "status": true
}
```

### RFID Scanning

**Process RFID Scan** (No auth required - from devices)
```
POST /api/scan?tenant_schema=org_schema&rfid=12345ABC

Response:
{
  "status": true,
  "message": "RFID scan received",
  "member_id": "uuid",
  "scan_type": "check_in",  // "check_in", "check_out", "ignored"
  "record_id": "uuid",
  "timestamp": "2024-04-23T10:30:00Z"
}
```

**Get Scan Logs**
```
GET /api/scan/logs
Headers: Authorization: Bearer <token>

Response:
{
  "status": true,
  "scanLogs": [
    {
      "id": "uuid",
      "rfid_uid": "12345ABC",
      "device_id": "192.168.1.100",
      "scanned_at": "2024-04-23T10:30:00Z",
      "recognized": true
    }
  ]
}
```

### Members

**Create Member**
```
POST /api/tenant/members
Headers: Authorization: Bearer <token>
Content-Type: application/json

{
  "name": "John Doe",
  "email": "john@example.com",
  "rfid_uid": "12345ABC",
  "phone": "+1234567890",
  "department": "Engineering",
  "expected_checkin": "09:00",
  "expected_checkout": "17:00"
}
```

**List Members**
```
GET /api/tenant/members
Headers: Authorization: Bearer <token>
```

**Get Member**
```
GET /api/tenant/members/:id
Headers: Authorization: Bearer <token>
```

**Update Member**
```
PUT /api/tenant/members/:id
Headers: Authorization: Bearer <token>
Content-Type: application/json

{
  "name": "John Doe",
  "phone": "+1234567890"
}
```

**Delete Member**
```
DELETE /api/tenant/members/:id
Headers: Authorization: Bearer <token>
```

### Attendance Records

**Get Attendance by Date Range**
```
GET /api/tenant/attendance/date-range?start_date=2024-04-01&end_date=2024-04-30
Headers: Authorization: Bearer <token>

Response:
{
  "status": true,
  "records": [
    {
      "id": "uuid",
      "member_id": "uuid",
      "check_in": "2024-04-23T09:15:00Z",
      "check_out": "2024-04-23T17:30:00Z",
      "day": "2024-04-23",
      "status": "present"
    }
  ]
}
```

**Get Member Attendance**
```
GET /api/tenant/attendance/member/:member_id?start_date=2024-04-01&end_date=2024-04-30
Headers: Authorization: Bearer <token>
```

**Get Attendance by Date**
```
GET /api/tenant/attendance/date?date=2024-04-23
Headers: Authorization: Bearer <token>
```

### Reports & Analytics

**Member Attendance Summary**
```
GET /api/tenant/reports/member-summary/:member_id?start_date=2024-04-01&end_date=2024-04-30
Headers: Authorization: Bearer <token>

Response:
{
  "status": true,
  "summary": {
    "member_id": "uuid",
    "member_name": "John Doe",
    "total_work_days": 22,
    "present_days": 20,
    "absent_days": 2,
    "late_days": 3,
    "early_leave_days": 1,
    "attendance_rate": 90.91,
    "last_check_in": "2024-04-30T09:10:00Z"
  }
}
```

**Daily Summary**
```
GET /api/tenant/reports/daily-summary?date=2024-04-23
Headers: Authorization: Bearer <token>

Response:
{
  "status": true,
  "summary": {
    "date": "2024-04-23",
    "total_members": 50,
    "present_members": 48,
    "absent_members": 2,
    "late_members": 5,
    "attendance_rate": 96.0
  }
}
```

**Attendance Trend**
```
GET /api/tenant/reports/attendance-trend?start_date=2024-04-01&end_date=2024-04-30
Headers: Authorization: Bearer <token>

Response:
{
  "status": true,
  "data": {
    "start_date": "2024-04-01",
    "end_date": "2024-04-30",
    "total_days": 30,
    "daily_summaries": [...],
    "overall_stats": {
      "total_members": 50,
      "avg_attendance_rate": 94.5,
      "avg_late_days": 2.1,
      "avg_early_leave_days": 0.5,
      "highest_attender": "2024-04-15",
      "lowest_attender": "2024-04-08"
    }
  }
}
```

**Member Detailed Report**
```
GET /api/tenant/reports/member-detailed/:member_id?start_date=2024-04-01&end_date=2024-04-30
Headers: Authorization: Bearer <token>

Response:
{
  "status": true,
  "report": {
    "member_id": "uuid",
    "member_name": "John Doe",
    "member_email": "john@example.com",
    "department": "Engineering",
    "expected_check_in": "09:00",
    "expected_check_out": "17:00",
    "summary": {...},
    "recent_records": [...]
  }
}
```

### Organizations

**Create Organization** (Super Admin)
```
POST /api/organizations
Headers: Authorization: Bearer <token>
Content-Type: application/json

{
  "name": "Acme Corp",
  "email": "admin@acme.com",
  "schema_name": "acme_corp",
  "phone": "+1234567890",
  "address": "123 Main St"
}
```

**List Organizations** (Super Admin)
```
GET /api/organizations
Headers: Authorization: Bearer <token>
```

**Get Organization by ID** (Super Admin)
```
GET /api/organizations/:org_id
Headers: Authorization: Bearer <token>
```

**Get My Organization** (Org Admin)
```
GET /api/organization
Headers: Authorization: Bearer <token>
```

**Update Organization** (Org Admin)
```
PUT /api/organization
Headers: Authorization: Bearer <token>
Content-Type: application/json

{
  "name": "Acme Corp Updated",
  "phone": "+9876543210"
}
```

## 📊 Database Schema

### Public Schema (Shared)
- **admins** - System and organization admins
- **organizations** - Tenant organizations
- **action_logs** - System-wide audit logs

### Tenant Schema (Per Organization)
- **members** - Employee/member records
- **attendance_records** - Attendance check-in/check-out records
- **scan_logs** - All RFID scan events
- **devices** - RFID devices
- **roles** - Organization-specific roles
- **shifts** - Work shift definitions

## 🔧 Development

### Project Layout Philosophy

This project follows Go best practices:

- **`/internal`** - Application-specific code (not importable by other projects)
- **`/handlers`** - HTTP request handlers (thin layer)
- **Services** - Business logic (can use multiple repositories)
- **Repositories** - Data access layer (one per entity)
- **Models** - GORM ORM structs (database schema)

### Dependencies Injection

All dependencies are:
1. Created in `routes.NewApp()`
2. Stored in `routes.App` struct
3. Injected into handlers via closure

Example:
```go
func GetAttendanceByDateRange(repo repo.AttendanceRepository) gin.HandlerFunc {
    return func(c *gin.Context) {
        // Use repo here
    }
}
```

### Testing Strategy

- **Handlers**: Test HTTP input/output, mock services
- **Services**: Test business logic, mock repositories
- **Repositories**: Integration tests against test database

### Running Tests

```bash
# Run all tests
go test ./...

# Run with coverage
go test -cover ./...

# Run specific test
go test ./handlers -run TestAttendance
```

### Generating GORM Queries

When you modify models, regenerate queries:
```bash
cd scripts/gen
go run gen.go
```

## 🔐 Security Considerations

1. **Passwords** - Always hashed with bcrypt (never stored plain)
2. **JWT Tokens** - Short-lived tokens, include user ID and role
3. **Multi-tenancy** - Database schema isolation per organization
4. **CORS** - Configured to allow frontend origin
5. **Input Validation** - All inputs validated before processing
6. **Error Messages** - Generic messages to users, detailed logs server-side

## 📝 Environment Variables

```bash
DATABASE_URL=postgres://user:password@localhost:5432/rfid_attendance

# Optional
JWT_SECRET=your-secret-key
SERVER_PORT=3000
```

## 🐛 Common Issues

### Port Already in Use
```bash
# Change port in main.go or use environment variable
lsof -i :3000  # Find process
kill -9 <PID>  # Kill process
```

### Database Connection Failed
```bash
# Verify PostgreSQL is running
# Check connection string in .env
# Ensure database user has correct permissions
```

### CORS Errors
```
# Add your frontend origin to CORS config in main.go
AllowOrigins: []string{
    "http://localhost:5173",  // Add your frontend URL here
}
```

## 📚 Additional Resources

- [Go Documentation](https://golang.org/doc)
- [Gin Web Framework](https://gin-gonic.com/)
- [GORM Documentation](https://gorm.io/)
- [PostgreSQL Documentation](https://www.postgresql.org/docs/)

## 📄 License

This project is licensed under the MIT License - see LICENSE file for details.

## 👥 Contributing

1. Create a feature branch (`git checkout -b feature/amazing-feature`)
2. Commit your changes (`git commit -m 'Add amazing feature'`)
3. Push to the branch (`git push origin feature/amazing-feature`)
4. Open a Pull Request

## Support

For issues and questions, please create an issue in the repository.
