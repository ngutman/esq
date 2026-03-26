package outfmt

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"strconv"
	"strings"
	"text/tabwriter"
)

type Mode struct {
	JSON  bool
	Plain bool
}

type ParseError struct{ msg string }

func (e *ParseError) Error() string { return e.msg }

func FromFlags(jsonOut bool, plainOut bool) (Mode, error) {
	if jsonOut && plainOut {
		return Mode{}, &ParseError{msg: "invalid output mode (cannot combine --json and --plain)"}
	}
	return Mode{JSON: jsonOut, Plain: plainOut}, nil
}

type modeKey struct{}

type jsonTransformKey struct{}

func WithMode(ctx context.Context, mode Mode) context.Context {
	return context.WithValue(ctx, modeKey{}, mode)
}

func FromContext(ctx context.Context) Mode {
	if v := ctx.Value(modeKey{}); v != nil {
		if mode, ok := v.(Mode); ok {
			return mode
		}
	}
	return Mode{}
}

func IsJSON(ctx context.Context) bool  { return FromContext(ctx).JSON }
func IsPlain(ctx context.Context) bool { return FromContext(ctx).Plain }

type JSONTransform struct {
	ResultsOnly bool
	Select      []string
}

func WithJSONTransform(ctx context.Context, transform JSONTransform) context.Context {
	return context.WithValue(ctx, jsonTransformKey{}, transform)
}

func JSONTransformFromContext(ctx context.Context) (JSONTransform, bool) {
	value := ctx.Value(jsonTransformKey{})
	if value == nil {
		return JSONTransform{}, false
	}
	transform, ok := value.(JSONTransform)
	return transform, ok
}

func WriteJSON(ctx context.Context, w io.Writer, value any) error {
	if transform, ok := JSONTransformFromContext(ctx); ok && (transform.ResultsOnly || len(transform.Select) > 0) {
		transformed, err := applyJSONTransform(value, transform)
		if err != nil {
			return fmt.Errorf("transform json: %w", err)
		}
		value = transformed
	}

	encoder := json.NewEncoder(w)
	encoder.SetEscapeHTML(false)
	encoder.SetIndent("", "  ")
	if err := encoder.Encode(value); err != nil {
		return fmt.Errorf("encode json: %w", err)
	}
	return nil
}

func applyJSONTransform(value any, transform JSONTransform) (any, error) {
	data, err := json.Marshal(value)
	if err != nil {
		return nil, fmt.Errorf("marshal: %w", err)
	}
	var generic any
	if err := json.Unmarshal(data, &generic); err != nil {
		return nil, fmt.Errorf("unmarshal: %w", err)
	}

	if transform.ResultsOnly {
		generic = unwrapPrimary(generic)
	}
	if len(transform.Select) > 0 {
		generic = selectFields(generic, transform.Select)
	}
	return generic, nil
}

func unwrapPrimary(value any) any {
	object, ok := value.(map[string]any)
	if !ok {
		return value
	}
	if results, ok := object["results"]; ok {
		return results
	}
	meta := map[string]struct{}{
		"meta":    {},
		"query":   {},
		"notes":   {},
		"profile": {},
		"engine":  {},
	}
	candidates := make([]string, 0, len(object))
	for key := range object {
		if _, skip := meta[key]; skip {
			continue
		}
		candidates = append(candidates, key)
	}
	if len(candidates) == 1 {
		return object[candidates[0]]
	}
	return value
}

func selectFields(value any, fields []string) any {
	switch typed := value.(type) {
	case []any:
		out := make([]any, 0, len(typed))
		for _, item := range typed {
			out = append(out, selectFieldsFromItem(item, fields))
		}
		return out
	default:
		return selectFieldsFromItem(value, fields)
	}
}

func selectFieldsFromItem(value any, fields []string) any {
	object, ok := value.(map[string]any)
	if !ok {
		return value
	}
	out := make(map[string]any, len(fields))
	for _, field := range fields {
		if resolved, ok := GetAtPath(object, field); ok {
			out[field] = resolved
		}
	}
	return out
}

func GetAtPath(value any, path string) (any, bool) {
	path = strings.TrimSpace(path)
	if path == "" {
		return nil, false
	}
	segments := strings.Split(path, ".")
	current := value
	for _, segment := range segments {
		segment = strings.TrimSpace(segment)
		if segment == "" {
			return nil, false
		}
		switch typed := current.(type) {
		case map[string]any:
			next, ok := typed[segment]
			if !ok {
				return nil, false
			}
			current = next
		case []any:
			index, err := strconv.Atoi(segment)
			if err != nil || index < 0 || index >= len(typed) {
				return nil, false
			}
			current = typed[index]
		default:
			return nil, false
		}
	}
	return current, true
}

func SplitCommaList(value string) []string {
	parts := strings.Split(value, ",")
	out := make([]string, 0, len(parts))
	for _, part := range parts {
		part = strings.TrimSpace(part)
		if part != "" {
			out = append(out, part)
		}
	}
	return out
}

func TableWriter(ctx context.Context, w io.Writer) (io.Writer, func()) {
	if IsPlain(ctx) {
		return w, func() {}
	}
	tw := tabwriter.NewWriter(w, 2, 4, 2, ' ', 0)
	return tw, func() { _ = tw.Flush() }
}
