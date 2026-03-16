# Cinema Booking System – Backend

This is the backend service for the **Cinema Booking System** built with **Go (Gin)**.

The system provides APIs for seat management, booking operations, and authentication verification.
It is designed to handle concurrent seat bookings using **Redis distributed locks**.

---

# Tech Stack

* Go (Gin Framework)
* MongoDB
* Redis
* Firebase Authentication
* Docker

---

# System Overview

The backend manages seat availability and booking operations.
It prevents multiple users from booking the same seat at the same time using a **Redis locking mechanism**.

Main responsibilities:

* Seat management
* Booking confirmation
* Authentication verification
* Distributed seat locking

---

# Architecture

```id="arch1"
Frontend (Vue)
      |
      v
Backend API (Go + Gin)
      |
      +-- Redis (Distributed Lock)
      |
      +-- MongoDB (Booking Storage)
```

---

# Authentication

The backend verifies user identity using **Firebase ID Tokens**.

Flow:

```id="authflow"
User logs in through Firebase
↓
Frontend receives ID Token
↓
Frontend sends token in Authorization header
↓
Backend verifies token using Firebase Admin SDK
```

Example header:

```id="authheader"
Authorization: Bearer <firebase_id_token>
```

---

# Seat API

## Get Seats

Returns the list of seats and their current status.

```id="seatapi"
GET /seats
```

Example response:

```json id="seatresp"
[
  {
    "seat": "A1",
    "status": "AVAILABLE"
  },
  {
    "seat": "A2",
    "status": "BOOKED"
  }
]
```

---

# Lock Seat

Locks a seat temporarily to prevent other users from selecting it.

```id="lockapi"
POST /lock-seat
```

Example request:

```json id="lockreq"
{
  "seat_id": "A1",
  "user_id": "user123"
}
```

If the seat is already locked or booked, the request will fail.

---

# Confirm Booking

After locking a seat, the user can confirm the booking.

```id="confirmapi"
POST /confirm-booking
```

Example request:

```json id="confirmreq"
{
  "seat_id": "A1",
  "user_id": "user123"
}
```

If the seat is still locked by the same user, the booking will be saved to MongoDB.

---

# Booking Flow

```id="bookingflow"
User selects seat
↓
POST /lock-seat
↓
Redis attempts to lock the seat
↓
Seat temporarily locked
↓
User confirms booking
↓
POST /confirm-booking
↓
Booking stored in MongoDB
↓
Seat status becomes BOOKED
```

---

# Preventing Double Booking

The system prevents double booking using **Redis distributed locks**.

Lock example:

```id="redislock"
SET seat:A1 user123 NX EX 300
```

Explanation:

| Option | Meaning                            |
| ------ | ---------------------------------- |
| NX     | Only set if the key does not exist |
| EX 300 | Lock expires after 5 minutes       |

This ensures that only one user can lock a seat at a time.

---

# Project Structure

```id="structure"
backend
│
├── auth
├── db
├── handlers
├── middleware
├── models
├── redis
├── routes
├── services
├── websocket
├── message
│
├── main.go
├── Dockerfile
└── docker-compose.yml
```

---

# Running the Backend

Install dependencies:

```id="gorun1"
go mod tidy
```

Run the server:

```id="gorun2"
go run main.go
```

Server runs at:

```id="gorun3"
http://localhost:8080
```

---

# Docker

The system can also be started using Docker.

```id="dockrun"
docker compose up --build
```

This will start:

* Backend API
* Redis
* MongoDB

---

# Notes

This project focuses on demonstrating:

* distributed locking
* preventing double booking
* API design for seat booking

The implementation is simplified for demonstration purposes.
