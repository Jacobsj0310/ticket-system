# Ticket System Backend (Golang)

A secure, high-performance, containerized REST API for managing support tickets, written in Go.

## Features

- **JWT Authentication**: Secure user registration and login yielding JSON Web Tokens.
- **Ownership Authorization**: Users can only view, list, and transition status of tickets they own.
- **Strict State Management**: State machine validation for ticket statuses:
  - `open` -> `in_progress` -> `closed`
  - Tickets in `closed` state are locked and cannot be reopened.
  - Tickets cannot transition backwards (e.g., `in_progress` -> `open`).
- **CGO-Free Database**: Persists data to SQLite using a 100% pure Go driver (`modernc.org/sqlite`). This ensures zero dependency on native `gcc` builds and maximizes speed.
- **Docker Ready**: Multi-stage Docker build producing a minimal, secure container.

---

## Required Endpoints

| Method | Endpoint | Description | Auth Required |
|---|---|---|---|
| **GET** | `/health` | Check service health | No |
| **POST** | `/auth/register` | Register a new user | No |
| **POST** | `/auth/login` | Login and obtain JWT | No |
| **POST** | `/tickets` | Create a new ticket (Defaults to `open`) | Yes |
| **GET** | `/tickets` | List logged-in user's tickets | Yes |
| **GET** | `/tickets/{id}` | Get ticket details by ID | Yes (Owner only) |
| **PATCH** | `/tickets/{id}/status` | Transition ticket status | Yes (Owner only) |

---

## Local Run Contract

### 1. Set environment variables
Create a `.env` file (copied from `.env.example`):
```env
PORT=8080
JWT_SECRET=supersecretjwtkeychangeinproduction
DATABASE_URL=db/tickets.db
```

### 2. Build the Docker Image
```bash
docker build -t ticket-system .
```

### 3. Run the Container
```bash
docker run -p 8080:8080 ticket-system
```

### 4. Verify Health Check
```bash
curl http://localhost:8080/health
```
**Expected Response:**
```json
{
  "status": "ok"
}
```

---

## API Usage Walkthrough

### 1. Register User
```bash
curl -X POST -H "Content-Type: application/json" \
  -d '{"username":"johndoe", "password":"securepassword"}' \
  http://localhost:8080/auth/register
```

### 2. Log In
```bash
curl -X POST -H "Content-Type: application/json" \
  -d '{"username":"johndoe", "password":"securepassword"}' \
  http://localhost:8080/auth/login
```
*Saves the `"token"` value from the JSON response for subsequent calls.*

### 3. Create Ticket (Authenticated)
```bash
curl -X POST -H "Authorization: Bearer <YOUR_JWT_TOKEN>" \
  -H "Content-Type: application/json" \
  -d '{"title":"API Bug", "description":"PATCH status returns 400 when it shouldn't"}' \
  http://localhost:8080/tickets
```

### 4. List User's Tickets
```bash
curl -H "Authorization: Bearer <YOUR_JWT_TOKEN>" \
  http://localhost:8080/tickets
```

### 5. Get Ticket by ID
```bash
curl -H "Authorization: Bearer <YOUR_JWT_TOKEN>" \
  http://localhost:8080/tickets/<TICKET_ID>
```

### 6. Update Ticket Status (State transitions: open -> in_progress -> closed)
To progress to `in_progress`:
```bash
curl -X PATCH -H "Authorization: Bearer <YOUR_JWT_TOKEN>" \
  -H "Content-Type: application/json" \
  -d '{"status":"in_progress"}' \
  http://localhost:8080/tickets/<TICKET_ID>/status
```

To close the ticket:
```bash
curl -X PATCH -H "Authorization: Bearer <YOUR_JWT_TOKEN>" \
  -H "Content-Type: application/json" \
  -d '{"status":"closed"}' \
  http://localhost:8080/tickets/<TICKET_ID>/status
```

---

## Deployment Information

- **GitHub Repository**: [https://github.com/Jacobsj0310/ticket-system](https://github.com/Jacobsj0310/ticket-system)
- **Deployed Application URL**: `[DEPLOYED_URL]`
- **Public Health Check URL**: `[DEPLOYED_URL]/health`
