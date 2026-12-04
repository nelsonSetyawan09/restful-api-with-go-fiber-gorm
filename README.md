# Go Fiber GORM REST API

A RESTful API built with **Golang, Fiber v3, GORM, and MySQL**. This project demonstrates how to build a backend application using a structured architecture, dependency injection, JWT authentication, password hashing, request validation, and database management.

## 🚀 Tech Stack

- **[Go](https://go.dev/)** – Backend programming language.
- **[Fiber v3](https://github.com/gofiber/fiber)** – Web framework for building HTTP APIs.
- **[GORM](https://gorm.io/)** – ORM library for database operations.
- **[MySQL](https://www.mysql.com/)** – Relational database.
- **[JWT](https://github.com/golang-jwt/jwt)** – Token-based authentication.
- **[Bcrypt](https://pkg.go.dev/golang.org/x/crypto/bcrypt)** – Password hashing.
- **[Validator](https://github.com/go-playground/validator)** – Request validation.

## ✨ Features

### Authentication & Authorization
- User registration.
- User login.
- JWT-based authentication.
- Protected routes using authentication middleware.
- Role-based user information.
- Password hashing using bcrypt.
- Change password with current password verification.

### User Management
- Get authenticated user information.
- Get user details.
- Update user profile.
- Update user information individually.
- Soft delete support.
- Input validation.

### Product Management
- Create products.
- Retrieve products.
- Update product information.
- Partial product updates.
- Delete products.
- Product input validation.

### Database
- MySQL database integration.
- GORM ORM.
- Automatic database migration.
- Soft delete using GORM.

## 📁 Project Structure

```text
go-fiber-gorm/
│
├── database/
│   └── database.go
│
├── entity/
│   ├── user.go
│   └── product.go
│
├── controllers/
│   ├── auth_controller.go
│   ├── user_controller.go
│   └── product_controller.go
│
├── middleware/
│   └── auth_middleware.go
│
├── helpers/
│   ├── response.go
│   ├── password.go
│   └── validation.go
│
├── migration/
│   └── migration.go
│
├── req/
│   ├── user_request.go
│   └── product_request.go
│
├── routes/
│   └── routes.go
│
├── .env
├── .gitignore
├── go.mod
├── go.sum
└── main.go
```

## ⚙️ Requirements

Make sure you have installed:

- Go
- MySQL
- Git

## 📦 Installation

**1. Clone the repository**

```bash
git clone https://github.com/nelsonSetyawan09/go-fiber-gorm.git

cd go-fiber-gorm
```

**2. Install dependencies**

```bash
go mod download
```

**3. Create MySQL database**

```sql
CREATE DATABASE go_fiber_gorm;
```

**4. Configure environment variables**

Create a `.env` file in the project root.

```env
JWT_SECRET=your_secret_key
```

Configure your MySQL connection in the database configuration according to your local environment.

**5. Run the application**

```bash
go run main.go
```

The API will be available at:

```text
http://localhost:8080
```

## 🔐 Authentication

This project uses JSON Web Tokens (JWT) for authentication.

For protected endpoints, include the JWT token in the Authorization header.

```http
Authorization: Bearer YOUR_ACCESS_TOKEN
```

Example:

```http
GET /auth/me
Authorization: Bearer YOUR_ACCESS_TOKEN
```

## 📡 API Endpoints

### Authentication

| Method | Endpoint | Description | Authentication |
|---|---|---|---|
| POST | `/auth/register` | Register a new user | No |
| POST | `/auth/login` | User login | No |
| GET | `/auth/me` | Get authenticated user | Yes |

### User

| Method | Endpoint | Description | Authentication |
|---|---|---|---|
| GET | `/user/profile` | Get user profile | Yes |
| PATCH | `/user/profile` | Update user profile | Yes |
| PATCH | `/user/change-password` | Change password | Yes |

### Products

| Method | Endpoint | Description | Authentication |
|---|---|---|---|
| GET | `/api/products` | Get all products | Yes |
| GET | `/api/products/:id` | Get product by ID | Yes |
| POST | `/api/products` | Create product | Yes |
| PATCH | `/api/products/:id` | Update product | Yes |
| DELETE | `/api/products/:id` | Delete product | Yes |

*Note: Authentication requirements and endpoint paths should match the route configuration in the application.*

## 📝 Example Request

### User Login

```http
POST /auth/login
Content-Type: application/json
Accept: application/json

{
  "email": "user@example.com",
  "password": "password123"
}
```

### Change Password

```http
PATCH /user/change-password
Authorization: Bearer YOUR_ACCESS_TOKEN
Content-Type: application/json

{
  "current_password": "password123",
  "new_password": "newpassword123"
}
```

### Update User Profile

```http
PATCH /user/profile
Authorization: Bearer YOUR_ACCESS_TOKEN
Content-Type: application/json

{
  "name": "John Doe",
  "phone": "081234567890"
}
```

## 🛡️ Security

This project implements several security practices:

- Passwords are hashed using bcrypt.
- JWT tokens are used to authenticate users.
- Protected endpoints require valid authentication.
- User information is retrieved from authenticated token claims.
- Request payloads are validated before database operations.
- Sensitive information is excluded from user responses.

## 🧑‍💻 Development

Run the application:

```bash
go run main.go
```

Format Go code:

```bash
go fmt ./...
```

Run tests:

```bash
go test ./...
```

Check dependencies:

```bash
go mod tidy
```

## 📄 License

This project is intended for learning and development purposes.
