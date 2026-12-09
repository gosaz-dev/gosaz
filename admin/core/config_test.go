package core

import (
	"reflect"
	"testing"
)

func TestModelConfigDoesNotPinDashboardWidgets(t *testing.T) {
	if _, ok := reflect.TypeOf(Config[struct{}]{}).FieldByName("Widgets"); ok {
		t.Fatal("model config unexpectedly has dashboard widgets; update dashboard documentation")
	}
	if _, ok := reflect.TypeOf(DashboardConfig{}).FieldByName("Layout"); !ok {
		t.Fatal("dashboard config must expose its independent layout")
	}
}

func TestConfig_ListDisplay(t *testing.T) {
	tests := []struct {
		name        string
		listDisplay []FieldOf[struct{}]
	}{
		{
			name:        "empty list display",
			listDisplay: []FieldOf[struct{}]{},
		},
		{
			name:        "single field",
			listDisplay: []FieldOf[struct{}]{Computed[struct{}]("name")},
		},
		{
			name:        "multiple fields",
			listDisplay: []FieldOf[struct{}]{Computed[struct{}]("name"), Computed[struct{}]("email"), Computed[struct{}]("created_at")},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			config := Config[struct{}]{
				ListDisplay: tt.listDisplay,
			}
			if len(config.ListDisplay) != len(tt.listDisplay) {
				t.Errorf("Config.ListDisplay length = %d, want %d", len(config.ListDisplay), len(tt.listDisplay))
			}
		})
	}
}

func TestConfig_SearchFields(t *testing.T) {
	searchFields := []FieldOf[struct{}]{Name[struct{}]("name"), Name[struct{}]("email")}
	config := Config[struct{}]{
		SearchFields: searchFields,
	}
	if len(config.SearchFields) != 2 {
		t.Errorf("Config.SearchFields length = %d, want 2", len(config.SearchFields))
	}
}

func TestConfig_Ordering(t *testing.T) {
	ordering := []FieldOf[struct{}]{Desc[struct{}](Name[struct{}]("created_at")), Name[struct{}]("name")}
	config := Config[struct{}]{
		Ordering: ordering,
	}
	if len(config.Ordering) != 2 {
		t.Errorf("Config.Ordering length = %d, want 2", len(config.Ordering))
	}
}

func TestConfig_ListPerPage(t *testing.T) {
	tests := []struct {
		name    string
		perPage int
	}{
		{"default", 0},
		{"custom 25", 25},
		{"custom 100", 100},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			config := Config[struct{}]{
				ListPerPage: tt.perPage,
			}
			if config.ListPerPage != tt.perPage {
				t.Errorf("Config.ListPerPage = %d, want %d", config.ListPerPage, tt.perPage)
			}
		})
	}
}

func TestConfig_PageType(t *testing.T) {
	tests := []struct {
		name     string
		pageType string
	}{
		{"default", ""},
		{"list", "list"},
		{"form", "form"},
		{"list-form", "list-form"},
		{"detail", "detail"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			config := Config[struct{}]{
				PageType: tt.pageType,
			}
			if config.PageType != tt.pageType {
				t.Errorf("Config.PageType = %q, want %q", config.PageType, tt.pageType)
			}
		})
	}
}

func TestConfig_VerboseName(t *testing.T) {
	config := Config[struct{}]{
		VerboseName:       "User",
		VerboseNamePlural: "Users",
		Description:       "User account management",
	}
	if config.VerboseName != "User" {
		t.Errorf("Config.VerboseName = %q, want %q", config.VerboseName, "User")
	}
	if config.VerboseNamePlural != "Users" {
		t.Errorf("Config.VerboseNamePlural = %q, want %q", config.VerboseNamePlural, "Users")
	}
	if config.Description != "User account management" {
		t.Errorf("Config.Description = %q, want %q", config.Description, "User account management")
	}
}

func TestConfig_Fields(t *testing.T) {
	fields := []FieldOf[struct{}]{Name[struct{}]("username"), Name[struct{}]("email"), Name[struct{}]("first_name"), Name[struct{}]("last_name")}
	config := Config[struct{}]{
		Fields: fields,
	}
	if len(config.Fields) != 4 {
		t.Errorf("Config.Fields length = %d, want 4", len(config.Fields))
	}
}

func TestConfig_Exclude(t *testing.T) {
	exclude := []FieldOf[struct{}]{Name[struct{}]("password"), Name[struct{}]("salt")}
	config := Config[struct{}]{
		Exclude: exclude,
	}
	if len(config.Exclude) != 2 {
		t.Errorf("Config.Exclude length = %d, want 2", len(config.Exclude))
	}
}

func TestConfig_ReadOnlyFields(t *testing.T) {
	readOnly := []FieldOf[struct{}]{Name[struct{}]("created_at"), Name[struct{}]("updated_at")}
	config := Config[struct{}]{
		ReadOnlyFields: readOnly,
	}
	if len(config.ReadOnlyFields) != 2 {
		t.Errorf("Config.ReadOnlyFields length = %d, want 2", len(config.ReadOnlyFields))
	}
}

func TestConfig_Fieldsets(t *testing.T) {
	fieldsets := []Fieldset[struct{}]{
		{Name: "Personal Info", Fields: []FieldOf[struct{}]{Name[struct{}]("first_name"), Name[struct{}]("last_name"), Name[struct{}]("email")}},
		{Name: "Permissions", Fields: []FieldOf[struct{}]{Name[struct{}]("is_active"), Name[struct{}]("is_staff")}},
	}
	config := Config[struct{}]{
		Fieldsets: fieldsets,
	}
	if len(config.Fieldsets) != 2 {
		t.Errorf("Config.Fieldsets length = %d, want 2", len(config.Fieldsets))
	}
}

func TestConfig_Actions(t *testing.T) {
	actions := []Action[struct{}]{
		{Name: "activate", Label: "Activate"},
		{Name: "deactivate", Label: "Deactivate"},
	}
	config := Config[struct{}]{
		Actions: actions,
	}
	if len(config.Actions) != 2 {
		t.Errorf("Config.Actions length = %d, want 2", len(config.Actions))
	}
}

func TestConfig_Filters(t *testing.T) {
	filters := []Filter[struct{}]{
		{Name: "status", Type: "choice"},
		{Name: "created", Type: "date_range"},
	}
	config := Config[struct{}]{
		Filters: filters,
	}
	if len(config.Filters) != 2 {
		t.Errorf("Config.Filters length = %d, want 2", len(config.Filters))
	}
}

func TestConfig_Icon(t *testing.T) {
	config := Config[struct{}]{
		Icon: "user",
	}
	if config.Icon != "user" {
		t.Errorf("Config.Icon = %q, want %q", config.Icon, "user")
	}
}

func TestConfig_UIOverrides(t *testing.T) {
	overrides := map[string]string{
		"list.actions": "CustomActions",
		"form.footer":  "CustomFooter",
	}
	config := Config[struct{}]{
		UIOverrides: overrides,
	}
	if len(config.UIOverrides) != 2 {
		t.Errorf("Config.UIOverrides length = %d, want 2", len(config.UIOverrides))
	}
}

func TestConfig_ListSelectRelated(t *testing.T) {
	related := []FieldOf[struct{}]{Name[struct{}]("author"), Name[struct{}]("category")}
	config := Config[struct{}]{
		ListSelectRelated: related,
	}
	if len(config.ListSelectRelated) != 2 {
		t.Errorf("Config.ListSelectRelated length = %d, want 2", len(config.ListSelectRelated))
	}
}

func TestConfig_ListPrefetchRelated(t *testing.T) {
	prefetch := []FieldOf[struct{}]{Name[struct{}]("tags"), Name[struct{}]("comments")}
	config := Config[struct{}]{
		ListPrefetchRelated: prefetch,
	}
	if len(config.ListPrefetchRelated) != 2 {
		t.Errorf("Config.ListPrefetchRelated length = %d, want 2", len(config.ListPrefetchRelated))
	}
}

func TestConfig_ListMaxShowAll(t *testing.T) {
	config := Config[struct{}]{
		ListMaxShowAll: 200,
	}
	if config.ListMaxShowAll != 200 {
		t.Errorf("Config.ListMaxShowAll = %d, want 200", config.ListMaxShowAll)
	}
}

func TestConfig_SortableBy(t *testing.T) {
	sortable := []FieldOf[struct{}]{Name[struct{}]("name"), Name[struct{}]("created_at")}
	config := Config[struct{}]{
		SortableBy: sortable,
	}
	if len(config.SortableBy) != 2 {
		t.Errorf("Config.SortableBy length = %d, want 2", len(config.SortableBy))
	}
}

func TestConfig_ListDisplayLinks(t *testing.T) {
	links := []FieldOf[struct{}]{Name[struct{}]("name")}
	config := Config[struct{}]{
		ListDisplayLinks: links,
	}
	if len(config.ListDisplayLinks) != 1 {
		t.Errorf("Config.ListDisplayLinks length = %d, want 1", len(config.ListDisplayLinks))
	}
}

func TestConfig_ListFilter(t *testing.T) {
	filters := []FieldOf[struct{}]{Name[struct{}]("status"), Name[struct{}]("category")}
	config := Config[struct{}]{
		ListFilter: filters,
	}
	if len(config.ListFilter) != 2 {
		t.Errorf("Config.ListFilter length = %d, want 2", len(config.ListFilter))
	}
}

func TestConfig_RawIDFields(t *testing.T) {
	fields := []FieldOf[struct{}]{Name[struct{}]("author"), Name[struct{}]("category")}
	config := Config[struct{}]{
		RawIDFields: fields,
	}
	if len(config.RawIDFields) != 2 {
		t.Errorf("Config.RawIDFields length = %d, want 2", len(config.RawIDFields))
	}
}

func TestConfig_AutocompleteFields(t *testing.T) {
	fields := []FieldOf[struct{}]{Name[struct{}]("author"), Name[struct{}]("tags")}
	config := Config[struct{}]{
		AutocompleteFields: fields,
	}
	if len(config.AutocompleteFields) != 2 {
		t.Errorf("Config.AutocompleteFields length = %d, want 2", len(config.AutocompleteFields))
	}
}

func TestConfig_InlineRelations(t *testing.T) {
	relations := map[string]InlineRelationConfig{
		"items": {Type: "one_to_many", Label: "Items"},
	}
	config := Config[struct{}]{
		InlineRelations: relations,
	}
	if len(config.InlineRelations) != 1 {
		t.Errorf("Config.InlineRelations length = %d, want 1", len(config.InlineRelations))
	}
}
