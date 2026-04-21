# Task Management System - Problem Statement

## Overview

A Task Management System is used to manage personal tasks in a simple and organized way. It allows users to create tasks, view their tasks, update them, and delete them securely. 

---

## Core Features

1. **Login/Logout**
2. **Create tasks**
3. **View tasks**
4. **Update tasks**
5. **Delete tasks**
6. **Filter tasks by status**

---

## API Endpoints

### Auth APIs (2 Marks)

| Method | Endpoint | Description |
|--------|----------|-------------|
| POST | `/auth/login` | User login |
| POST | `/auth/logout` | User logout |

### Task APIs - Protected (4 Marks)

| Method | Endpoint | Description |
|--------|----------|-------------|
| POST | `/tasks` | Create a new task |
| GET | `/tasks` | Get all tasks for the user |
| PUT | `/tasks/{id}` | Update a task |
| DELETE | `/tasks/{id}` | Delete a task |

**Query Parameters for GET `/tasks`: (0.5 Marks)**
- `?status={status_value}` - Filter by status (pending, in_progress, completed)

---

## Database Schema

### TABLE: Users

| Column | Type | Constraints |
|--------|------|-------------|
| `id` | Integer | Primary Key |
| `name` | String | - |
| `email` | String | Unique |
| `password` | String | Hashed |
| `created_at` | Timestamp | - |

### TABLE: Tasks

| Column | Type | Constraints |
|--------|------|-------------|
| `id` | Integer | Primary Key |
| `user_id` | Integer | Foreign Key → Users.id |
| `title` | String | Required |
| `description` | String | - |
| `status` | String | pending / in_progress / completed |
| `priority` | String | low / medium / high |
| `created_at` | Timestamp | - |
| `updated_at` | Timestamp | - |

---

## Redis Configuration

| Field | Value |
|-------|-------|
| **KEY** | `JWT_TOKEN` |
| **VALUE** | `user_id` |
| **TTL** | JWT expiry time |

---

## Edge Cases (2 Marks)

### 🔐 Authentication / Authorization

- Password must contain at least one uppercase letter, one lowercase letter, one number, and one special character
- Using an expired JWT token
- Using an invalid / tampered JWT token
- User trying to access another user's task
- Missing Authorization header
- APIs called with already invalid/expired token

### 📝 Task Creation

- Creating task without title (required field)
- Creating task with invalid status (not one of: pending, in_progress, completed)
- Missing required fields (title)
- Creating task without authentication
- Title exceeds maximum length

### 📋 Get Tasks

- Fetching tasks without authentication token
- Invalid query params (status with invalid value)
- Invalid data types in query parameters

### ✏️ Update Task

- Updating a task that does not exist
- Updating another user's task
- Updating with invalid status value
- Updating without authentication
- Updating with empty title

### ❌ Delete Task

- Deleting a task that does not exist
- Deleting another user's task
- Deleting without authentication

### Data Validation

- Validate title is not empty and within length limits
- Validate status is one of the allowed values
- Trim whitespace from title and description

---

## ⭐ Features ( 1.5 Marks)

1. Add pagination for `/tasks` (limit, offset)
3. Add soft delete instead of hard delete
4. Add task priority (low, medium, high)

---

## Scoring Breakdown

- **Auth APIs**: 2 Marks
- **Task APIs**: 4.5 Marks
- **Edge Cases**: 2 Marks
- **Bonus Features**: 1.5 Marks 

**Total**: 10 Marks 

---

## Business Rules

### Task Constraints

- **Title**: Required field, max 200 characters
- **Description**: Optional field, max 1000 characters
- **Status**: Must be one of: `pending`, `in_progress`, `completed`
- **Default status**: `pending` (when creating new task)

### Task Status Flow

- **pending**: Initial status for new tasks
- **in_progress**: Task is being worked on
- **completed**: Task is finished

### Filtering Rules

- **Status filter**: Case-insensitive, exact match with allowed statuses
- Returns only tasks belonging to the authenticated user
- If no status filter provided, returns all user's tasks

---
