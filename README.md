# 🪙 Stocky Backend Assignment

A backend service built in **Golang (Gin Framework)** with **PostgreSQL** to manage users and reward transactions, following the assignment requirements.

---

## 🚀 Tech Stack

| Component  | Technology                             |
| ---------- | -------------------------------------- |
| Language   | Go (1.21+)                             |
| Framework  | Gin                                    |
| Database   | PostgreSQL 18                          |
| ORM        | Native SQL (database/sql + pgx driver) |
| Logger     | Logrus (optional)                      |
| Env Loader | godotenv                               |
| Data Type  | UUID primary/foreign keys              |

---

## ⚙️ Project Structure

stocky-backend/
├── cmd/server/ # Main entry point
│ └── main.go
├── internal/
│ ├── handlers/ # Route handlers (Gin controllers)
│ │ └── handlers.go
│ ├── model/ # Struct models
│ │ └── models.go
│ ├── service/ # Business logic
│ │ └── service.go
│ └── store/ # Database connection
│ └── store.go
├── migrations/ # SQL schema setup
│ └── 001_init.sql
├── postman/ # Postman collection
│ └── stocky.postman_collection.json
├── .env
├── go.mod
└── README.md

---

## 🧩 Setup Instructions

### 1️⃣ Prerequisites

- Install **Go** (v1.21 or later)
- Install **PostgreSQL**
- Ensure your DB is running on port **5432**

### 2️⃣ Create Database

In `psql`:

```sql
CREATE DATABASE assignment;

Then apply the schema:

\i 'D:/Study/Code/Self-Projects/stocky-backend/migrations/001_init.sql'

3️⃣ Configure Environment Variables

Create .env in the project root:

PORT=8080
DATABASE_URL=postgres://postgres:YOUR_PASSWORD@localhost:5432/assignment?sslmode=disable
LOG_LEVEL=info

4️⃣ Install Dependencies

go mod tidy

5️⃣ Run Server

From project root:
go run cmd/server/main.go

Output:

✅ Connected to PostgreSQL successfully!
🚀 Server running on port 8080


🔗 API Endpoints
🩺 Health Check

GET /health
✅ Check DB and server status
Response:
{"status": "OK", "database": "connected"}


🪙 Create Reward

POST /reward
Insert a new reward entry for a user.

Body:
{
  "request_id": "550e8400-e29b-41d4-a716-446655440001",
  "user_id": "550e8400-e29b-41d4-a716-446655440000",
  "symbol": "RELIANCE",
  "shares": 12.345,
  "source": "onboarding",
  "note": "Signup bonus"
}

Response:
{"message": "Reward created successfully"}


📊 Today’s Stocks

GET /today-stocks/:userId
Fetch all reward entries for today for a user.

Example:
GET /today-stocks/550e8400-e29b-41d4-a716-446655440000


Response:
{
  "user_id": "550e8400-e29b-41d4-a716-446655440000",
  "rewards": [...]
}


💹 Historical INR

GET /historical-inr/:userId
Fetch daily INR valuation of user rewards (using static rate ₹2500/share).

Response:
{
  "user_id": "550e8400-e29b-41d4-a716-446655440000",
  "historical": [
    {"date": "2025-11-11", "total_inr": 30862.5}
  ]
}


📈 Stats / Portfolio

GET /stats/:userId
Fetch total shares and current INR value per stock symbol.

Response:

{
  "user_id": "550e8400-e29b-41d4-a716-446655440000",
  "stats": [
    { "symbol": "RELIANCE", "total_shares": 12.345, "total_inr": 30862.5 }
  ]
}


🧪 Testing via Postman

Import postman/stocky.postman_collection.json

Run the following requests in order:

POST /reward

GET /today-stocks/:userId

GET /historical-inr/:userId

GET /stats/:userId


📜 Notes

All IDs use UUID format (RFC 4122)

Database connection uses pgx driver with sslmode=disable

INR value is mocked (₹2500/share) for simplicity

Fully compliant with assignment specs for:

UUID-based schema

Referential integrity

Clean folder structure

REST endpoints with Gin

Postman documentation


🧑‍💻 Author

Biswayan Banerjee
Stocky Backend Assignment — November 2025


_Assignment implemented by Biswayan Banerjee — submitted on 11th Nov 2025_
