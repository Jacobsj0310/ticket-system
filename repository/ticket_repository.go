package repository

import (
	"context"
	"database/sql"
	"errors"
	"time"
	"ticket-system/models"
)

var ErrTicketNotFound = errors.New("ticket not found")

// CreateTicket inserts a new ticket record.
func CreateTicket(ctx context.Context, ticket *models.Ticket) error {
	query := `INSERT INTO tickets (id, title, description, status, owner_id, created_at, updated_at) VALUES (?, ?, ?, ?, ?, ?, ?)`
	_, err := DB.ExecContext(ctx, query, ticket.ID, ticket.Title, ticket.Description, string(ticket.Status), ticket.OwnerID, ticket.CreatedAt, ticket.UpdatedAt)
	return err
}

// GetTicketByID retrieves a ticket by its primary key ID.
func GetTicketByID(ctx context.Context, id string) (*models.Ticket, error) {
	query := `SELECT id, title, description, status, owner_id, created_at, updated_at FROM tickets WHERE id = ?`
	row := DB.QueryRowContext(ctx, query, id)

	var ticket models.Ticket
	var statusStr string
	err := row.Scan(&ticket.ID, &ticket.Title, &ticket.Description, &statusStr, &ticket.OwnerID, &ticket.CreatedAt, &ticket.UpdatedAt)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrTicketNotFound
		}
		return nil, err
	}
	ticket.Status = models.TicketStatus(statusStr)
	return &ticket, nil
}

// ListTicketsByUserID retrieves all tickets matching a specific owner ID.
func ListTicketsByUserID(ctx context.Context, userID string) ([]*models.Ticket, error) {
	query := `SELECT id, title, description, status, owner_id, created_at, updated_at FROM tickets WHERE owner_id = ? ORDER BY created_at DESC`
	rows, err := DB.QueryContext(ctx, query, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	tickets := make([]*models.Ticket, 0)
	for rows.Next() {
		var ticket models.Ticket
		var statusStr string
		err := rows.Scan(&ticket.ID, &ticket.Title, &ticket.Description, &statusStr, &ticket.OwnerID, &ticket.CreatedAt, &ticket.UpdatedAt)
		if err != nil {
			return nil, err
		}
		ticket.Status = models.TicketStatus(statusStr)
		tickets = append(tickets, &ticket)
	}
	if err = rows.Err(); err != nil {
		return nil, err
	}

	return tickets, nil
}

// UpdateTicketStatus updates the status and modification timestamp of a ticket.
func UpdateTicketStatus(ctx context.Context, id string, status models.TicketStatus) error {
	query := `UPDATE tickets SET status = ?, updated_at = ? WHERE id = ?`
	res, err := DB.ExecContext(ctx, query, string(status), time.Now(), id)
	if err != nil {
		return err
	}
	rowsAffected, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if rowsAffected == 0 {
		return ErrTicketNotFound
	}
	return nil
}
