package core

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"reflect"
	"time"

	"github.com/google/uuid"

	apierrors "github.com/gosaz-dev/gosaz/api/errors"
	"github.com/gosaz-dev/gosaz/audit"
	"github.com/gosaz-dev/gosaz/db"
	"github.com/gosaz-dev/gosaz/schema"
)

// History methods
func (a *Admin[T]) GetHistory(ctx context.Context, objectID string) ([]LogEntry, error) {
	if a.config.HistoryManager != nil {
		entries, err := a.config.HistoryManager.GetHistory(ctx, a.name, objectID)
		if err != nil {
			return nil, err
		}
		// Redact a copy: reading old history must not mutate the backend.
		visible := append([]LogEntry(nil), entries...)
		for i := range visible {
			visible[i].ChangeStats = a.visibleHistoryChanges(visible[i].ChangeStats)
		}
		return visible, nil
	}
	return []LogEntry{}, nil
}

func (a *Admin[T]) LogAction(ctx context.Context, user interface{}, objectID string, repr string, action ActionType, changes string) error {
	if a.config.HistoryManager != nil {
		entry := LogEntry{
			Timestamp:   time.Now(),
			ModelName:   a.name,
			ObjectID:    objectID,
			ObjectRepr:  repr,
			Action:      action,
			ChangeStats: a.visibleHistoryChanges(changes),
			UserID:      fmt.Sprintf("%v", a.resolveUserID(user)),
			UserName:    a.resolveUserName(user),
		}

		return a.config.HistoryManager.LogAction(ctx, entry)
	}
	return nil
}

func (a *Admin[T]) writeHistory(ctx context.Context, user interface{}, objectID string, repr string, action ActionType, changes string) error {
	return a.writeHistoryWithTx(ctx, nil, user, objectID, repr, action, changes)
}

func (a *Admin[T]) writeHistoryWithTx(ctx context.Context, tx *db.Tx, user interface{}, objectID string, repr string, action ActionType, changes string) error {
	if a.config.HistoryManager == nil {
		return nil
	}
	entry := LogEntry{Timestamp: time.Now(), ModelName: a.name, ObjectID: objectID, ObjectRepr: repr,
		Action: action, ChangeStats: a.visibleHistoryChanges(changes), UserID: fmt.Sprintf("%v", a.resolveUserID(user)), UserName: a.resolveUserName(user)}
	var err error
	if manager, ok := a.config.HistoryManager.(TransactionalHistoryManager); ok && tx != nil {
		if a.config.AuditPolicy == audit.FailOpen {
			var savepointErr error
			err, savepointErr = writeHistoryInSavepoint(ctx, tx, manager, entry)
			if savepointErr != nil {
				return errors.Join(err, savepointErr)
			}
		} else {
			err = manager.LogActionWithTx(ctx, tx, entry)
		}
	} else {
		err = a.config.HistoryManager.LogAction(ctx, entry)
	}
	correlationID := apierrors.GetRequestIDFromContext(ctx)
	if correlationID == "" {
		correlationID = "admin-" + uuid.NewString()
	}
	return audit.HandleError(ctx, err, correlationID, a.config.AuditPolicy, audit.Options{Logger: a.config.AuditLogger, Counter: a.config.AuditFailures})
}

func writeHistoryInSavepoint(ctx context.Context, tx *db.Tx, manager TransactionalHistoryManager, entry LogEntry) (writeErr, savepointErr error) {
	sp, err := tx.CreateSavepoint("gosaz_admin_history")
	if err != nil {
		return nil, fmt.Errorf("create admin history savepoint: %w", err)
	}
	writeErr = manager.LogActionWithTx(ctx, tx, entry)
	if writeErr != nil {
		// PostgreSQL rejects subsequent commands until the failed statement is rolled back.
		if err := sp.RollbackToSavepoint(); err != nil {
			return writeErr, fmt.Errorf("roll back admin history savepoint: %w", err)
		}
	}
	if err := sp.ReleaseSavepoint(); err != nil {
		return writeErr, fmt.Errorf("release admin history savepoint: %w", err)
	}
	return writeErr, nil
}

func (a *Admin[T]) resolveUserName(user interface{}) string {
	if user == nil {
		return ""
	}
	if named, ok := user.(interface{ GetDisplayName() string }); ok {
		return named.GetDisplayName()
	}
	if values, ok := user.(map[string]interface{}); ok {
		for _, key := range []string{"username", "name", "email"} {
			if value, exists := values[key]; exists && value != nil {
				if name := fmt.Sprintf("%v", value); name != "" {
					return name
				}
			}
		}
	}
	return ""
}

// resolveUserID tries to extract a string identifier from the user object
func (a *Admin[T]) resolveUserID(user interface{}) interface{} {
	if user == nil {
		return "anonymous"
	}

	// The admin API's auth middleware stores the user as a map.
	if m, ok := user.(map[string]interface{}); ok {
		for _, key := range []string{"id", "username", "name", "email"} {
			if v, exists := m[key]; exists && v != nil && fmt.Sprintf("%v", v) != "" {
				return v
			}
		}
		return "anonymous"
	}

	val := reflect.ValueOf(user)
	if val.Kind() == reflect.Ptr {
		val = val.Elem()
	}

	// 1. Try common ID fields
	if val.Kind() == reflect.Struct {
		for _, name := range []string{"ID", "Id", "id", "UserID"} {
			f := val.FieldByName(name)
			if f.IsValid() && !isZeroID(f) {
				return f.Interface()
			}
		}
		for _, name := range []string{"Username", "Email"} {
			f := val.FieldByName(name)
			if f.IsValid() && f.Kind() == reflect.String && f.String() != "" {
				return f.String()
			}
		}
	}

	// 2. Fallback to string representation
	return fmt.Sprintf("%v", user)
}

func isZeroID(v reflect.Value) bool {
	return (v.Kind() == reflect.Int || v.Kind() == reflect.Int8 || v.Kind() == reflect.Int16 || v.Kind() == reflect.Int32 || v.Kind() == reflect.Int64) && v.Int() == 0
}

// VisibleHistoryChanges filters sensitive/non-serializable fields out of a
// ChangeStats payload using this admin model's visibility rules.
func (a *Admin[T]) VisibleHistoryChanges(changes string) string {
	return a.visibleHistoryChanges(changes)
}

func (a *Admin[T]) visibleHistoryChanges(changes string) string {
	return FilterHistoryChanges(changes, schema.NonSerializableFieldNames(new(T)))
}

// FilterHistoryChanges strips hidden field keys from a JSON ChangeStats payload.
// It supports both legacy flat maps ({"field": value}) and diff maps
// ({"field": {"old": ..., "new": ...}}).
func FilterHistoryChanges(changes string, hidden []string) string {
	if len(hidden) == 0 || changes == "" {
		return changes
	}
	var fields map[string]json.RawMessage
	// A non-JSON legacy payload cannot be safely separated into field values.
	if json.Unmarshal([]byte(changes), &fields) != nil || fields == nil {
		return "{}"
	}
	for _, name := range hidden {
		delete(fields, name)
	}
	data, err := json.Marshal(fields)
	if err != nil {
		return "{}"
	}
	return string(data)
}
