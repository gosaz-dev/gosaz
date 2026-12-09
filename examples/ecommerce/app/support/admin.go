package support

import (
	"context"

	"github.com/gosaz-dev/gosaz/admin"
)

// RegisterAdmin registers all support models with the admin interface
func RegisterAdmin(ctx context.Context) error {
	// SupportTicket Admin
	_, err := admin.Register(&admin.Config[SupportTicket]{
		ListDisplay: []admin.FieldOf[SupportTicket]{
			SupportTicketFields.Id,
			SupportTicketFields.TicketNumber,
			SupportTicketFields.CustomerId,
			SupportTicketFields.Subject,
			SupportTicketFields.Status,
			SupportTicketFields.Priority,
			SupportTicketFields.Category,
			SupportTicketFields.AssignedTo,
			SupportTicketFields.CreatedAt,
		},
		SearchFields: []admin.FieldOf[SupportTicket]{
			SupportTicketFields.TicketNumber,
			SupportTicketFields.Subject,
			SupportTicketFields.Description,
		},
		ListFilter: []admin.FieldOf[SupportTicket]{
			SupportTicketFields.Status,
			SupportTicketFields.Priority,
			SupportTicketFields.Category,
			SupportTicketFields.OrderId,
		},
		Ordering: []admin.FieldOf[SupportTicket]{
			SupportTicketFields.CreatedAt,
		},
		ListPerPage: 50,
	})
	if err != nil {
		return err
	}

	// SupportMessage Admin
	_, err = admin.Register(&admin.Config[SupportMessage]{
		ListDisplay: []admin.FieldOf[SupportMessage]{
			SupportMessageFields.Id,
			SupportMessageFields.TicketId,
			SupportMessageFields.SenderType,
			SupportMessageFields.SenderId,
			SupportMessageFields.IsInternal,
			SupportMessageFields.CreatedAt,
		},
		SearchFields: []admin.FieldOf[SupportMessage]{
			SupportMessageFields.Message,
			SupportMessageFields.SenderId,
		},
		ListFilter: []admin.FieldOf[SupportMessage]{
			SupportMessageFields.SenderType,
			SupportMessageFields.IsInternal,
		},
		Ordering: []admin.FieldOf[SupportMessage]{
			SupportMessageFields.CreatedAt,
		},
		ListPerPage: 100,
	})
	if err != nil {
		return err
	}

	// ReturnRequest Admin
	_, err = admin.Register(&admin.Config[ReturnRequest]{
		ListDisplay: []admin.FieldOf[ReturnRequest]{
			ReturnRequestFields.Id,
			ReturnRequestFields.ReturnNumber,
			ReturnRequestFields.OrderId,
			ReturnRequestFields.CustomerId,
			ReturnRequestFields.Reason,
			ReturnRequestFields.Status,
			ReturnRequestFields.RefundAmount,
			ReturnRequestFields.CreatedAt,
		},
		SearchFields: []admin.FieldOf[ReturnRequest]{
			ReturnRequestFields.ReturnNumber,
			ReturnRequestFields.OrderId,
			ReturnRequestFields.CustomerId,
		},
		ListFilter: []admin.FieldOf[ReturnRequest]{
			ReturnRequestFields.Status,
			ReturnRequestFields.Reason,
			ReturnRequestFields.RefundMethod,
		},
		Ordering: []admin.FieldOf[ReturnRequest]{
			ReturnRequestFields.CreatedAt,
		},
		ListPerPage: 50,
	})
	if err != nil {
		return err
	}

	// LiveChatSession Admin
	_, err = admin.Register(&admin.Config[LiveChatSession]{
		ListDisplay: []admin.FieldOf[LiveChatSession]{
			LiveChatSessionFields.Id,
			LiveChatSessionFields.SessionId,
			LiveChatSessionFields.CustomerId,
			LiveChatSessionFields.AgentId,
			LiveChatSessionFields.Status,
			LiveChatSessionFields.Duration,
			LiveChatSessionFields.Rating,
			LiveChatSessionFields.StartedAt,
		},
		SearchFields: []admin.FieldOf[LiveChatSession]{
			LiveChatSessionFields.SessionId,
			LiveChatSessionFields.CustomerId,
			LiveChatSessionFields.AgentId,
		},
		ListFilter: []admin.FieldOf[LiveChatSession]{
			LiveChatSessionFields.Status,
			LiveChatSessionFields.Rating,
		},
		Ordering: []admin.FieldOf[LiveChatSession]{
			LiveChatSessionFields.StartedAt,
		},
		ListPerPage: 50,
	})
	if err != nil {
		return err
	}

	// FAQ Admin
	_, err = admin.Register(&admin.Config[FAQ]{
		ListDisplay: []admin.FieldOf[FAQ]{
			FAQFields.Id,
			FAQFields.Question,
			FAQFields.Category,
			FAQFields.IsPublic,
			FAQFields.ViewCount,
			FAQFields.HelpfulYes,
			FAQFields.HelpfulNo,
			FAQFields.SortOrder,
		},
		SearchFields: []admin.FieldOf[FAQ]{
			FAQFields.Question,
			FAQFields.Answer,
			FAQFields.Tags,
		},
		ListFilter: []admin.FieldOf[FAQ]{
			FAQFields.IsPublic,
			FAQFields.Category,
		},
		Ordering: []admin.FieldOf[FAQ]{
			FAQFields.SortOrder,
			FAQFields.ViewCount,
		},
		ListPerPage: 50,
	})
	if err != nil {
		return err
	}

	return nil
}
