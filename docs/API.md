# API Documentation

## Base URL

```
http://localhost:8080
```

## Health Check

### Check Server Health

- **URL**: `/health`
- **Method**: `GET`
- **Response**:
  - **Code**: 200 OK
  - **Content**:
    ```json
    {
      "status": "ok",
      "message": "Server is running"
    }
    ```

## Users API

### Create User

Create a new user in the system.

- **URL**: `/users`
- **Method**: `POST`
- **Content-Type**: `application/json`

**Request Body**:
```json
{
  "name": "John Doe",
  "email": "john@example.com"
}
```

**Parameters**:
- `name` (string, required): User's full name (2-100 characters)
- `email` (string, required): User's email address (valid email format)

**Response**:
- **Code**: 201 Created
- **Content**:
  ```json
  {
    "id": "550e8400-e29b-41d4-a716-446655440000",
    "name": "John Doe",
    "email": "john@example.com"
  }
  ```

**Error Response**:
- **Code**: 400 Bad Request
  ```json
  {
    "error": "Field validation for 'email' failed on the 'email' tag"
  }
  ```

**Example cURL**:
```bash
curl -X POST http://localhost:8080/users \
  -H "Content-Type: application/json" \
  -d '{"name":"John Doe","email":"john@example.com"}'
```

---

### Get User by ID

Retrieve a specific user by their ID.

- **URL**: `/users/:id`
- **Method**: `GET`

**URL Parameters**:
- `id` (string, required): The user's ID (UUID format)

**Response**:
- **Code**: 200 OK
- **Content**:
  ```json
  {
    "id": "550e8400-e29b-41d4-a716-446655440000",
    "name": "John Doe",
    "email": "john@example.com"
  }
  ```

**Error Response**:
- **Code**: 404 Not Found
  ```json
  {
    "error": "user not found"
  }
  ```

**Example cURL**:
```bash
curl http://localhost:8080/users/550e8400-e29b-41d4-a716-446655440000
```

---

### List All Users

Retrieve all users from the system.

- **URL**: `/users`
- **Method**: `GET`

**Response**:
- **Code**: 200 OK
- **Content**:
  ```json
  [
    {
      "id": "550e8400-e29b-41d4-a716-446655440000",
      "name": "John Doe",
      "email": "john@example.com"
    },
    {
      "id": "660e8400-e29b-41d4-a716-446655440001",
      "name": "Jane Smith",
      "email": "jane@example.com"
    }
  ]
  ```

**Example cURL**:
```bash
curl http://localhost:8080/users
```

---

### Delete User

Delete a user from the system.

- **URL**: `/users/:id`
- **Method**: `DELETE`

**URL Parameters**:
- `id` (string, required): The user's ID (UUID format)

**Response**:
- **Code**: 204 No Content

**Error Response**:
- **Code**: 404 Not Found
  ```json
  {
    "error": "user not found"
  }
  ```

**Example cURL**:
```bash
curl -X DELETE http://localhost:8080/users/550e8400-e29b-41d4-a716-446655440000
```

---

## Error Handling

All error responses follow this format:

```json
{
  "error": "Error message describing what went wrong"
}
```

### Common HTTP Status Codes

- `200 OK`: Request succeeded
- `201 Created`: Resource created successfully
- `204 No Content`: Request succeeded with no response body
- `400 Bad Request`: Invalid request format or validation error
- `404 Not Found`: Resource not found
- `500 Internal Server Error`: Server error

---

## CORS Headers

The API supports CORS with the following headers:

```
Access-Control-Allow-Origin: *
Access-Control-Allow-Methods: POST, GET, PUT, DELETE, OPTIONS
Access-Control-Allow-Headers: Content-Type, Content-Length, Accept-Encoding, X-CSRF-Token, Authorization, accept, origin, Cache-Control, X-Requested-With
Access-Control-Allow-Credentials: true
```

---

## Request Examples

### Python

```python
import requests

# Create user
response = requests.post(
    'http://localhost:8080/users',
    json={'name': 'John Doe', 'email': 'john@example.com'}
)
print(response.json())

# Get user
user_id = response.json()['id']
response = requests.get(f'http://localhost:8080/users/{user_id}')
print(response.json())

# List users
response = requests.get('http://localhost:8080/users')
print(response.json())

# Delete user
requests.delete(f'http://localhost:8080/users/{user_id}')
```

### JavaScript/Node.js

```javascript
// Create user
const createUser = async () => {
  const response = await fetch('http://localhost:8080/users', {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify({
      name: 'John Doe',
      email: 'john@example.com'
    })
  });
  return await response.json();
};

// Get user
const getUser = async (userId) => {
  const response = await fetch(`http://localhost:8080/users/${userId}`);
  return await response.json();
};

// List users
const listUsers = async () => {
  const response = await fetch('http://localhost:8080/users');
  return await response.json();
};

// Delete user
const deleteUser = async (userId) => {
  await fetch(`http://localhost:8080/users/${userId}`, {
    method: 'DELETE'
  });
};
```

### Go

```go
package main

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
)

func main() {
	// Create user
	payload := map[string]string{
		"name":  "John Doe",
		"email": "john@example.com",
	}
	jsonData, _ := json.Marshal(payload)

	resp, _ := http.Post(
		"http://localhost:8080/users",
		"application/json",
		bytes.NewBuffer(jsonData),
	)
	defer resp.Body.Close()

	body, _ := io.ReadAll(resp.Body)
	println(string(body))
}
```
