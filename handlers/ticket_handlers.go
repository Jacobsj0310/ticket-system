package handlers

import (
	"encoding/json"
	"errors"
	"net/http"
	"time"

	"ticket-system/middleware"
	"ticket-system/models"
	"ticket-system/repository"
	"ticket-system/utils"

	"github.com/go-chi/chi/v5"
)

// CreateTicketHandler creates a ticket for the authenticated user.
func CreateTicketHandler(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.GetUserID(r.Context())
	if !ok {
		utils.WriteError(w, http.StatusUnauthorized, "Unauthorized")
		return
	}

	var req models.CreateTicketRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		utils.WriteError(w, http.StatusBadRequest, "Invalid request payload")
		return
	}

	if req.Title == "" {
		utils.WriteError(w, http.StatusBadRequest, "Title is required")
		return
	}

	id, err := generateID()
	if err != nil {
		utils.WriteError(w, http.StatusInternalServerError, "Failed to generate ID")
		return
	}

	ticket := &models.Ticket{
		ID:          id,
		Title:       req.Title,
		Description: req.Description,
		Status:      models.StatusOpen,
		OwnerID:     userID,
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
	}

	err = repository.CreateTicket(r.Context(), ticket)
	if err != nil {
		utils.WriteError(w, http.StatusInternalServerError, "Failed to create ticket")
		return
	}

	utils.WriteJSON(w, http.StatusCreated, ticket)
}

// ListTicketsHandler lists all tickets for the authenticated user.
func ListTicketsHandler(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.GetUserID(r.Context())
	if !ok {
		utils.WriteError(w, http.StatusUnauthorized, "Unauthorized")
		return
	}

	tickets, err := repository.ListTicketsByUserID(r.Context(), userID)
	if err != nil {
		utils.WriteError(w, http.StatusInternalServerError, "Failed to list tickets")
		return
	}

	utils.WriteJSON(w, http.StatusOK, tickets)
}

// GetTicketHandler retrieves a specific ticket by ID for the authenticated user.
func GetTicketHandler(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.GetUserID(r.Context())
	if !ok {
		utils.WriteError(w, http.StatusUnauthorized, "Unauthorized")
		return
	}

	ticketID := chi.URLParam(r, "id")
	if ticketID == "" {
		utils.WriteError(w, http.StatusBadRequest, "Ticket ID is required")
		return
	}

	ticket, err := repository.GetTicketByID(r.Context(), ticketID)
	if err != nil {
		if errors.Is(err, repository.ErrTicketNotFound) {
			utils.WriteError(w, http.StatusNotFound, "Ticket not found")
			return
		}
		utils.WriteError(w, http.StatusInternalServerError, "Database error")
		return
	}

	// Ownership check
	if ticket.OwnerID != userID {
		utils.WriteError(w, http.StatusForbidden, "You do not have permission to view this ticket")
		return
	}

	utils.WriteJSON(w, http.StatusOK, ticket)
}

// UpdateTicketStatusHandler handles patching the ticket's status.
func UpdateTicketStatusHandler(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.GetUserID(r.Context())
	if !ok {
		utils.WriteError(w, http.StatusUnauthorized, "Unauthorized")
		return
	}

	ticketID := chi.URLParam(r, "id")
	if ticketID == "" {
		utils.WriteError(w, http.StatusBadRequest, "Ticket ID is required")
		return
	}

	var req models.UpdateStatusRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		utils.WriteError(w, http.StatusBadRequest, "Invalid request payload")
		return
	}

	// Validate status values
	targetStatus := req.Status
	if targetStatus != models.StatusOpen && targetStatus != models.StatusInProgress && targetStatus != models.StatusClosed {
		utils.WriteError(w, http.StatusBadRequest, "Invalid ticket status value")
		return
	}

	// Fetch existing ticket
	ticket, err := repository.GetTicketByID(r.Context(), ticketID)
	if err != nil {
		if errors.Is(err, repository.ErrTicketNotFound) {
			utils.WriteError(w, http.StatusNotFound, "Ticket not found")
			return
		}
		utils.WriteError(w, http.StatusInternalServerError, "Database error")
		return
	}

	// Ownership check
	if ticket.OwnerID != userID {
		utils.WriteError(w, http.StatusForbidden, "You do not have permission to update this ticket")
		return
	}

	// Check if status remains unchanged
	if ticket.Status == targetStatus {
		utils.WriteJSON(w, http.StatusOK, ticket)
		return
	}

	// Validate status transition flow
	// Flow: open -> in_progress -> closed
	// closed cannot move back to open or in_progress.
	// in_progress cannot move back to open.
	var isValidTransition bool
	switch ticket.Status {
	case models.StatusOpen:
		// open can transition to in_progress or closed
		isValidTransition = (targetStatus == models.StatusInProgress || targetStatus == models.StatusClosed)
	case models.StatusInProgress:
		// in_progress can transition to closed
		isValidTransition = (targetStatus == models.StatusClosed)
	case models.StatusClosed:
		// closed cannot transition to anything (reopening disallowed)
		isValidTransition = false
	}

	if !isValidTransition {
		utils.WriteError(w, http.StatusBadRequest, "Invalid status transition flow")
		return
	}

	// Update status in db
	err = repository.UpdateTicketStatus(r.Context(), ticketID, targetStatus)
	if err != nil {
		utils.WriteError(w, http.StatusInternalServerError, "Failed to update ticket status")
		return
	}

	// Fetch updated ticket to return
	updatedTicket, err := repository.GetTicketByID(r.Context(), ticketID)
	if err != nil {
		utils.WriteError(w, http.StatusInternalServerError, "Failed to fetch updated ticket details")
		return
	}

	utils.WriteJSON(w, http.StatusOK, updatedTicket)
}
