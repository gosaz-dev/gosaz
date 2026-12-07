package support

import "github.com/gosaz-dev/gosaz/registry"

// Init initializes the support module
func Init() {
	// Register models with schema registry
	registry.RegisterModel(SupportTicket{})
	registry.RegisterModel(SupportMessage{})
	registry.RegisterModel(ReturnRequest{})
	registry.RegisterModel(LiveChatSession{})
	registry.RegisterModel(FAQ{})
	registry.RegisterModel(Attachment{})
	registry.RegisterModel(ReturnItem{})
	registry.RegisterModel(StatusChange{})
	registry.RegisterModel(ChatMessage{})
}
