package main

import (
	"crypto/rand"
	"fmt"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
)

// LeaveRequest describes one employee's request for time off.
type LeaveRequest struct {
	ID           string    `json:"id"`            // Unique identifier for this request.
	EmployeeName string    `json:"employee_name"` // Name of the employee requesting leave.
	EmployeeID   string    `json:"employee_id"`   // Identifier assigned to the employee.
	LeaveType    string    `json:"leave_type"`    // Category of leave requested.
	StartDate    time.Time `json:"start_date"`    // First day of the requested leave.
	EndDate      time.Time `json:"end_date"`      // Last day of the requested leave.
	Reason       string    `json:"reason"`        // Employee's explanation for the request.
	Status       string    `json:"status"`        // Current review status, initially Pending.
}

// CreateLeaveRequestInput contains only the fields a client may provide.
// ID and Status are assigned by the server and are intentionally omitted.
type CreateLeaveRequestInput struct {
	EmployeeName string `json:"employee_name" binding:"required"`
	EmployeeID   string `json:"employee_id" binding:"required"`
	LeaveType    string `json:"leave_type" binding:"required"`
	StartDate    string `json:"start_date" binding:"required"` // Must use YYYY-MM-DD.
	EndDate      string `json:"end_date" binding:"required"`   // Must use YYYY-MM-DD.
	Reason       string `json:"reason" binding:"required"`
}

// leaveRequests stores requests in memory while this program is running.
var leaveRequests []LeaveRequest

// newLeaveRequest creates a request with a unique ID and its initial Pending status.
func newLeaveRequest(employeeName, employeeID, leaveType string, startDate, endDate time.Time, reason string) (LeaveRequest, error) {
	id, err := generateLeaveRequestID()
	if err != nil {
		return LeaveRequest{}, err
	}

	request := LeaveRequest{
		ID:           id,
		EmployeeName: employeeName,
		EmployeeID:   employeeID,
		LeaveType:    leaveType,
		StartDate:    startDate,
		EndDate:      endDate,
		Reason:       reason,
		Status:       "Pending",
	}

	// Keep the new request in the in-memory store.
	leaveRequests = append(leaveRequests, request)
	return request, nil
}

// generateLeaveRequestID creates a UUID-style ID using cryptographic randomness
// from Go's standard library, so no external ID-generation dependency is needed.
func generateLeaveRequestID() (string, error) {
	var id [16]byte
	if _, err := rand.Read(id[:]); err != nil {
		return "", err
	}

	// Set the UUID version and variant bits for a standard version 4 UUID.
	id[6] = (id[6] & 0x0f) | 0x40
	id[8] = (id[8] & 0x3f) | 0x80

	return fmt.Sprintf("%x-%x-%x-%x-%x", id[0:4], id[4:6], id[6:8], id[8:10], id[10:16]), nil
}

// createLeaveRequestHandler binds, validates, creates, and stores one request.
func createLeaveRequestHandler(c *gin.Context) {
	var input CreateLeaveRequestInput

	// ShouldBindJSON reads JSON from the request body and checks required fields
	// using the binding tags on CreateLeaveRequestInput.
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid JSON or missing required fields: " + err.Error()})
		return
	}

	// Accept only the leave categories documented here for this assessment.
	switch input.LeaveType {
	case "Annual", "Sick", "Personal":
	default:
		c.JSON(http.StatusBadRequest, gin.H{"error": "leave_type must be Annual, Sick, or Personal"})
		return
	}

	// Parse both dates using one exact, documented date format. time.Parse also
	// rejects impossible calendar dates such as February 30.
	const dateFormat = "2006-01-02"
	startDate, err := time.Parse(dateFormat, input.StartDate)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "start_date must be a valid date in YYYY-MM-DD format"})
		return
	}
	endDate, err := time.Parse(dateFormat, input.EndDate)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "end_date must be a valid date in YYYY-MM-DD format"})
		return
	}
	if startDate.After(endDate) {
		c.JSON(http.StatusBadRequest, gin.H{"error": "start_date must be on or before end_date"})
		return
	}

	// The constructor assigns the server-generated ID and Pending status, then
	// appends the valid request to the in-memory slice.
	request, err := newLeaveRequest(input.EmployeeName, input.EmployeeID, input.LeaveType, startDate, endDate, input.Reason)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Could not generate a leave request ID"})
		return
	}

	c.JSON(http.StatusCreated, request)
}

// getLeaveRequestsHandler returns all requests currently stored in memory.
func getLeaveRequestsHandler(c *gin.Context) {
	// Use an empty slice when no requests exist so the JSON response is [] rather than null.
	requests := leaveRequests
	if requests == nil {
		requests = []LeaveRequest{}
	}

	c.JSON(http.StatusOK, requests)
}

// getLeaveRequestByIDHandler returns the request matching the URL ID.
func getLeaveRequestByIDHandler(c *gin.Context) {
	// Gin reads the value in the :id part of the route with Param("id").
	requestedID := c.Param("id")

	// Search each stored request until the IDs match.
	for _, request := range leaveRequests {
		if request.ID == requestedID {
			c.JSON(http.StatusOK, request)
			return
		}
	}

	c.JSON(http.StatusNotFound, gin.H{"error": "Leave request not found"})
}

// getLeaveRequestsByStatusHandler returns requests with the requested status.
func getLeaveRequestsByStatusHandler(c *gin.Context) {
	// Gin puts the value from the :status part of the URL in this parameter.
	requestedStatus := c.Param("status")

	// Pending is the only status currently created by the application.
	if requestedStatus != "Pending" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Unsupported status; supported status is Pending"})
		return
	}

	// Start with an empty slice so there is a JSON [] response if nothing matches.
	matchingRequests := []LeaveRequest{}
	for _, request := range leaveRequests {
		if request.Status == requestedStatus {
			matchingRequests = append(matchingRequests, request)
		}
	}

	c.JSON(http.StatusOK, matchingRequests)
}

func main() {
	// Create a Gin router without adding any middleware.
	router := gin.New()

	// Return a simple JSON status message at the root URL.
	router.GET("/", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"message": "Employee Leave Management API is running",
		})
	})
	router.POST("/leave-requests", createLeaveRequestHandler)
	router.GET("/leave-requests", getLeaveRequestsHandler)
	router.GET("/leave-requests/:id", getLeaveRequestByIDHandler)
	router.GET("/leave-requests/status/:status", getLeaveRequestsByStatusHandler)

	// Start the HTTP server on port 8080.
	if err := router.Run(":8080"); err != nil {
		panic(err)
	}
}
