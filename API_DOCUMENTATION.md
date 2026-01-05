# API Documentation

Base URL: `/api` (Assuming api group is mounted at /api, based on `routes.go`)

## Media (Disabled)

> [!NOTE]
> The image capture and upload feature is temporarily disabled.

### Upload Media (Currently Unavailable)
**Endpoint:** `POST /upload/:company_code`
**Description:** Uploads an image to SeaweedFS and returns a public URL.

**Request:**
*   **Content-Type:** `multipart/form-data`
*   **Body:** `file` (binary)

**Response:**
*   **200 OK:** Returns the public URL, FID, and file name.
```json
{
  "message": "File uploaded successfully",
  "public_url": "http://seaweedfs-host/fid",
  "fid": "fid",
  "file_name": "filename.webp"
}
```
*   **400 Bad Request:** If file or company_code is missing.
*   **500 Internal Server Error:** If upload fails.

---

## Visitor

### Create Visitor
**Endpoint:** `POST /visiter/:company_code`
**Description:** Creates a new visitor record.

**Request Body:**
```json
{
  "first_name": "string (required)",
  "last_name": "string (required)",
  "mobile_no": "string (required)",
  "company_name": "string (required)",
  "department": "string (required)",
  "designation": "string (required)",
  "location": "string (required)",
  "person_to_meet": "string (required)",
  "purpose_to_meet": "string (required)",
  "email": "string (required, email)",
  "assetdetails": "string (optional)",
  "cardno": "string (optional)",
  "vehicle_detail": "string (optional)",
  "visitor_photo": "string (optional)",
  "checkIn": "string (optional, datetime: YYYY-MM-DD HH:mm:ss)",
  "status": "string (optional, oneof: CHECKEDIN CHECKEDOUT)"
}
```

**Response:**
*   **201 Created:** Returns the created visitor object.
*   **400 Bad Request:** If validation fails or creation fails.

### Get All Visitors
**Endpoint:** `GET /visiter/:company_code`
**Description:** Retrieves all visitors for a specific company.

**Response:**
*   **200 OK:** Returns an array of visitor objects.
*   **400 Bad Request:** If company_code is missing or error occurs.

### Get Visitors by UUIDs
**Endpoint:** `POST /visiter/:company_code/get-by-uuids`
**Description:** Retrieves specific visitors by their IDs.

**Request Body:**
```json
{
  "ids": ["string (uuid)", "string (uuid)"]
}
```

**Response:**
*   **200 OK:** Returns an array of visitor objects.
*   **400 Bad Request:** If body is invalid or no IDs provided.

### Get Visitor by ID
**Endpoint:** `GET /visiter/:company_code/:id`
**Description:** Retrieves a single visitor by ID.

**Response:**
*   **200 OK:** Returns a single visitor object.
*   **400 Bad Request:** If ID is missing or error occurs.

### Update Visitor
**Endpoint:** `PUT /visiter/:company_code/:id`
**Description:** Updates an existing visitor record.

**Request Body:**
```json
{
  "first_name": "string (optional)",
  "last_name": "string (optional)",
  "mobile_no": "string (optional)",
  "company_name": "string (optional)",
  "department": "string (optional)",
  "designation": "string (optional)",
  "location": "string (optional)",
  "person_to_meet": "string (optional)",
  "purpose_to_meet": "string (optional)",
  "email": "string (optional, email)",
  "assetdetails": "string (optional)",
  "cardno": "string (optional)",
  "vehicle_detail": "string (optional)",
  "visitor_photo": "string (optional)",
  "is_deleted": "boolean (optional)",
  "checkOut": "string (optional, datetime: YYYY-MM-DD HH:mm:ss)",
  "status": "string (optional, oneof: CHECKEDIN CHECKEDOUT)"
}
```

**Response:**
*   **200 OK:** Returns the update result (modified count).
*   **400 Bad Request:** If validation fails or update fails.

### Delete Visitor
**Endpoint:** `DELETE /visiter/:company_code/:id`
**Description:** Deletes a visitor record.

**Response:**
*   **200 OK:** Returns success message.
*   **400 Bad Request:** If deletion fails.

---

## Walk-in

### Create Walk-in
**Endpoint:** `POST /walkin/:company_code`
**Description:** Creates a new walk-in record.

**Request Body:**
```json
{
  "first_name": "string (required)",
  "last_name": "string (required)",
  "email": "string (required, email)",
  "mobile_no": "string (required)",
  "company_name": "string (required)",
  "person_to_meet": "string (required)",
  "purpose_to_meet": "string (required)",
  "checkIn": "string (optional, datetime: YYYY-MM-DD HH:mm:ss)",
  "status": "string (optional, oneof: CHECKEDIN CHECKEDOUT)"
}
```

**Response:**
*   **201 Created:** Returns the created walk-in object.
*   **400 Bad Request:** If validation fails.

### Get All Walk-ins
**Endpoint:** `GET /walkin/:company_code`
**Description:** Retrieves all walk-ins for a company.

**Response:**
*   **200 OK:** Returns an array of walk-in objects.
*   **400 Bad Request:** If error occurs.

### Get Walk-ins by UUIDs
**Endpoint:** `POST /walkin/:company_code/get-by-uuids`
**Description:** Retrieves specific walk-ins by IDs.

**Request Body:**
```json
{
  "ids": ["string (uuid)"]
}
```

**Response:**
*   **200 OK:** Returns an array of walk-in objects.
*   **400 Bad Request:** If body is invalid.

### Get Walk-in by ID
**Endpoint:** `GET /walkin/:company_code/:id`
**Description:** Retrieves a single walk-in by ID.

**Response:**
*   **200 OK:** Returns a single walk-in object.
*   **400 Bad Request:** If error occurs.

### Update Walk-in
**Endpoint:** `PUT /walkin/:company_code/:id`
**Description:** Updates a walk-in record.

**Request Body:**
```json
{
  "first_name": "string (optional)",
  "last_name": "string (optional)",
  "email": "string (optional, email)",
  "mobile_no": "string (optional)",
  "company_name": "string (optional)",
  "person_to_meet": "string (optional)",
  "purpose_to_meet": "string (optional)",
  "is_deleted": "boolean (optional)",
  "checkOut": "string (optional, datetime: YYYY-MM-DD HH:mm:ss)",
  "status": "string (optional, oneof: CHECKEDIN CHECKEDOUT)"
}
```

**Response:**
*   **200 OK:** Returns the update result.
*   **400 Bad Request:** If error occurs.

### Delete Walk-in
**Endpoint:** `DELETE /walkin/:company_code/:id`
**Description:** Deletes a walk-in record.

**Response:**
*   **200 OK:** Returns success message.
*   **400 Bad Request:** If error occurs.

---

## Pre-Registration

### Create Pre-Registration
**Endpoint:** `POST /pre-registration/:company_code`
**Description:** Creates a new pre-registration record.

**Request Body:**
```json
{
  "first_name": "string (required)",
  "last_name": "string (required)",
  "email": "string (required, email)",
  "company_name": "string (required)",
  "date": "string (required, date: YYYY-MM-DD)",
  "time": "string (required, time: HH:mm)",
  "purpose_of_meet": "string (required)",
  "addition_note": "string (optional)"
}
```

**Response:**
*   **201 Created:** Returns the created pre-registration object.
*   **400 Bad Request:** If validation fails.

### Get All Pre-Registrations
**Endpoint:** `GET /pre-registration/:company_code`
**Description:** Retrieves all pre-registrations for a company.

**Response:**
*   **200 OK:** Returns an array of pre-registration objects.
*   **400 Bad Request:** If error occurs.

### Get Pre-Registrations by UUIDs
**Endpoint:** `POST /pre-registration/:company_code/get-by-uuids`
**Description:** Retrieves specific pre-registrations by IDs.

**Request Body:**
```json
{
  "ids": ["string (uuid)"]
}
```

**Response:**
*   **200 OK:** Returns an array of pre-registration objects.
*   **400 Bad Request:** If body is invalid.

### Get Pre-Registration by ID
**Endpoint:** `GET /pre-registration/:company_code/:id`
**Description:** Retrieves a single pre-registration by ID.

**Response:**
*   **200 OK:** Returns a single pre-registration object.
*   **400 Bad Request:** If error occurs.

### Update Pre-Registration
**Endpoint:** `PUT /pre-registration/:company_code/:id`
**Description:** Updates a pre-registration record.

**Request Body:**
```json
{
  "first_name": "string (optional)",
  "last_name": "string (optional)",
  "email": "string (optional, email)",
  "company_name": "string (optional)",
  "date": "string (optional, date: YYYY-MM-DD)",
  "time": "string (optional, time: HH:mm)",
  "purpose_of_meet": "string (optional)",
  "addition_note": "string (optional)",
  "is_deleted": "boolean (optional)"
}
```

**Response:**
*   **200 OK:** Returns the update result.
*   **400 Bad Request:** If error occurs.

### Delete Pre-Registration
**Endpoint:** `DELETE /pre-registration/:company_code/:id`
**Description:** Deletes a pre-registration record.

**Response:**
*   **200 OK:** Returns success message.
*   **400 Bad Request:** If error occurs.

---

## Location

### Create Location
**Endpoint:** `POST /location/:company_code`
**Description:** Creates a new location.

**Request Body:**
```json
{
  "branch": "string (required)",
  "address": "string (required)",
  "capacity": "int (required, >= 0)",
  "status": "string (optional, oneof: Active Maintenance)"
}
```

**Response:**
*   **201 Created:** Returns the created location object.
*   **400/500 Error:** If validation or creation fails.

### Get All Locations
**Endpoint:** `GET /location/:company_code`
**Description:** Retrieves all locations for a company.

**Response:**
*   **200 OK:** Returns an array of location objects.
*   **400 Bad Request:** If error occurs.

### Get Locations by UUIDs
**Endpoint:** `POST /location/:company_code/get-by-uuids`
**Description:** Retrieves specific locations by IDs.

**Request Body:**
```json
{
  "ids": ["string (uuid)"]
}
```

**Response:**
*   **200 OK:** Returns an array of location objects.
*   **400 Bad Request:** If error occurs.

### Get Location by ID
**Endpoint:** `GET /location/:company_code/:id`
**Description:** Retrieves a single location by ID.

**Response:**
*   **200 OK:** Returns a single location object.
*   **400 Bad Request:** If error occurs.

### Update Location
**Endpoint:** `PUT /location/:company_code/:id`
**Description:** Updates a location record.

**Request Body:**
```json
{
  "branch": "string (optional)",
  "address": "string (optional)",
  "capacity": "int (optional, >= 0)",
  "status": "string (optional, oneof: Active Maintenance)",
  "is_deleted": "boolean (optional)"
}
```

**Response:**
*   **200 OK:** Returns the update result.
*   **400 Bad Request:** If error occurs.

### Delete Location
**Endpoint:** `DELETE /location/:company_code/:id`
**Description:** Deletes a location record.

**Response:**
*   **200 OK:** Returns success message.
*   **400 Bad Request:** If error occurs.
