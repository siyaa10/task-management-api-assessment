# Task Management REST API

## Project Overview

A Task Management REST API developed using **Go and Gin**, following clean layered architecture.

The application supports creating, retrieving, updating and deleting tasks, along with additional features such as status filtering, keyword search and pagination.

## Technologies Used

- Go (Golang)
- Gin Web Framework
- In-memory storage
- Postman

## Project Structure

```text
task-management-api-assessment/
├── internal/
│   ├── apperr/
│   │   └── errors.go
│   ├── handler/
│   │   └── task_handler.go
│   ├── model/
│   │   └── task.go
│   ├── repository/
│   │   ├── task_repository.go
│   │   └── memory_repository.go
│   └── service/
│       └── task_service.go
├── main.go
├── go.mod
├── go.sum
├── README.md
└── screenshots/
```

## Architecture

The project follows layered architecture:

- **Handler:** Handles HTTP requests and responses.
- **Service:** Implements business logic and validations.
- **Repository:** Manages task storage and retrieval.
- **Model:** Defines the task data structure.
- **Apperr:** Defines application-specific errors.

**Request Flow:**

`Handler → Service → Repository → In-memory Storage`

## Setup Instructions

**Prerequisite:** Go installed on your system.

### 1. Clone the repository

```bash
git clone https://github.com/siyaa10/task-management-api-assessment.git
```

### 2. Navigate to the project directory

```bash
cd task-management-api-assessment
```

### 3. Install dependencies

```bash
go mod tidy
```

### 4. Run the application

```bash
go run .
```

The server starts at:

`http://localhost:8080`

## API Endpoints

**Base URL:** `http://localhost:8080/api/v1`

| Method | Endpoint | Description |
|---|---|---|
| POST | `/tasks` | Create a task |
| GET | `/tasks` | Retrieve all tasks |
| GET | `/tasks/:id` | Retrieve a task by ID |
| PUT | `/tasks/:id` | Update a task |
| DELETE | `/tasks/:id` | Delete a task |

## Task Request Example

**POST `/api/v1/tasks`**

Request Body:

```json
{
  "title": "Learn Go",
  "description": "Practice Go programming",
  "status": "Pending"
}
```

**Successful Response: `201 Created`**

```json
{
  "id": 1,
  "title": "Learn Go",
  "description": "Practice Go programming",
  "status": "Pending",
  "created_at": "2026-12-08T08:00:00Z"
}
```

Each task contains an automatically generated ID and creation timestamp.

Allowed statuses: `Pending`, `Completed`.

## Additional Features

### 1. Status Filtering

Retrieve tasks based on their status.

```http
GET /api/v1/tasks?status=Pending
```

### 2. Keyword Search

Search tasks using keywords in their titles or descriptions.

```http
GET /api/v1/tasks?search=Go
```

Search is case-insensitive.

### 3. Pagination

Retrieve tasks in pages with a specified result limit.

```http
GET /api/v1/tasks?page=1&limit=5
```

Default values:
- Page: 1
- Limit: 10

The limit must be between 1 and 100.

### Combined Filtering, Search and Pagination

These features can be used together.

```http
GET /api/v1/tasks?status=Pending&search=Go&page=1&limit=5
```

## Validation and Error Handling

The application validates incoming requests and handles errors consistently.

- Title, description and status are required.
- Task status must be `Pending` or `Completed`.
- Task IDs must be valid positive integers.
- Invalid status filters are rejected.
- Pagination parameters are validated.

**Example Error Response:**

```json
{
  "error": "invalid input"
}
```

### HTTP Status Codes

| Status Code | Description |
|---|---|
| 200 | Successful request |
| 201 | Task created |
| 204 | Task deleted |
| 400 | Invalid input |
| 404 | Task not found |
| 500 | Internal server error |

## Testing

All five CRUD endpoints and the additional features were tested using Postman.

Testing includes:
- Creating, retrieving, updating and deleting tasks.
- Validating empty required fields and invalid statuses.
- Handling nonexistent and invalid task IDs.
- Filtering tasks by status.
- Searching tasks using keywords.
- Retrieving paginated results.
- Combining filtering, search and pagination.
- Validating pagination parameters.

Screenshots demonstrating API requests and responses are included in the `screenshots` folder.

## Storage

The application uses an in-memory Go map for storing tasks. A mutex protects shared task data during concurrent access.

**Note:** Task data is temporary and is lost when the application stops or restarts.