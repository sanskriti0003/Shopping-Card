# Shopping Cart - Full Stack E-Commerce Application

A full-stack e-commerce shopping cart application built with **Go (Gin + GORM)** backend and **React** frontend.

## 📋 Project Overview

This is a basic e-commerce web service with the following flow:
```
User → Add Items to Cart → Order with Items in Cart → Done!
```

## 🛠 Tech Stack

### Backend
- **Go** 1.21+
- **Gin** - Web framework ([github.com/gin-gonic/gin](https://github.com/gin-gonic/gin))
- **GORM** - ORM ([github.com/jinzhu/gorm](https://github.com/jinzhu/gorm))
- **PostgreSQL** - Database

### Frontend
- **React** 18
- **React Router** - Client-side routing
- **Axios** - HTTP client

## 📁 Project Structure

```
Shopping Cart/
├── config/
│   └── database.go          # Database configuration
├── handlers/
│   ├── user_handler.go      # User API handlers
│   ├── item_handler.go      # Item API handlers
│   ├── cart_handler.go      # Cart API handlers
│   └── order_handler.go     # Order API handlers
├── middleware/
│   └── auth.go              # Authentication middleware
├── models/
│   ├── user.go              # User model
│   ├── item.go              # Item model
│   ├── cart.go              # Cart & CartItem models
│   └── order.go             # Order model
├── routes/
│   └── routes.go            # API routes setup
├── scripts/
│   └── seed_items.go        # Database seeder
├── frontend/
│   ├── public/
│   │   └── index.html
│   ├── src/
│   │   ├── components/
│   │   │   ├── Login.js     # Login screen
│   │   │   └── ListItems.js # Items listing screen
│   │   ├── services/
│   │   │   └── api.js       # API service
│   │   ├── App.js
│   │   ├── App.css
│   │   └── index.js
│   └── package.json
├── main.go                   # Application entry point
├── go.mod                    # Go modules
├── go.sum                    # Go dependencies checksum
└── Shopping_Cart_API.postman_collection.json  # Postman collection
```

## 🗄 Database Schema

```
┌─────────────────┐     ┌─────────────────┐     ┌─────────────────┐
│     users       │     │     carts       │     │     orders      │
├─────────────────┤     ├─────────────────┤     ├─────────────────┤
│ id (PK)         │────>│ id (PK)         │────>│ id (PK)         │
│ username        │     │ user_id (FK)    │     │ cart_id (FK)    │
│ password        │     │ name            │     │ user_id (FK)    │
│ token           │     │ status          │     │ created_at      │
│ cart_id         │     │ created_at      │     └─────────────────┘
│ created_at      │     └─────────────────┘
└─────────────────┘              │
                                 │
┌─────────────────┐     ┌─────────────────┐
│     items       │     │   cart_items    │
├─────────────────┤     ├─────────────────┤
│ id (PK)         │<────│ cart_id (PK,FK) │
│ name            │     │ item_id (PK,FK) │
│ status          │     │ created_at      │
│ created_at      │     └─────────────────┘
└─────────────────┘
```

## 🔌 API Endpoints

| Endpoint | Method | Description | Auth Required |
|----------|--------|-------------|---------------|
| `/users` | POST | Create a new User | No |
| `/users` | GET | List all users | No |
| `/users/login` | POST | Login user (returns token) | No |
| `/items` | POST | Create an Item | No |
| `/items` | GET | List all items | No |
| `/carts` | POST | Add items to cart | Yes (Token) |
| `/carts` | GET | List all carts | No |
| `/orders` | POST | Create order from cart | Yes (Token) |
| `/orders` | GET | List all orders | No |

### Authentication
- Token must be passed in the `Authorization` header for protected endpoints
- Single token per user (new login invalidates previous token)

## 🚀 Setup Instructions

### Prerequisites
- Go 1.21 or higher
- Node.js 16+ and npm
- PostgreSQL database

### Step 1: Database Setup

1. Install PostgreSQL if not installed
2. Create the database:
```sql
CREATE DATABASE shopping_cart;
```

### Step 2: Configure Environment

1. Create `.env` file in project root:
```env
DB_HOST=localhost
DB_USER=postgres
DB_PASSWORD=your_password
DB_NAME=shopping_cart
DB_PORT=5432
DB_SSLMODE=disable
PORT=8080
```

2. Update `DB_PASSWORD` with your PostgreSQL password

### Step 3: Run Backend

```bash
# Navigate to project directory
cd "C:\Users\Lenovo\Desktop\Shopping Cart"

# Download dependencies
go mod download
go mod tidy

# (Optional) Seed sample items
go run scripts/seed_items.go

# Start the server
go run main.go
```

Backend will start on `http://localhost:8080`

### Step 4: Run Frontend

```bash
# Navigate to frontend directory
cd frontend

# Install dependencies
npm install

# Start development server
npm start
```

Frontend will start on `http://localhost:3000`

## 📮 Postman Collection

Import `Shopping_Cart_API.postman_collection.json` into Postman to test all API endpoints.

### Testing Flow:
1. **Create User**: POST `/users` with username and password
2. **Login**: POST `/users/login` to get token
3. **Create Items**: POST `/items` to add products
4. **List Items**: GET `/items` to view all items
5. **Add to Cart**: POST `/carts` with item_ids (include token in header)
6. **Create Order**: POST `/orders` with cart_id (include token in header)
7. **View Orders**: GET `/orders` to list all orders

## 🎯 Frontend Features

1. **Login Screen**
   - Username and password input
   - Login/Signup functionality
   - Shows `window.alert("Invalid username/password")` on failure

2. **List Items Screen**
   - Displays all available items
   - Click on item to add to cart
   - **Checkout** button - converts cart to order
   - **Cart** button - shows cart items (cart_id, item_id) in alert
   - **Order History** button - shows all order IDs in alert

3. **Success Messages**
   - Toast notification on successful actions
   - "Order successful" message after checkout

## 📝 API Request/Response Examples

### Create User
```bash
POST /users
Content-Type: application/json

{
    "username": "john",
    "password": "password123"
}
```

### Login
```bash
POST /users/login
Content-Type: application/json

{
    "username": "john",
    "password": "password123"
}

Response:
{
    "token": "abc123..."
}
```

### Add Items to Cart
```bash
POST /carts
Content-Type: application/json
Authorization: <token>

{
    "item_ids": [1, 2, 3]
}
```

### Create Order
```bash
POST /orders
Content-Type: application/json
Authorization: <token>

{
    "cart_id": 1
}
```

## ⚠️ Important Notes

- A user can only be logged in from a single device (single token)
- A single user can have only one active cart
- Cart is identified by User's ID
- No inventory management (as per requirements)
- Token must be present in cart/order related requests

## 🔧 Troubleshooting

### "Failed to connect to database"
- Ensure PostgreSQL is running
- Check `.env` file has correct credentials

### "module not found"
```bash
go mod download
go mod tidy
```

### "react-scripts not found"
```bash
cd frontend
npm install
```

### Port already in use
- Close other applications using ports 8080 or 3000
- Or change PORT in `.env` file

## 📄 License

This project is created for educational/assignment purposes.
