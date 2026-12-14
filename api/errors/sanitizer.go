package errors

import (
	"fmt"
	"regexp"
	"strings"
)

var (
	stackTracePatterns = []*regexp.Regexp{
		regexp.MustCompile(`(?s)goroutine \d+.*?\(0x[0-9a-f]+\)`),
		regexp.MustCompile(`(?s)runtime\.panic.*?\n`),
		regexp.MustCompile(`(?s)panic:.*?\n`),
		regexp.MustCompile(`(?s)at .*?\(.*?\)`),
		regexp.MustCompile(`(?s)/.*?\.go:\d+`),
		regexp.MustCompile(`(?s)\[0x[0-9a-f]+\]`),
		regexp.MustCompile(`(?m)^\s*[a-zA-Z]:?[\\/].*?\.go:\d+.*$`),
	}

	dbErrorPatterns = []struct {
		pattern     *regexp.Regexp
		replacement string
	}{
		{regexp.MustCompile(`(?i)connection.*refused`), "Database connection error"},
		{regexp.MustCompile(`(?i)duplicate key.*`), "Duplicate entry"},
		{regexp.MustCompile(`(?i)foreign key.*`), "Referential integrity error"},
		{regexp.MustCompile(`(?i)violates.*constraint`), "Data constraint violation"},
		{regexp.MustCompile(`(?i)column.*does not exist`), "Database schema error"},
		{regexp.MustCompile(`(?i)table.*does not exist`), "Database schema error"},
		{regexp.MustCompile(`(?i)pq:.*`), "Database error occurred"},
		{regexp.MustCompile(`(?i)sql:.*`), "Database error occurred"},
		{regexp.MustCompile(`(?i)mysql.*error.*`), "Database error occurred"},
		{regexp.MustCompile(`(?i)postgres.*error.*`), "Database error occurred"},
	}

	// defaultMessagePIIPatterns match sensitive key-value assignments (e.g.
	// password=secret123, {"password": "secret"}, token: abc, Authorization:
	// Bearer/Basic/Token xyz) without corrupting plain validation messages such
	// as "Invalid email format" or "Password is required".
	defaultMessagePIIPatterns = []piiRedactor{
		{
			re: regexp.MustCompile(`(?i)\b(bearer|basic)\s+[A-Za-z0-9\-._~+/]+=*|\bAuthorization\s*:\s*Token\s+[A-Za-z0-9\-._~+/]+=*`),
			replace: func(match string) string {
				if idx := strings.IndexByte(match, ':'); idx >= 0 {
					prefix := strings.TrimSpace(match[:idx+1])
					fields := strings.Fields(match[idx+1:])
					if len(fields) > 0 {
						return prefix + " " + fields[0] + " [REDACTED]"
					}
					return prefix + " [REDACTED]"
				}
				fields := strings.Fields(match)
				if len(fields) == 0 {
					return "[REDACTED]"
				}
				return fields[0] + " [REDACTED]"
			},
		},
		{
			re: regexp.MustCompile(`(?i)"(password|passwd|pwd|secret|token|api[_-]?key|apikey|auth[_-]?token|access[_-]?token|refresh[_-]?token|session[_-]?id|authorization|private[_-]?key|client[_-]?secret|credit[_-]?card|ssn|social[_-]?security)"\s*:\s*"[^"]*"`),
			replace: func(match string) string {
				if idx := strings.IndexByte(match, ':'); idx >= 0 {
					return strings.TrimRight(match[:idx], " \t") + `: "[REDACTED]"`
				}
				return "[REDACTED]"
			},
		},
		{
			re: regexp.MustCompile(`(?i)\b(password|passwd|pwd|secret|token|api[_-]?key|apikey|auth[_-]?token|access[_-]?token|refresh[_-]?token|session[_-]?id|private[_-]?key|client[_-]?secret|credit[_-]?card|ssn|social[_-]?security)\s*([=:])\s*(?:"[^"]*"|'[^']*'|[^\s,;}\]]+)`),
			replace: func(match string) string {
				if idx := strings.IndexAny(match, "=:"); idx >= 0 {
					key := strings.TrimRight(match[:idx], " \t")
					sep := match[idx : idx+1]
					return fmt.Sprintf("%s%s[REDACTED]", key, sep)
				}
				return "[REDACTED]"
			},
		},
	}

	defaultMapKeyPatterns = []*regexp.Regexp{
		regexp.MustCompile(`(?i)password`),
		regexp.MustCompile(`(?i)token`),
		regexp.MustCompile(`(?i)secret`),
		regexp.MustCompile(`(?i)api[_-]?key`),
		regexp.MustCompile(`(?i)auth[_-]?token`),
		regexp.MustCompile(`(?i)access[_-]?token`),
		regexp.MustCompile(`(?i)refresh[_-]?token`),
		regexp.MustCompile(`(?i)session[_-]?id`),
		regexp.MustCompile(`(?i)credit[_-]?card`),
		regexp.MustCompile(`(?i)ssn`),
		regexp.MustCompile(`(?i)social[_-]?security`),
		regexp.MustCompile(`(?i)email`),
		regexp.MustCompile(`(?i)phone`),
		regexp.MustCompile(`(?i)address`),
	}
)

type piiRedactor struct {
	re      *regexp.Regexp
	replace func(string) string
}

// Sanitizer sanitizes errors to prevent sensitive data leakage.
type Sanitizer struct {
	hideStackTraces  bool
	hideDatabaseErrs bool
	redactPII        bool
	piiPatterns      []piiRedactor
	mapKeyPatterns   []*regexp.Regexp
}

// SanitizerConfig configures the sanitizer.
type SanitizerConfig struct {
	HideStackTraces  bool
	HideDatabaseErrs bool
	RedactPII        bool
	PIIPatterns      []string
}

// NewSanitizer creates a new sanitizer with the given configuration.
func NewSanitizer(config SanitizerConfig) *Sanitizer {
	s := &Sanitizer{
		hideStackTraces:  config.HideStackTraces,
		hideDatabaseErrs: config.HideDatabaseErrs,
		redactPII:        config.RedactPII,
		piiPatterns:      append([]piiRedactor(nil), defaultMessagePIIPatterns...),
		mapKeyPatterns:   append([]*regexp.Regexp(nil), defaultMapKeyPatterns...),
	}

	for _, pattern := range config.PIIPatterns {
		if re, err := regexp.Compile(pattern); err == nil {
			s.piiPatterns = append(s.piiPatterns, piiRedactor{
				re:      re,
				replace: func(string) string { return "[REDACTED]" },
			})
			s.mapKeyPatterns = append(s.mapKeyPatterns, re)
		}
	}

	return s
}

// DefaultSanitizer returns a sanitizer with secure defaults.
// Stack traces and database errors are always hidden.
func DefaultSanitizer() *Sanitizer {
	return NewSanitizer(SanitizerConfig{
		HideStackTraces:  true,
		HideDatabaseErrs: true,
		RedactPII:        true,
		PIIPatterns:      []string{},
	})
}

// SanitizeError sanitizes an error message.
func (s *Sanitizer) SanitizeError(err error) string {
	if err == nil {
		return ""
	}
	return s.SanitizeString(err.Error())
}

// SanitizeString sanitizes a string message.
func (s *Sanitizer) SanitizeString(msg string) string {
	msg = s.removeStackTraces(msg)
	if s.hideDatabaseErrs {
		msg = s.sanitizeDatabaseErrors(msg)
	}
	if s.redactPII {
		msg = s.redactPIIFromMessage(msg)
	}
	return msg
}

func (s *Sanitizer) removeStackTraces(msg string) string {
	for _, re := range stackTracePatterns {
		msg = re.ReplaceAllString(msg, "")
	}
	return strings.TrimSpace(msg)
}

func (s *Sanitizer) sanitizeDatabaseErrors(msg string) string {
	for _, dbPattern := range dbErrorPatterns {
		if dbPattern.pattern.MatchString(msg) {
			return dbPattern.replacement
		}
	}
	return msg
}

func (s *Sanitizer) redactPIIFromMessage(msg string) string {
	for _, pattern := range s.piiPatterns {
		msg = pattern.re.ReplaceAllStringFunc(msg, pattern.replace)
	}
	return msg
}

// SanitizeMap sanitizes a map of values, redacting PII.
func (s *Sanitizer) SanitizeMap(data map[string]interface{}) map[string]interface{} {
	if !s.redactPII {
		return data
	}

	sanitized := make(map[string]interface{}, len(data))
	for k, v := range data {
		keyLower := strings.ToLower(k)
		isPII := false
		for _, pattern := range s.mapKeyPatterns {
			if pattern.MatchString(keyLower) {
				isPII = true
				break
			}
		}

		if isPII {
			sanitized[k] = "[REDACTED]"
		} else if str, ok := v.(string); ok {
			sanitized[k] = s.SanitizeString(str)
		} else if nestedMap, ok := v.(map[string]interface{}); ok {
			sanitized[k] = s.SanitizeMap(nestedMap)
		} else {
			sanitized[k] = v
		}
	}

	return sanitized
}
