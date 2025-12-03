
# Task Management API

A simple REST API for managing tasks with filtering capabilities.

## Base URL
```
http://localhost:8080
```

## Endpoints

### 1. Create a Task
Create a new task with the provided details.

**Endpoint:** `POST /tasks`

**Request Body:**
```json
{
    "title": "Finish Go project",
    "description": "Implement filtering logic for the API.",
    "priority": 5,
    "dueDate": "2025-12-05T23:59:59Z"
}
```

**Example Request:**
```bash
curl http://localhost:8080/tasks \
  -d '{"title":"Titulo1","description":"dEeesss","priority":5,"dueDate":"2025-12-06T23:00:59Z"}'
```

### 2. Get All Tasks
Retrieve a list of all tasks.

**Endpoint:** `GET /tasks`

**Example Request:**
```bash
curl http://localhost:8080/tasks
```

### 3. Get Filtered Tasks
Retrieve tasks based on specified filters.

**Endpoint:** `GET /tasks`

**Query Parameters:**
- `searchText` (optional): Search in title and description
- `minPriority` (optional): Minimum priority value (inclusive)
- `maxPriority` (optional): Maximum priority value (inclusive)
- `minDueDate` (optional): Minimum due date (inclusive)
- `maxDueDate` (optional): Maximum due date (exclusive)

**Example Request:**
```bash
curl --location 'http://localhost:8080/tasks?searchText=project&minPriority=4&maxPriority=5&maxDueDate=2025-12-10T00:00:00Z'
```

**Filter Logic:**
- `searchText`: Title OR description must contain the specified text
- `priority`: Must be between minPriority and maxPriority (inclusive)
- `dueDate`: Must be between minDueDate (inclusive) and maxDueDate (exclusive)

**Example Filter Application:**
For the request `http://localhost:8080/tasks?searchText=project&minPriority=4&maxPriority=5&maxDueDate=2025-12-10T00:00:00Z`, the following filters are applied:
- title OR description must contain "project"
- priority must be between 4 and 5 (inclusive)
- dueDate must be on or before 2025-12-10 (maxDueDate exclusive)

## Data Model

### Task
```json
{
    "title": "string",
    "description": "string",
    "priority": "integer (1-5)",
    "dueDate": "datetime (ISO 8601 format)"
}
```

## Error Handling
The API returns appropriate HTTP status codes:
- 200: Success
- 400: Bad Request
- 404: Not Found
- 500: Internal Server Error

## Date Format
All dates should be in ISO 8601 format (e.g., `2025-12-05T23:59:59Z`).

## Priority Levels
Priority levels range from 1 to 5:
- 1: Lowest priority
- 5: Highest priority