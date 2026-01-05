# Visitor Backend

This is the backend service for the Visitor Management System. It handles visitor registration, pre-registration, and location management.

## Features

-   **Visitor Management**: Create, update, retrieve, and delete visitor records.
-   **Pre-Registration**: Manage pre-scheduled visits.
-   **Location Management**: Manage company locations/branches.

## Technologies

-   **Go** (Golang)
-   **Gin Web Framework**
-   **MongoDB** (Driver: mongo-driver)

## Prerequisites

-   Go 1.18+
-   MongoDB instance running

## Installation

1.  Clone the repository.
2.  Install dependencies:
    ```bash
    go mod download
    ```

## Configuration

Make sure your MongoDB connection string and other configurations are set up correctly.

Required environment variables for SeaweedFS:
- `SEAWEEDFS_HOST`: SeaweedFS master/volume host
- `SEAWEEDFS_PORT`: SeaweedFS master port (e.g., 9333)
- `DOCUMENT_URL_PATH`: Optional path prefix for documents

## Running the Application

To run the application:

```bash
go run main.go
```

The server will typically start on port `8080` (or as configured).

## API Documentation

Detailed API documentation describing endpoints, request parameters, and response formats can be found in [API_DOCUMENTATION.md](./API_DOCUMENTATION.md).

## Usage

You can use tools like Postman or curl to interact with the API endpoints.
Refer to the API documentation for specific routes and payloads.
