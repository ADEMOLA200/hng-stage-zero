# HNG Stage Zero - Backend Task

A Go/Gin API that returns profile information with dynamic cat facts.

## Requirements

- Go 1.21+  # Fixed version (1.25 isn't out yet)
- Internet connection (for Cat Facts API)

## Setup

1. Clone the repository:
```bash
git clone https://github.com/ADEMOLA200/hng-stage-zero.git
cd hng-stage-zero
```

2. Install dependencies:
```bash
go mod tidy
```

3. Update your personal information in `handlers/profile.go`:
   - Email
   - Full Name  
   - Backend Stack

4. Run the application:
```bash
go run main.go
```

OR

```bash
go run .
```

5. Test the endpoint:
```bash
curl http://localhost:8080/me
```

## API Endpoint

- `GET /me` - Returns profile information with cat fact

## Response Format

```json
{
  "status": "success",
  "user": {
    "email": "your.email@example.com",
    "name": "Your Full Name", 
    "stack": "Go/Gin"
  },
  "timestamp": "2024-01-15T10:30:00.123456Z",
  "fact": "Cats can jump up to 6 times their length."
}
```
