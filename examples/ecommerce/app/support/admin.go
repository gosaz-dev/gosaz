package support

import (
	"context"

	"github.com/gosaz-dev/gosaz/admin"
)

// RegisterAdmin registers all support models with the admin interface
func RegisterAdmin(ctx context.Context) error {
	// SupportTicket Admin
	_, err := admin.Register(&admin.Config[SupportTicket]{
		ListDisplay: []admin.Field[SupportTicket]{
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
		SearchFields: []admin.Field[SupportTicket]{
			SupportTicketFields.TicketNumber,
			SupportTicketFields.Subject,
			SupportTicketFields.Description,
		},
		ListFilter: []admin.Field[SupportTicket]{
			SupportTicketFields.Status,
			SupportTicketFields.Priority,
			SupportTicketFields.Category,
			SupportTicketFields.OrderId,
		},
		Ordering: []admin.Field[SupportTicket]{
			SupportTicketFields.CreatedAt,
		},
		ListPerPage: 50,
	})
	if err != nil {
		return err
	}

	// SupportMessage Admin
	_, err = admin.Register(&admin.Config[SupportMessage]{
		ListDisplay: []admin.Field[SupportMessage]{
			SupportMessageFields.Id,
			SupportMessageFields.TicketId,
			SupportMessageFields.SenderType,
			SupportMessageFields.SenderId,
			SupportMessageFields.IsInternal,
			SupportMessageFields.CreatedAt,
		},
		SearchFields: []admin.Field[SupportMessage]{
			SupportMessageFields.Message,
			SupportMessageFields.SenderId,
		},
		ListFilter: []admin.Field[SupportMessage]{
			SupportMessageFields.SenderType,
			SupportMessageFields.IsInternal,
		},
		Ordering: []admin.Field[SupportMessage]{
			SupportMessageFields.CreatedAt,
		},
		ListPerPage: 100,
	})
	if err != nil {
		return err
	}

	// ReturnRequest Admin
	_, err = admin.Register(&admin.Config[ReturnRequest]{
		ListDisplay: []admin.Field[ReturnRequest]{
			ReturnRequestFields.Id,
			ReturnRequestFields.ReturnNumber,
			ReturnRequestFields.OrderId,
			ReturnRequestFields.CustomerId,
			ReturnRequestFields.Reason,
			ReturnRequestFields.Status,
			ReturnRequestFields.RefundAmount,
			ReturnRequestFields.CreatedAt,
		},
		SearchFields: []admin.Field[ReturnRequest]{
			ReturnRequestFields.ReturnNumber,
			ReturnRequestFields.OrderId,
			ReturnRequestFields.CustomerId,
		},
		ListFilter: []admin.Field[ReturnRequest]{
			ReturnRequestFields.Status,
			ReturnRequestFields.Reason,
			ReturnRequestFields.RefundMethod,
		},
		Ordering: []admin.Field[ReturnRequest]{
			ReturnRequestFields.CreatedAt,
		},
		ListPerPage: 50,
	})
	if err != nil {
		return err
	}

	// LiveChatSession Admin
	_, err = admin.Register(&admin.Config[LiveChatSession]{
		ListDisplay: []admin.Field[LiveChatSession]{
			LiveChatSessionFields.Id,
			LiveChatSessionFields.SessionId,
			LiveChatSessionFields.CustomerId,
			LiveChatSessionFields.AgentId,
			LiveChatSessionFields.Status,
			LiveChatSessionFields.Duration,
			LiveChatSessionFields.Rating,
			LiveChatSessionFields.StartedAt,
		},
		SearchFields: []admin.Field[LiveChatSession]{
			LiveChatSessionFields.SessionId,
			LiveChatSessionFields.CustomerId,
			LiveChatSessionFields.AgentId,
		},
		ListFilter: []admin.Field[LiveChatSession]{
			LiveChatSessionFields.Status,
			LiveChatSessionFields.Rating,
		},
		Ordering: []admin.Field[LiveChatSession]{
			LiveChatSessionFields.StartedAt,
		},
		ListPerPage: 50,
	})
	if err != nil {
		return err
	}

	// FAQ Admin
	_, err = admin.Register(&admin.Config[FAQ]{
		ListDisplay: []admin.Field[FAQ]{
			FAQFields.Id,
			FAQFields.Question,
			FAQFields.Category,
			FAQFields.IsPublic,
			FAQFields.ViewCount,
			FAQFields.HelpfulYes,
			FAQFields.HelpfulNo,
			FAQFields.SortOrder,
		},
		SearchFields: []admin.Field[FAQ]{
			FAQFields.Question,
			FAQFields.Answer,
			FAQFields.Tags,
		},
		ListFilter: []admin.Field[FAQ]{
			FAQFields.IsPublic,
			FAQFields.Category,
		},
		Ordering: []admin.Field[FAQ]{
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
