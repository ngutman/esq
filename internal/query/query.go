package query

import (
	"encoding/json"
	"fmt"
	"os"
	"sort"
	"strings"
	"time"

	"github.com/ngutman/esq/internal/config"
	"github.com/ngutman/esq/internal/outfmt"
)

type Window struct {
	From time.Time
	To   time.Time
}

func ResolveWindow(last string, from string, to string) (Window, error) {
	var window Window
	if strings.TrimSpace(to) != "" {
		parsed, err := time.Parse(time.RFC3339, strings.TrimSpace(to))
		if err != nil {
			return Window{}, fmt.Errorf("parse --to: %w", err)
		}
		window.To = parsed.UTC()
	} else {
		window.To = time.Now().UTC()
	}
	if strings.TrimSpace(from) != "" {
		parsed, err := time.Parse(time.RFC3339, strings.TrimSpace(from))
		if err != nil {
			return Window{}, fmt.Errorf("parse --from: %w", err)
		}
		window.From = parsed.UTC()
		if window.From.After(window.To) {
			return Window{}, fmt.Errorf("--from (%s) must not be after --to (%s)", window.From.Format(time.RFC3339), window.To.Format(time.RFC3339))
		}
		return window, nil
	}
	if strings.TrimSpace(last) != "" {
		duration, err := time.ParseDuration(strings.TrimSpace(last))
		if err != nil {
			return Window{}, fmt.Errorf("parse --last: %w", err)
		}
		if duration <= 0 {
			return Window{}, fmt.Errorf("parse --last: duration must be positive")
		}
		window.From = window.To.Add(-duration)
		return window, nil
	}
	window.From = window.To.Add(-1 * time.Hour)
	return window, nil
}

func ReadInlineOrFile(value string) ([]byte, error) {
	value = strings.TrimSpace(value)
	if value == "" {
		return nil, nil
	}
	if strings.HasPrefix(value, "@") {
		payload, err := os.ReadFile(strings.TrimPrefix(value, "@"))
		if err != nil {
			return nil, fmt.Errorf("read body file: %w", err)
		}
		return payload, nil
	}
	return []byte(value), nil
}

func BuildSearchBody(queryString string, window Window, timeField string, size int, sortOrder string, sourceFields []string, extraQuery string) map[string]any {
	body := map[string]any{
		"size": size,
		"sort": []map[string]any{{timeField: map[string]any{"order": sortOrder}}},
	}
	if len(sourceFields) > 0 {
		body["_source"] = sourceFields
	}
	body["query"] = buildQuery(queryString, window, timeField, extraQuery)
	return body
}

func BuildCountBody(queryString string, window Window, timeField string, extraQuery string) map[string]any {
	return map[string]any{"query": buildQuery(queryString, window, timeField, extraQuery)}
}

func buildQuery(queryString string, window Window, timeField string, extraQuery string) map[string]any {
	must := []any{}
	queryString = strings.TrimSpace(queryString)
	extraQuery = strings.TrimSpace(extraQuery)
	if queryString != "" {
		must = append(must, map[string]any{"query_string": map[string]any{"query": queryString}})
	}
	if extraQuery != "" {
		must = append(must, map[string]any{"query_string": map[string]any{"query": extraQuery}})
	}
	filter := []any{map[string]any{"range": map[string]any{timeField: map[string]any{
		"gte": window.From.Format(time.RFC3339),
		"lte": window.To.Format(time.RFC3339),
	}}}}
	if len(must) == 0 {
		must = append(must, map[string]any{"match_all": map[string]any{}})
	}
	return map[string]any{"bool": map[string]any{"must": must, "filter": filter}}
}

func ParseJSONBody(data []byte) (map[string]any, error) {
	if len(data) == 0 {
		return nil, nil
	}
	var body map[string]any
	if err := json.Unmarshal(data, &body); err != nil {
		return nil, fmt.Errorf("parse json body: %w", err)
	}
	return body, nil
}

func BuildIndexPath(patterns []string, suffix string) string {
	clean := make([]string, 0, len(patterns))
	for _, pattern := range patterns {
		pattern = strings.TrimSpace(pattern)
		if pattern != "" {
			clean = append(clean, pattern)
		}
	}
	path := "/"
	if len(clean) > 0 {
		path += strings.Join(clean, ",")
	}
	if suffix != "" {
		if !strings.HasPrefix(suffix, "/") {
			suffix = "/" + suffix
		}
		path += suffix
	}
	return path
}

func MergeIndexPatterns(explicit []string, selected config.SelectedProfile, targetName string) ([]string, config.Target, error) {
	targetName = strings.TrimSpace(targetName)
	var target config.Target
	if targetName != "" {
		var ok bool
		target, ok = config.ResolveTarget(selected, targetName)
		if !ok {
			return nil, config.Target{}, fmt.Errorf("target %q not found", targetName)
		}
	}
	cleanExplicit := CompactStrings(explicit)
	if len(cleanExplicit) > 0 {
		return cleanExplicit, target, nil
	}
	if len(target.IndexPatterns) > 0 {
		return CompactStrings(target.IndexPatterns), target, nil
	}
	if len(selected.Profile.Defaults.IndexPatterns) > 0 {
		return CompactStrings(selected.Profile.Defaults.IndexPatterns), target, nil
	}
	return nil, target, fmt.Errorf("no index patterns resolved; pass --index, use --target, or configure profile defaults")
}

func ResolveTimeField(explicit string, selected config.SelectedProfile, target config.Target) string {
	if value := strings.TrimSpace(explicit); value != "" {
		return value
	}
	if value := strings.TrimSpace(target.TimeField); value != "" {
		return value
	}
	if value := strings.TrimSpace(selected.Profile.Defaults.TimeField); value != "" {
		return value
	}
	return "@timestamp"
}

func ResolveColumns(explicit string, selected config.SelectedProfile, target config.Target) []string {
	if columns := outfmt.SplitCommaList(explicit); len(columns) > 0 {
		return columns
	}
	if len(target.Columns) > 0 {
		return CompactStrings(target.Columns)
	}
	if len(selected.Profile.Defaults.Columns) > 0 {
		return CompactStrings(selected.Profile.Defaults.Columns)
	}
	levelFields := selected.Profile.Defaults.LevelFields
	if len(levelFields) == 0 {
		levelFields = []string{"level", "levelname", "severity"}
	}
	messageFields := selected.Profile.Defaults.MessageFields
	if len(messageFields) == 0 {
		messageFields = []string{"message", "fields.message", "msg", "log"}
	}
	fallback := []string{ResolveTimeField("", selected, target), levelFields[0], messageFields[0]}
	return CompactStrings(fallback)
}

func CompactStrings(values []string) []string {
	out := make([]string, 0, len(values))
	seen := map[string]struct{}{}
	for _, value := range values {
		value = strings.TrimSpace(value)
		if value == "" {
			continue
		}
		if _, ok := seen[value]; ok {
			continue
		}
		seen[value] = struct{}{}
		out = append(out, value)
	}
	return out
}

func FlattenFields(fieldCaps map[string]any) []map[string]any {
	fieldsSection, _ := fieldCaps["fields"].(map[string]any)
	rows := make([]map[string]any, 0, len(fieldsSection))
	for fieldName, variantsAny := range fieldsSection {
		variants, _ := variantsAny.(map[string]any)
		types := make([]string, 0, len(variants))
		searchable := false
		aggregatable := false
		for typeName, detailAny := range variants {
			types = append(types, typeName)
			detail, _ := detailAny.(map[string]any)
			if value, ok := detail["searchable"].(bool); ok && value {
				searchable = true
			}
			if value, ok := detail["aggregatable"].(bool); ok && value {
				aggregatable = true
			}
		}
		sort.Strings(types)
		rows = append(rows, map[string]any{
			"field":        fieldName,
			"types":        types,
			"searchable":   searchable,
			"aggregatable": aggregatable,
		})
	}
	sort.Slice(rows, func(i, j int) bool {
		return fmt.Sprint(rows[i]["field"]) < fmt.Sprint(rows[j]["field"])
	})
	return rows
}
