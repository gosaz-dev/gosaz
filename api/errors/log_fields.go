package errors

import (
	stderrors "errors"
	"fmt"

	gosazerrors "github.com/gosaz-dev/gosaz/errors"
	"github.com/lib/pq"
	"go.uber.org/zap"
)

// ErrorLogFields describes err safely for structured server logs: database
// driver errors are reduced to their codes and schema object names so row
// values never appear in logs, while other errors log their sanitized message.
func ErrorLogFields(err error) []zap.Field {
	if err == nil {
		return nil
	}
	var stackErr *gosazerrors.StackError
	if stderrors.As(err, &stackErr) && stackErr.Unwrap() != nil {
		err = stackErr.Unwrap()
	}
	return errorLogFields(err)
}

// errorLogFields describes err for the server log. A database driver error
// is logged by its type, code and the constraint, table and column it
// names, never by its message or detail: PostgreSQL puts row values in both
// (for example "Key (email)=(alice@example.com) already exists" or
// `invalid input syntax for type integer: "abc"`). Any other error is
// logged with its message.
func errorLogFields(err error) []zap.Field {
	if err == nil {
		return nil
	}
	errType := fmt.Sprintf("%T", err)

	var pqErr *pq.Error
	if stderrors.As(err, &pqErr) {
		fields := []zap.Field{
			zap.String("error_class", errType),
			zap.String("db_driver", "postgres"),
			zap.String("sqlstate", string(pqErr.Code)),
			zap.String("sqlstate_name", pqErr.Code.Name()),
		}
		for _, f := range []struct{ key, val string }{
			{"db_schema", pqErr.Schema},
			{"db_table", pqErr.Table},
			{"db_column", pqErr.Column},
			{"db_constraint", pqErr.Constraint},
			{"db_data_type", pqErr.DataTypeName},
		} {
			if f.val != "" {
				fields = append(fields, zap.String(f.key, sanitizeLogString(f.val)))
			}
		}
		return fields
	}

	if fields, ok := sqliteLogFields(err, errType); ok {
		return fields
	}

	return []zap.Field{
		zap.String("error_class", errType),
		zap.String("error", sanitizeLogString(err.Error())),
	}
}
