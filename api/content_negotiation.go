package api

import (
	"math"
	"net/http"
	"strconv"
	"strings"

	"github.com/gosaz-dev/gosaz/api/parsers"
	"github.com/gosaz-dev/gosaz/api/renderers"
)

// ContentNegotiator handles content negotiation
type ContentNegotiator struct {
	Renderers []renderers.Renderer
	Parsers   []parsers.Parser
}

// NewContentNegotiator creates a new content negotiator
func NewContentNegotiator(renderers []renderers.Renderer, parsers []parsers.Parser) *ContentNegotiator {
	return &ContentNegotiator{
		Renderers: renderers,
		Parsers:   parsers,
	}
}

type acceptRange struct {
	mediaType   string
	q           float64
	specificity int
}

// SelectRenderer selects a renderer based on the ?format= query parameter or Accept header.
// Returns nil if no configured renderer matches.
func (cn *ContentNegotiator) SelectRenderer(r *http.Request) renderers.Renderer {
	if len(cn.Renderers) == 0 {
		return nil
	}
	if r == nil {
		return cn.defaultRenderer()
	}

	if r.URL != nil {
		if format := strings.TrimSpace(strings.ToLower(r.URL.Query().Get("format"))); format != "" {
			for _, renderer := range cn.Renderers {
				if strings.EqualFold(renderer.Format(), format) {
					return renderer
				}
			}
			return nil
		}
	}

	accept := combinedHeaderValues(r.Header, "Accept")
	if accept == "" {
		return cn.defaultRenderer()
	}

	ranges := parseAcceptRanges(accept)
	if len(ranges) == 0 {
		return nil
	}

	var bestRenderer renderers.Renderer
	bestQ := -1.0
	bestSpec := -1
	preferred := cn.defaultRenderer()
	for _, renderer := range cn.Renderers {
		mt := normalizeMediaType(renderer.MediaType())
		var bestMatch *acceptRange
		for i := range ranges {
			rng := &ranges[i]
			if !acceptRangeMatches(*rng, mt) {
				continue
			}
			if bestMatch == nil ||
				rng.specificity > bestMatch.specificity ||
				(rng.specificity == bestMatch.specificity && rng.q > bestMatch.q) {
				bestMatch = rng
			}
		}
		if bestMatch == nil || bestMatch.q == 0 {
			continue
		}
		if bestRenderer == nil ||
			bestMatch.q > bestQ ||
			(bestMatch.q == bestQ && bestMatch.specificity > bestSpec) ||
			(bestMatch.q == bestQ && bestMatch.specificity == bestSpec && renderer == preferred) {
			bestRenderer = renderer
			bestQ = bestMatch.q
			bestSpec = bestMatch.specificity
		}
	}

	return bestRenderer
}

func (cn *ContentNegotiator) defaultRenderer() renderers.Renderer {
	if len(cn.Renderers) == 0 {
		return nil
	}
	if s := GetSettings(); s != nil && s.DefaultFormat != "" {
		for _, renderer := range cn.Renderers {
			if strings.EqualFold(renderer.Format(), s.DefaultFormat) {
				return renderer
			}
		}
	}
	return cn.Renderers[0]
}

// SelectParser selects a parser based on the Content-Type header.
// Empty Content-Type defaults to the JSON parser (or the first configured parser).
// Returns nil if Content-Type is present and no configured parser matches.
func (cn *ContentNegotiator) SelectParser(r *http.Request) parsers.Parser {
	if len(cn.Parsers) == 0 {
		return nil
	}

	contentType, ok := resolveRequestContentType(r)
	if !ok {
		return nil
	}
	if contentType == "" {
		for _, parser := range cn.Parsers {
			if strings.EqualFold(normalizeMediaType(parser.MediaType()), "application/json") {
				return parser
			}
		}
		return cn.Parsers[0]
	}

	mediaType := normalizeMediaType(contentType)
	for _, parser := range cn.Parsers {
		if normalizeMediaType(parser.MediaType()) == mediaType {
			return parser
		}
	}

	return nil
}

func combinedHeaderValues(h http.Header, key string) string {
	values := h.Values(key)
	if len(values) == 0 {
		return ""
	}
	parts := make([]string, 0, len(values))
	for _, v := range values {
		if trimmed := strings.TrimSpace(v); trimmed != "" {
			parts = append(parts, trimmed)
		}
	}
	return strings.Join(parts, ",")
}

func resolveRequestContentType(r *http.Request) (string, bool) {
	if r == nil {
		return "", true
	}
	var resolved string
	var resolvedMediaType string
	for _, raw := range r.Header.Values("Content-Type") {
		trimmed := strings.TrimSpace(raw)
		if trimmed == "" {
			continue
		}
		mt := normalizeMediaType(trimmed)
		if resolved == "" {
			resolved = trimmed
			resolvedMediaType = mt
			continue
		}
		if mt != resolvedMediaType {
			return "", false
		}
	}
	return resolved, true
}

func normalizeMediaType(ct string) string {
	base, _, _ := strings.Cut(ct, ";")
	return strings.ToLower(strings.TrimSpace(base))
}

func acceptRangeMatches(rng acceptRange, mediaType string) bool {
	switch rng.specificity {
	case 0:
		return mediaType != ""
	case 1:
		rngType, _, _ := strings.Cut(rng.mediaType, "/")
		mtType, _, hasSlash := strings.Cut(mediaType, "/")
		return hasSlash && rngType == mtType
	default:
		return rng.mediaType == mediaType
	}
}

func parseAcceptRanges(accept string) []acceptRange {
	parts := strings.Split(accept, ",")
	ranges := make([]acceptRange, 0, len(parts))
	for _, part := range parts {
		part = strings.TrimSpace(part)
		if part == "" {
			continue
		}
		segments := strings.Split(part, ";")
		mt := strings.ToLower(strings.TrimSpace(segments[0]))
		typePart, subPart, hasSlash := strings.Cut(mt, "/")
		if !hasSlash || typePart == "" || subPart == "" {
			continue
		}
		spec := 2
		if mt == "*/*" {
			spec = 0
		} else if subPart == "*" {
			spec = 1
		} else if typePart == "*" {
			continue
		}

		q := 1.0
		valid := true
		for _, param := range segments[1:] {
			k, v, ok := strings.Cut(param, "=")
			if !ok {
				continue
			}
			if strings.EqualFold(strings.TrimSpace(k), "q") {
				parsed, err := strconv.ParseFloat(strings.TrimSpace(v), 64)
				if err != nil || math.IsNaN(parsed) || math.IsInf(parsed, 0) || parsed < 0 || parsed > 1 {
					valid = false
					break
				}
				q = parsed
			}
		}
		if !valid {
			continue
		}
		ranges = append(ranges, acceptRange{
			mediaType:   mt,
			q:           q,
			specificity: spec,
		})
	}
	return ranges
}
