package log

import (
	"fmt"
	"strconv"
	"strings"
	"time"

	"go.uber.org/zap"
	"go.uber.org/zap/buffer"
	"go.uber.org/zap/zapcore"
)

const (
	ansiReset   = "\033[0m"
	ansiDim     = "\033[90m"
	ansiRed     = "\033[31m"
	ansiBoldRed = "\033[1;31m"
	ansiGreen   = "\033[32m"
	ansiYellow  = "\033[33m"
	ansiCyan    = "\033[36m"
	ansiMagenta = "\033[35m"
)

// ConsoleEncoder is a custom encoder for development with colored, one-line output
type ConsoleEncoder struct {
	zapcore.Encoder
	colored     bool
	oneLine     bool
	caller      bool
	stacktrace  bool
	addedFields []zapcore.Field
	namespaces  []string
}

const traceZapLevel = zapcore.DebugLevel - 1

// NewConsoleEncoder creates a new console encoder
func NewConsoleEncoder(config DevelopmentConfig) *ConsoleEncoder {
	encoderConfig := zap.NewDevelopmentEncoderConfig()
	encoderConfig.EncodeTime = zapcore.TimeEncoderOfLayout("15:04:05.000")
	encoderConfig.EncodeLevel = TraceColorLevelEncoder
	encoderConfig.EncodeCaller = zapcore.ShortCallerEncoder

	baseEncoder := zapcore.NewConsoleEncoder(encoderConfig)

	return &ConsoleEncoder{
		Encoder:    baseEncoder,
		colored:    config.Colored,
		oneLine:    config.OneLine,
		caller:     config.Caller,
		stacktrace: config.Stacktrace,
	}
}

// Clone creates a copy of the console encoder
func (e *ConsoleEncoder) Clone() zapcore.Encoder {
	addedFields := make([]zapcore.Field, len(e.addedFields))
	copy(addedFields, e.addedFields)
	return &ConsoleEncoder{
		Encoder:     e.Encoder.Clone(),
		colored:     e.colored,
		oneLine:     e.oneLine,
		caller:      e.caller,
		stacktrace:  e.stacktrace,
		addedFields: addedFields,
		namespaces:  append([]string(nil), e.namespaces...),
	}
}

// addField snapshots the rendered value while binding, before mutable values
// can change. The embedded encoder maintains its own namespace state.
func (e *ConsoleEncoder) addField(field zapcore.Field) {
	if !e.oneLine {
		return
	}
	key := field.Key
	if len(e.namespaces) > 0 {
		key = strings.Join(e.namespaces, ".") + "." + key
	}
	e.addedFields = append(e.addedFields, zap.String(key, e.formatFieldValue(field)))
}

func (e *ConsoleEncoder) AddArray(key string, marshaler zapcore.ArrayMarshaler) error {
	e.addField(zap.Array(key, marshaler))
	return e.Encoder.AddArray(key, marshaler)
}

func (e *ConsoleEncoder) AddObject(key string, marshaler zapcore.ObjectMarshaler) error {
	e.addField(zap.Object(key, marshaler))
	return e.Encoder.AddObject(key, marshaler)
}

func (e *ConsoleEncoder) AddBinary(key string, value []byte) {
	e.addField(zap.Binary(key, value))
	e.Encoder.AddBinary(key, value)
}

func (e *ConsoleEncoder) AddByteString(key string, value []byte) {
	e.addField(zap.ByteString(key, value))
	e.Encoder.AddByteString(key, value)
}

func (e *ConsoleEncoder) AddBool(key string, value bool) {
	e.addField(zap.Bool(key, value))
	e.Encoder.AddBool(key, value)
}

func (e *ConsoleEncoder) AddComplex128(key string, value complex128) {
	e.addField(zap.Complex128(key, value))
	e.Encoder.AddComplex128(key, value)
}

func (e *ConsoleEncoder) AddComplex64(key string, value complex64) {
	e.addField(zap.Complex64(key, value))
	e.Encoder.AddComplex64(key, value)
}

func (e *ConsoleEncoder) AddDuration(key string, value time.Duration) {
	e.addField(zap.Duration(key, value))
	e.Encoder.AddDuration(key, value)
}

func (e *ConsoleEncoder) AddFloat64(key string, value float64) {
	e.addField(zap.Float64(key, value))
	e.Encoder.AddFloat64(key, value)
}

func (e *ConsoleEncoder) AddFloat32(key string, value float32) {
	e.addField(zap.Float32(key, value))
	e.Encoder.AddFloat32(key, value)
}

func (e *ConsoleEncoder) AddInt(key string, value int) {
	e.addField(zap.Int(key, value))
	e.Encoder.AddInt(key, value)
}

func (e *ConsoleEncoder) AddInt64(key string, value int64) {
	e.addField(zap.Int64(key, value))
	e.Encoder.AddInt64(key, value)
}

func (e *ConsoleEncoder) AddInt32(key string, value int32) {
	e.addField(zap.Int32(key, value))
	e.Encoder.AddInt32(key, value)
}

func (e *ConsoleEncoder) AddInt16(key string, value int16) {
	e.addField(zap.Int16(key, value))
	e.Encoder.AddInt16(key, value)
}

func (e *ConsoleEncoder) AddInt8(key string, value int8) {
	e.addField(zap.Int8(key, value))
	e.Encoder.AddInt8(key, value)
}

func (e *ConsoleEncoder) AddString(key, value string) {
	e.addField(zap.String(key, value))
	e.Encoder.AddString(key, value)
}

func (e *ConsoleEncoder) AddTime(key string, value time.Time) {
	e.addField(zap.Time(key, value))
	e.Encoder.AddTime(key, value)
}

func (e *ConsoleEncoder) AddUint(key string, value uint) {
	e.addField(zap.Uint(key, value))
	e.Encoder.AddUint(key, value)
}

func (e *ConsoleEncoder) AddUint64(key string, value uint64) {
	e.addField(zap.Uint64(key, value))
	e.Encoder.AddUint64(key, value)
}

func (e *ConsoleEncoder) AddUint32(key string, value uint32) {
	e.addField(zap.Uint32(key, value))
	e.Encoder.AddUint32(key, value)
}

func (e *ConsoleEncoder) AddUint16(key string, value uint16) {
	e.addField(zap.Uint16(key, value))
	e.Encoder.AddUint16(key, value)
}

func (e *ConsoleEncoder) AddUint8(key string, value uint8) {
	e.addField(zap.Uint8(key, value))
	e.Encoder.AddUint8(key, value)
}

func (e *ConsoleEncoder) AddUintptr(key string, value uintptr) {
	e.addField(zap.Uintptr(key, value))
	e.Encoder.AddUintptr(key, value)
}

func (e *ConsoleEncoder) AddReflected(key string, value interface{}) error {
	e.addField(zap.Reflect(key, value))
	return e.Encoder.AddReflected(key, value)
}

func (e *ConsoleEncoder) OpenNamespace(key string) {
	e.namespaces = append(e.namespaces, key)
	e.Encoder.OpenNamespace(key)
}

// EncodeEntry encodes a log entry
func (e *ConsoleEncoder) EncodeEntry(entry zapcore.Entry, fields []zapcore.Field) (*buffer.Buffer, error) {
	if e.oneLine {
		return e.encodeOneLine(entry, fields)
	}
	return e.Encoder.EncodeEntry(entry, fields)
}

// encodeOneLine encodes a log entry in a clean, colored development format.
// HTTP access log entries render as compact method/path/status/duration lines
// with indented error/origin/stack blocks on failure; regular entries keep the
// structured one-line format with readable colors and indented multiline stacks.
func (e *ConsoleEncoder) encodeOneLine(entry zapcore.Entry, fields []zapcore.Field) (*buffer.Buffer, error) {
	buf := buffer.NewPool().Get()

	// Bound fields are already rendered and qualified. Call fields inherit the
	// bound namespace; namespaces opened by this entry must not affect siblings.
	allFields := make([]zapcore.Field, 0, len(e.addedFields)+len(fields))
	allFields = append(allFields, e.addedFields...)
	namespaces := append([]string(nil), e.namespaces...)
	for _, field := range fields {
		if field.Type == zapcore.NamespaceType {
			namespaces = append(namespaces, field.Key)
			continue
		}
		key := field.Key
		if len(namespaces) > 0 {
			key = strings.Join(namespaces, ".") + "." + key
		}
		allFields = append(allFields, zap.String(key, e.formatFieldValue(field)))
	}

	if isHTTPAccessEntry(entry, allFields) {
		e.encodePrettyHTTPAccess(buf, entry, allFields)
		return buf, nil
	}

	// Timestamp
	timestamp := entry.Time.Format("15:04:05.000")
	buf.AppendString(e.color(ansiDim, timestamp))
	buf.AppendString(" ")

	// Level with color
	buf.AppendString(e.formatLevel(entry.Level))
	buf.AppendString(" ")

	// Caller (file:line)
	if e.caller && entry.Caller.Defined {
		caller := fmt.Sprintf("%s:%d", entry.Caller.File, entry.Caller.Line)
		if idx := strings.LastIndex(caller, "/"); idx >= 0 {
			caller = caller[idx+1:]
		}
		buf.AppendString(e.color(ansiDim, caller))
		buf.AppendString(" ")
	}

	// Message
	buf.AppendString(entry.Message)

	var inlineFields []zapcore.Field
	var multilineFields []zapcore.Field
	for _, field := range allFields {
		if strings.Contains(field.String, "\n") {
			multilineFields = append(multilineFields, field)
		} else {
			inlineFields = append(inlineFields, field)
		}
	}

	if len(inlineFields) > 0 {
		buf.AppendString(e.color(ansiDim, " | "))
		for i, field := range inlineFields {
			if i > 0 {
				buf.AppendString(" ")
			}
			buf.AppendString(e.color(ansiDim, field.Key+"="))
			if field.Key == "error" || field.Key == "panic" {
				buf.AppendString(e.color(ansiRed, field.String))
			} else {
				buf.AppendString(field.String)
			}
		}
	}

	for _, field := range multilineFields {
		e.appendIndentedBlock(buf, field.Key, field.String, 0)
	}

	// Stack trace from zap (for non-access error logs when stacktrace is enabled)
	if e.stacktrace && entry.Stack != "" {
		e.appendIndentedBlock(buf, "stack", entry.Stack, 16)
	}

	buf.AppendString("\n")
	return buf, nil
}

func (e *ConsoleEncoder) color(code, s string) string {
	if !e.colored || code == "" || s == "" {
		return s
	}
	return code + s + ansiReset
}

func isHTTPAccessEntry(entry zapcore.Entry, fields []zapcore.Field) bool {
	if entry.Message != "HTTP request" {
		return false
	}
	var hasMethod, hasPath, hasStatus bool
	for _, f := range fields {
		switch f.Key {
		case "method":
			hasMethod = true
		case "path":
			hasPath = true
		case "status":
			hasStatus = true
		}
	}
	return hasMethod && hasPath && hasStatus
}

func (e *ConsoleEncoder) encodePrettyHTTPAccess(buf *buffer.Buffer, entry zapcore.Entry, fields []zapcore.Field) {
	byKey := make(map[string]string, len(fields))
	var extraInline []zapcore.Field
	var extraMultiline []zapcore.Field

	for _, f := range fields {
		switch f.Key {
		case "method", "path", "query", "status", "duration", "bytes", "ip", "user_agent",
			"request_id", "error", "error_class", "origin", "error_stack",
			"db_driver", "sqlstate", "sqlstate_name", "db_schema", "db_table",
			"db_column", "db_constraint", "db_data_type", "sqlite_code", "sqlite_extended_code":
			byKey[f.Key] = f.String
		default:
			if strings.Contains(f.String, "\n") {
				extraMultiline = append(extraMultiline, f)
			} else {
				extraInline = append(extraInline, f)
			}
		}
	}

	// Line 1: <time> <LEVEL> <METHOD> <path>[?query]  <status>  <duration>  [bytes] [req=<id>] [ip=...] [ua=...]
	buf.AppendString(e.color(ansiDim, entry.Time.Format("15:04:05.000")))
	buf.AppendString(" ")
	buf.AppendString(e.formatPaddedLevel(entry.Level))
	buf.AppendString(" ")
	buf.AppendString(e.formatMethod(byKey["method"]))
	buf.AppendString(" ")
	buf.AppendString(byKey["path"])
	if q := byKey["query"]; q != "" {
		if !strings.HasPrefix(q, "?") {
			q = "?" + q
		}
		buf.AppendString(e.color(ansiDim, q))
	}

	statusCode, _ := strconv.Atoi(byKey["status"])
	buf.AppendString("  ")
	buf.AppendString(e.formatStatus(statusCode, byKey["status"]))

	if durRaw := byKey["duration"]; durRaw != "" {
		buf.AppendString("  ")
		buf.AppendString(e.formatDuration(durRaw))
	}

	if b := byKey["bytes"]; b != "" {
		buf.AppendString("  ")
		buf.AppendString(e.color(ansiDim, b+"B"))
	}

	if reqID := byKey["request_id"]; reqID != "" {
		buf.AppendString("  ")
		buf.AppendString(e.color(ansiDim, "req="))
		buf.AppendString(reqID)
	}

	if ip := byKey["ip"]; ip != "" {
		buf.AppendString("  ")
		buf.AppendString(e.color(ansiDim, "ip="))
		buf.AppendString(ip)
	}

	if ua := byKey["user_agent"]; ua != "" {
		buf.AppendString("  ")
		buf.AppendString(e.color(ansiDim, "ua="))
		buf.AppendString(ua)
	}

	for _, f := range extraInline {
		buf.AppendString("  ")
		buf.AppendString(e.color(ansiDim, f.Key+"="))
		buf.AppendString(f.String)
	}

	// Indented error diagnostic block (only present when a handler recorded an error)
	if errMsg := formatAccessErrorSummary(byKey); errMsg != "" {
		buf.AppendString("\n  ")
		buf.AppendString(e.color(ansiBoldRed, "error:"))
		buf.AppendString(" ")
		buf.AppendString(e.color(ansiRed, errMsg))
	}
	if origin := byKey["origin"]; origin != "" {
		buf.AppendString("\n  ")
		buf.AppendString(e.color(ansiDim, "at"))
		buf.AppendString(" ")
		buf.AppendString(e.color(ansiYellow, origin))
	}
	if stack := byKey["error_stack"]; stack != "" {
		e.appendIndentedBlock(buf, "stack", stack, 0)
	}
	for _, f := range extraMultiline {
		e.appendIndentedBlock(buf, f.Key, f.String, 0)
	}

	buf.AppendString("\n")
}

func formatAccessErrorSummary(byKey map[string]string) string {
	if msg := byKey["error"]; msg != "" {
		return msg
	}
	if driver := byKey["db_driver"]; driver != "" {
		parts := []string{driver}
		if code := byKey["sqlstate"]; code != "" {
			if name := byKey["sqlstate_name"]; name != "" {
				parts = append(parts, fmt.Sprintf("%s (%s)", code, name))
			} else {
				parts = append(parts, code)
			}
		} else if code := byKey["sqlite_code"]; code != "" {
			parts = append(parts, code)
		}
		for _, kv := range []struct{ key, label string }{
			{"db_table", "table"},
			{"db_column", "column"},
			{"db_constraint", "constraint"},
		} {
			if v := byKey[kv.key]; v != "" {
				parts = append(parts, kv.label+"="+v)
			}
		}
		return strings.Join(parts, " ")
	}
	return byKey["error_class"]
}

func (e *ConsoleEncoder) appendIndentedBlock(buf *buffer.Buffer, label, text string, maxLines int) {
	trimmed := strings.TrimRight(text, "\n")
	if trimmed == "" {
		return
	}
	buf.AppendString("\n  ")
	buf.AppendString(e.color(ansiDim, label+":"))
	lines := strings.Split(trimmed, "\n")
	truncated := false
	if maxLines > 0 && len(lines) > maxLines {
		lines = lines[:maxLines]
		truncated = true
	}
	for _, line := range lines {
		if strings.HasPrefix(line, "\t") {
			buf.AppendString("\n      ")
			buf.AppendString(e.color(ansiDim, strings.TrimLeft(line, "\t")))
		} else {
			buf.AppendString("\n    ")
			buf.AppendString(line)
		}
	}
	if truncated {
		buf.AppendString("\n    ")
		buf.AppendString(e.color(ansiDim, "..."))
	}
}

func (e *ConsoleEncoder) formatPaddedLevel(level zapcore.Level) string {
	levelStr := fmt.Sprintf("%-5s", traceLevelString(level))
	return e.colorLevel(level, levelStr)
}

func (e *ConsoleEncoder) formatMethod(method string) string {
	padded := fmt.Sprintf("%-6s", method)
	switch method {
	case "GET", "HEAD", "OPTIONS":
		return e.color(ansiCyan, padded)
	case "POST":
		return e.color(ansiGreen, padded)
	case "PUT", "PATCH":
		return e.color(ansiYellow, padded)
	case "DELETE":
		return e.color(ansiRed, padded)
	default:
		return padded
	}
}

func (e *ConsoleEncoder) formatStatus(code int, raw string) string {
	switch {
	case code >= 500:
		return e.color(ansiBoldRed, raw)
	case code >= 400:
		return e.color(ansiYellow, raw)
	case code >= 300:
		return e.color(ansiCyan, raw)
	case code >= 200:
		return e.color(ansiGreen, raw)
	default:
		return raw
	}
}

func (e *ConsoleEncoder) formatDuration(raw string) string {
	d, err := time.ParseDuration(raw)
	if err != nil {
		return e.color(ansiDim, raw)
	}
	pretty := formatPrettyDuration(d)
	switch {
	case d >= 500*time.Millisecond:
		return e.color(ansiRed, pretty)
	case d >= 100*time.Millisecond:
		return e.color(ansiYellow, pretty)
	default:
		return e.color(ansiDim, pretty)
	}
}

func formatPrettyDuration(d time.Duration) string {
	switch {
	case d < time.Millisecond:
		return fmt.Sprintf("%.0fµs", float64(d)/float64(time.Microsecond))
	case d < time.Second:
		return fmt.Sprintf("%.1fms", float64(d)/float64(time.Millisecond))
	default:
		return fmt.Sprintf("%.2fs", d.Seconds())
	}
}

func (e *ConsoleEncoder) colorLevel(level zapcore.Level, text string) string {
	switch level {
	case traceZapLevel:
		return e.color(ansiMagenta, text)
	case zapcore.DebugLevel:
		return e.color(ansiCyan, text)
	case zapcore.InfoLevel:
		return e.color(ansiGreen, text)
	case zapcore.WarnLevel:
		return e.color(ansiYellow, text)
	case zapcore.ErrorLevel, zapcore.FatalLevel, zapcore.PanicLevel:
		return e.color(ansiBoldRed, text)
	default:
		return text
	}
}

// formatLevel formats the log level with optional color
func (e *ConsoleEncoder) formatLevel(level zapcore.Level) string {
	return e.colorLevel(level, traceLevelString(level))
}

// formatFieldValue formats a field value
func (e *ConsoleEncoder) formatFieldValue(field zapcore.Field) string {
	if field.Type == zapcore.ErrorType {
		if err, ok := field.Interface.(error); ok && err != nil {
			return err.Error()
		}
		return "nil"
	}
	enc := zapcore.NewMapObjectEncoder()
	field.AddTo(enc)
	val, ok := enc.Fields[field.Key]
	if !ok {
		if field.Interface == nil {
			return "<nil>"
		}
		return fmt.Sprintf("%v", field.Interface)
	}
	switch v := val.(type) {
	case time.Time:
		return v.Format(time.RFC3339)
	case time.Duration:
		return v.String()
	case fmt.Stringer:
		return v.String()
	case string:
		return v
	case nil:
		return "<nil>"
	default:
		return fmt.Sprintf("%v", v)
	}
}

// ProductionEncoder is a custom encoder for production with structured JSON output
type ProductionEncoder struct {
	zapcore.Encoder
	caller     bool
	stacktrace bool
}

// NewProductionEncoder creates a new production encoder
func NewProductionEncoder(config ProductionConfig) *ProductionEncoder {
	encoderConfig := zap.NewProductionEncoderConfig()
	encoderConfig.EncodeTime = zapcore.ISO8601TimeEncoder
	encoderConfig.EncodeLevel = TraceLowercaseLevelEncoder
	if config.Caller {
		encoderConfig.EncodeCaller = zapcore.ShortCallerEncoder
	}

	baseEncoder := zapcore.NewJSONEncoder(encoderConfig)

	return &ProductionEncoder{
		Encoder:    baseEncoder,
		caller:     config.Caller,
		stacktrace: config.Stacktrace,
	}
}

// Clone creates a copy of the production encoder
func (e *ProductionEncoder) Clone() zapcore.Encoder {
	return &ProductionEncoder{
		Encoder:    e.Encoder.Clone(),
		caller:     e.caller,
		stacktrace: e.stacktrace,
	}
}

// EncodeEntry encodes a log entry
func (e *ProductionEncoder) EncodeEntry(entry zapcore.Entry, fields []zapcore.Field) (*buffer.Buffer, error) {
	// Add stack trace if enabled and present
	if e.stacktrace && entry.Stack != "" {
		fields = append(fields, zap.String("stack", entry.Stack))
	}

	return e.Encoder.EncodeEntry(entry, fields)
}

// TraceLevelEncoder adds TRACE level support
func TraceLevelEncoder(level zapcore.Level, enc zapcore.PrimitiveArrayEncoder) {
	if level == traceZapLevel {
		enc.AppendString("TRACE")
		return
	}
	zapcore.CapitalLevelEncoder(level, enc)
}

// TraceLowercaseLevelEncoder adds trace support for lowercase level output.
func TraceLowercaseLevelEncoder(level zapcore.Level, enc zapcore.PrimitiveArrayEncoder) {
	if level == traceZapLevel {
		enc.AppendString("trace")
		return
	}
	zapcore.LowercaseLevelEncoder(level, enc)
}

// TraceColorLevelEncoder adds trace support for colorized level output.
func TraceColorLevelEncoder(level zapcore.Level, enc zapcore.PrimitiveArrayEncoder) {
	if level == traceZapLevel {
		enc.AppendString("\033[35mTRACE\033[0m")
		return
	}
	zapcore.CapitalColorLevelEncoder(level, enc)
}

func traceLevelString(level zapcore.Level) string {
	if level == traceZapLevel {
		return "TRACE"
	}
	return level.CapitalString()
}

// getZapLevel converts our Level to zapcore.Level
func getZapLevel(level Level) zapcore.Level {
	switch level {
	case LevelTrace:
		return traceZapLevel // TRACE is below DEBUG
	case LevelDebug:
		return zapcore.DebugLevel
	case LevelInfo:
		return zapcore.InfoLevel
	case LevelWarn:
		return zapcore.WarnLevel
	case LevelError:
		return zapcore.ErrorLevel
	case LevelFatal:
		return zapcore.FatalLevel
	default:
		return zapcore.InfoLevel
	}
}

// getZapFormat converts our Format to zap encoder
func getZapFormat(format Format, config *LoggingConfig, development bool) zapcore.Encoder {
	if development {
		devConfig := config.Development
		if format == FormatConsole || format == "" {
			return NewConsoleEncoder(devConfig)
		}
		if format == FormatJSON {
			encoderConfig := zap.NewDevelopmentEncoderConfig()
			encoderConfig.EncodeTime = zapcore.ISO8601TimeEncoder
			encoderConfig.EncodeLevel = TraceLevelEncoder
			return zapcore.NewJSONEncoder(encoderConfig)
		}
		// Text format
		encoderConfig := zap.NewDevelopmentEncoderConfig()
		encoderConfig.EncodeLevel = TraceLevelEncoder
		return zapcore.NewConsoleEncoder(encoderConfig)
	}

	// Production
	prodConfig := config.Production
	if format == FormatJSON || format == "" {
		return NewProductionEncoder(prodConfig)
	}
	// Text format in production
	encoderConfig := zap.NewProductionEncoderConfig()
	encoderConfig.EncodeTime = zapcore.ISO8601TimeEncoder
	encoderConfig.EncodeLevel = TraceLowercaseLevelEncoder
	return zapcore.NewConsoleEncoder(encoderConfig)
}
