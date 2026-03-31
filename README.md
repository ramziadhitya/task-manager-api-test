# Stability Team Technical Test

This repository contains a simple Task Manager API built with Go and Fiber.
Your task is to improve the stability and correctness of this system.

## Setup

Install dependencies:
go mod tidy

Run the server:
go run main.go

Server will run at:
http://localhost:3000

## Available Endpoints

GET /tasks  
GET /tasks/:id  
POST /tasks  
DELETE /tasks/:id

## Your Tasks

1. Run the project
2. Identify issues or bugs
3. Fix the issues
4. Add one improvement to the project

Examples of improvements:
- input validation
- better error handling
- improved API responses
- code refactoring

## Submission

Submit a GitHub repository containing:
- your updated code
- a README explaining:
  - what issues you found
  - how you fixed them
  - what improvement you added

  ## Issues Found

  During testing and analysis, the following issues were identified :

  1. Missing Input Validation
  The API allows creating tasks with empty request bodies or missing fields, resulting in invalid data being stored.

  2. Invalid ID Handling on Delete
  The DELETE endpoint returns a success response even when the specified task ID does not exist.

  3. Duplicate and Invalid ID Generation
  Tasks can be created with duplicate IDs or default ID values (e.g., id:0), indicating that ID generation is not properly handled.

  4. Lack of Schema Validation
  The API does not validate the scructure or data types of incoming requests, allowing unexpected or malformed data.
  
  5. Repeated Deletion of the Same Resource
  The same task ID can be deleted multiple times while still returning a success response, which is misleading and incorrect.

  🛠️ Fixes Implemented

The following fixes have been applied to address the identified issues:

1. Input Validation Added
   Implemented validation using go-playground/validator to ensure required fields such as title are not empty.

2. Server-Side ID Generation
   Replaced client-provided ID with server-controlled incremental ID using a global counter to prevent duplicate or invalid IDs.

3. Delete Endpoint Validation
   Updated delete logic to return an error response when attempting to delete a non-existent task.

4. Prevent Repeated Deletion
   Ensured that once a task is deleted, subsequent delete attempts on the same ID will return a 404 Not Found response.

🚀 Improvement Added

Consistent API Behavior
Improved the API logic to ensure responses accurately reflect the actual state of the data:
1. Return 404 Not Found when a resource does not exist
2. Prevent invalid data from being stored
3. Ensure unique and controlled ID generation

This improves reliability and correctness of the API.

📎 Notes
- The application uses in-memory storage, so all data will be reset when the server restarts.
- ID generation is handled using a simple incremental approach suitable for this implementation.