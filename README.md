# Employee Leave Request Management API

Week 5 assessment project: a small REST API built with Go and the Gin framework. It lets employees submit leave requests and lets clients retrieve requests from the running application.

The project currently supports submitting a leave request, listing all submitted requests, retrieving one request by its ID, and filtering requests by status. Records are kept in an in-memory Go slice; this project does not use a database.

## 1. Project Overview

The Employee Leave Request Management API demonstrates how to build a basic JSON API with Gin. Employees can:

- Submit a leave request.
- View all submitted leave requests.
- Retrieve an individual leave request using its ID.
- Filter leave requests by status. The current application creates requests with the `Pending` status.

Requests are stored in an in-memory slice for the lifetime of the application process. This keeps the assessment setup simple and avoids database integration.

## 2. Technologies Used

- **Go** — programming language used to implement the API.
- **Gin Web Framework** — HTTP router and JSON request/response handling.
- **JSON** — format used for request bodies and responses.
- **Postman** — suggested client for sending requests and inspecting responses. Postman is not a Go module dependency.

## 3. Project Structure

The project files inspected for this README are:

```text
Employee - Leave -Request - Management - API/
├── README.md   # Project guide and API documentation
├── go.mod      # Go module name, Go version, and Gin dependency
├── go.sum      # Checksums for Gin and its Go module dependencies
└── main.go     # Data structs, in-memory storage, handlers, routes, and server startup
```

There is currently no `screenshots/` directory in the project. The Postman image links below are placeholders for screenshots to add later; no screenshots were found during inspection.

## 4. Installation and Setup

Install Go, then open a terminal in the project directory.

This project already has a `go.mod` file and Gin is already listed as a dependency. For a fresh project only, the equivalent initialization commands are:

```sh
go mod init employee-leave-management-api
go get github.com/gin-gonic/gin
```

For this existing project, download the dependencies recorded in `go.mod`:

```sh
go mod download
```

Start the API with:

```sh
go run .
```

The server listens on port **8080** at `http://localhost:8080`. The root URL (`GET /`) returns a small JSON message confirming that the API is running.

## 5. API Endpoints

The four leave request endpoints are:

| Method | Endpoint | Description |
|---|---|---|
| POST | `/leave-requests` | Submit a new leave request |
| GET | `/leave-requests` | Retrieve all leave requests |
| GET | `/leave-requests/:id` | Retrieve a specific request by ID |
| GET | `/leave-requests/status/:status` | Filter requests by status |

The application also has a root status route, `GET /`, which returns `{"message":"Employee Leave Management API is running"}`.

### POST `/leave-requests`

Submit a JSON body with these required fields: `employee_name`, `employee_id`, `leave_type`, `start_date`, `end_date`, and `reason`. The accepted leave types are exactly `Annual`, `Sick`, and `Personal`. Dates must use `YYYY-MM-DD`.

Example request:

```http
POST http://localhost:8080/leave-requests
Content-Type: application/json
```

```json
{
  "employee_name": "Aarav Sharma",
  "employee_id": "EMP-1001",
  "leave_type": "Annual",
  "start_date": "2026-12-10",
  "end_date": "2026-12-12",
  "reason": "Family trip"
}
```

On success, the API returns **201 Created** and the stored request, including its generated `id` and server-assigned `status`. Invalid JSON, missing required fields, unsupported leave types, invalid dates, or an invalid date range return **400 Bad Request**. An ID-generation failure returns **500 Internal Server Error**.

Example successful response (the ID will differ each time):

```json
{
  "id": "0de6c70d-a2ec-4f04-a8a1-8cd149b2e98c",
  "employee_name": "Aarav Sharma",
  "employee_id": "EMP-1001",
  "leave_type": "Annual",
  "start_date": "2026-12-10T00:00:00Z",
  "end_date": "2026-12-12T00:00:00Z",
  "reason": "Family trip",
  "status": "Pending"
}
```

### GET `/leave-requests`

Retrieve every request currently in memory. No request body or query input is needed. The response is a JSON array with **200 OK**; when no requests have been submitted, it is an empty array (`[]`).

```http
GET http://localhost:8080/leave-requests
```

### GET `/leave-requests/:id`

Replace `:id` with the ID returned by the POST endpoint. A matching record is returned as JSON with **200 OK**. If no request has that ID, the API returns **404 Not Found** and `{"error":"Leave request not found"}`.

```http
GET http://localhost:8080/leave-requests/0de6c70d-a2ec-4f04-a8a1-8cd149b2e98c
```

### GET `/leave-requests/status/:status`

Replace `:status` with a supported status. Currently, only the exact value `Pending` is supported. The response is a JSON array with **200 OK**, including `[]` when there are no matching requests. An unsupported status returns **400 Bad Request**.

```http
GET http://localhost:8080/leave-requests/status/Pending
```

## 6. Sample POST Request

Use this JSON body in Postman with `POST http://localhost:8080/leave-requests` and the `Content-Type: application/json` header:

```json
{
  "employee_name": "Aarav Sharma",
  "employee_id": "EMP-1001",
  "leave_type": "Sick",
  "start_date": "2026-12-15",
  "end_date": "2026-12-16",
  "reason": "Recovery from illness"
}
```

The client supplies the six request fields shown above. The backend generates the `id` and automatically sets the initial `status` to `Pending`. The input struct does not include `id` or `status`, so these values are not populated from the request body.

## 7. Implementation Details

### Go Structs

`LeaveRequest` is the storage and response model. It has these fields:

| Go field | JSON key | Go type | Purpose |
|---|---|---|---|
| `ID` | `id` | `string` | Backend-generated unique request identifier |
| `EmployeeName` | `employee_name` | `string` | Employee's name |
| `EmployeeID` | `employee_id` | `string` | Employee identifier |
| `LeaveType` | `leave_type` | `string` | Requested category of leave |
| `StartDate` | `start_date` | `time.Time` | First day of the leave |
| `EndDate` | `end_date` | `time.Time` | Last day of the leave |
| `Reason` | `reason` | `string` | Explanation for the request |
| `Status` | `status` | `string` | Current request status, initially `Pending` |

The JSON tags tell Go which JSON property corresponds to each Go field. The separate `CreateLeaveRequestInput` struct represents client input and intentionally has no `ID` or `Status` fields.

### In-Memory Storage

The package-level variable `leaveRequests` is a slice of `LeaveRequest` records. The `newLeaveRequest` function appends each valid new request to that slice. The GET handlers read from the same slice. Storage exists only while this process is running; stopping or restarting the program clears the records.

### Unique ID Generation

`generateLeaveRequestID` uses Go's standard-library `crypto/rand` package to fill 16 bytes with cryptographically secure random data. It sets the version and variant bits, then formats the bytes as a UUID-style version 4 identifier. No external ID-generation package is used. The function returns an error if random data cannot be read; the POST handler responds with **500 Internal Server Error** in that case.

### Request Handlers

- `createLeaveRequestHandler` binds and validates the POST body, parses dates, creates a request, stores it, and returns **201 Created**.
- `getLeaveRequestsHandler` returns all stored requests with **200 OK**. It converts an uninitialized nil slice into an empty slice so the JSON response is `[]` rather than `null`.
- `getLeaveRequestByIDHandler` reads the requested ID from the URL, searches the slice, and returns either the record with **200 OK** or an error with **404 Not Found**.
- `getLeaveRequestsByStatusHandler` reads and validates the status URL parameter, filters the slice, and returns a JSON array with **200 OK** or **400 Bad Request** for an unsupported status.

### Routing

In `main`, Gin's router connects each HTTP method and path to its handler:

```go
router.POST("/leave-requests", createLeaveRequestHandler)
router.GET("/leave-requests", getLeaveRequestsHandler)
router.GET("/leave-requests/:id", getLeaveRequestByIDHandler)
router.GET("/leave-requests/status/:status", getLeaveRequestsByStatusHandler)
```

The `:id` and `:status` parts are named URL parameters. Gin makes their values available to handlers through `c.Param("id")` and `c.Param("status")`.

## 8. Binding and Validation

### Binding using `ShouldBindJSON()`

Binding means reading the incoming JSON request body and copying its values into a Go value. The POST handler declares a `CreateLeaveRequestInput` value and passes its address to Gin:

```go
var input CreateLeaveRequestInput

if err := c.ShouldBindJSON(&input); err != nil {
    c.JSON(http.StatusBadRequest, gin.H{
        "error": "Invalid JSON or missing required fields: " + err.Error(),
    })
    return
}
```

`ShouldBindJSON()` is used because this endpoint expects JSON. It returns an error to the handler if the body cannot be decoded or if validation fails. The handler can then send a JSON error response with **400 Bad Request** and stop processing. This also means malformed JSON is rejected before any request is stored.

### Struct Tag Validation

The input struct uses Gin's `binding:"required"` tags:

```go
EmployeeName string `json:"employee_name" binding:"required"`
EmployeeID   string `json:"employee_id" binding:"required"`
LeaveType    string `json:"leave_type" binding:"required"`
StartDate    string `json:"start_date" binding:"required"`
EndDate      string `json:"end_date" binding:"required"`
Reason       string `json:"reason" binding:"required"`
```

Each `json:"..."` tag maps the JSON key to the Go field. Each `binding:"required"` tag tells Gin to reject a request when that field is absent or empty. These checks happen as part of `ShouldBindJSON()`.

### Additional/Custom Validation

The handler performs additional checks after binding. These are ordinary Go logic rather than `binding` tags:

**Allowed leave types:** Only exact values `Annual`, `Sick`, and `Personal` are accepted.

```go
switch input.LeaveType {
case "Annual", "Sick", "Personal":
default:
    c.JSON(http.StatusBadRequest, gin.H{"error": "leave_type must be Annual, Sick, or Personal"})
    return
}
```

**Date format and valid dates:** Each input date is parsed using the Go layout `2006-01-02`, which represents `YYYY-MM-DD`. `time.Parse` rejects both dates that do not match that format and impossible calendar dates.

```go
const dateFormat = "2006-01-02"
startDate, err := time.Parse(dateFormat, input.StartDate)
if err != nil {
    c.JSON(http.StatusBadRequest, gin.H{"error": "start_date must be a valid date in YYYY-MM-DD format"})
    return
}
```

The handler applies the same parsing check to `end_date`, with an error message naming that field.

**Date order:** After both dates parse successfully, the handler rejects a start date later than the end date. A request for a single day is allowed because equal start and end dates are not considered an invalid range.

```go
if startDate.After(endDate) {
    c.JSON(http.StatusBadRequest, gin.H{"error": "start_date must be on or before end_date"})
    return
}
```

The request is only assigned an ID and appended to the slice after all these validation steps succeed.

## 9. Error Handling and HTTP Status Codes

| Status code | Meaning in this API |
|---|---|
| **200 OK** | A GET request succeeded. An empty collection/filter result is still a successful response and is returned as `[]`. |
| **201 Created** | A leave request was successfully created and stored. |
| **400 Bad Request** | The POST body is malformed or missing required fields, a leave type is unsupported, a date is invalid, the date range is reversed, or a status filter is unsupported. The response includes an `error` message. |
| **404 Not Found** | `GET /leave-requests/:id` could not find a request with the supplied ID. |
| **500 Internal Server Error** | The server could not generate an ID because secure random data could not be read. |

## 10. API Testing with Postman

Start the server with `go run .`, then create requests in Postman using `http://localhost:8080`. For POST, select **Body → raw → JSON** and set `Content-Type: application/json`. Create a request before testing the GET operations, and use the returned ID for the individual-request lookup.

The project currently contains no Postman screenshots. The image links below are placeholders only; add your own screenshots at these paths if you want the images to display in the README.

### 10.1 Successful API Testing

#### POST – Submit a new leave request

Send the sample POST JSON from Section 6.

- **Expected response:** `201 Created`, with the stored request, generated ID, and `Pending` status.

<img width="1600" height="847" alt="image" src="https://github.com/user-attachments/assets/424af186-542a-4f8c-a043-443d6d3e705e" />


#### GET – Retrieve all leave requests

Send `GET http://localhost:8080/leave-requests` after creating one or more requests.

- **Expected response:** `200 OK`, with a JSON array of records.

<img width="1600" height="851" alt="image" src="https://github.com/user-attachments/assets/240133ce-1ba6-472c-bb80-8aa1042cd512" />


#### GET – Retrieve a specific leave request

Send `GET http://localhost:8080/leave-requests/{id}`, replacing `{id}` with an ID returned by POST.

- **Expected response:** `200 OK`, with the matching request.

<img width="1600" height="844" alt="image" src="https://github.com/user-attachments/assets/f666f4bd-725d-4e5f-b6b9-c33ff97c3a45" />


#### GET – Filter by Pending status

Send `GET http://localhost:8080/leave-requests/status/Pending`.

- **Expected response:** `200 OK`, with a JSON array containing matching requests or `[]` if none match.

<img width="1600" height="852" alt="image" src="https://github.com/user-attachments/assets/02e104a0-a861-4535-80ac-431c74911877" />


### 10.2 Validation Testing

The following validation scenarios and expected responses are documented for Postman assessment evidence. No screenshots were present in the project when inspected, so each image remains a placeholder.

#### Test A – Invalid Leave Type

- **Input:** Set `leave_type` to `Casual` in an otherwise valid POST body.
- **Expected response:** `400 Bad Request`.
- **Reason:** The handler allows only `Annual`, `Sick`, or `Personal` and rejects unsupported values.

![Test A - Invalid Leave Type](<img width="1600" height="847" alt="image" src="https://github.com/user-attachments/assets/5c2cede6-cd1a-4e86-abec-95e2761f70af" />
)

#### Test B – Missing Employee Name

- **Input:** Omit `employee_name` from the POST JSON body.
- **Expected response:** `400 Bad Request`.
- **Reason:** The `binding:"required"` tag on `EmployeeName` makes Gin's binding validation reject the request.

![Test B - Missing Employee Name](<img width="1600" height="852" alt="image" src="https://github.com/user-attachments/assets/a8787655-287d-4816-bd1c-2e9d9491eae1" />
)

#### Test C – Invalid Date Format

- **Input:** Use `10-12-2026` for `start_date` instead of `YYYY-MM-DD`.
- **Expected response:** `400 Bad Request`.
- **Reason:** The handler parses dates with the `2006-01-02` layout, so a different format is rejected.

![Test C - Invalid Date Format]<img width="1600" height="855" alt="image" src="https://github.com/user-attachments/assets/7c2a2443-e12c-4c3a-a298-68a8fddf04f1" />
)

#### Test D – Start Date After End Date

- **Input:** Set `start_date` to `2026-12-15` and `end_date` to `2026-12-10`.
- **Expected response:** `400 Bad Request`.
- **Reason:** The handler rejects a start date later than the end date.

![Test D - Invalid Date Range](<img width="1600" height="854" alt="image" src="https://github.com/user-attachments/assets/41b2b7fb-1d7b-4d17-ae87-18778a0a7bfd" />
)

#### Test E – Invalid JSON

- **Input:** Send a malformed JSON request body, for example `{ "employee_name": "Aarav"` with the closing brace omitted.
- **Expected response:** `400 Bad Request`.
- **Reason:** `ShouldBindJSON()` returns an error when it cannot decode the request body, and the handler sends a JSON error response.

![Test E - Invalid JSON](<img width="1600" height="848" alt="image" src="https://github.com/user-attachments/assets/dca450af-1da5-4589-9569-e14bbd3ff167" />
)

## 11. Limitations

- Requests are stored only in application memory.
- Data is not persistent and is cleared when the application stops or restarts.
- Database integration is not included in this assessment.
- The only request status currently implemented is `Pending`; approval and rejection operations are not included.

## 12. Conclusion

This assessment project demonstrates Gin routing for POST and GET methods, request binding with `ShouldBindJSON()`, required-field struct tag validation, custom leave type and date validation, HTTP status codes, UUID-style ID generation with Go's standard library, in-memory slice storage, and JSON error handling. It provides a compact foundation for learning how a REST API receives, validates, stores, and returns data.
