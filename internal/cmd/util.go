package cmd

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"regexp"
	"strings"

	"github.com/ngutman/esq/internal/client"
	"github.com/ngutman/esq/internal/config"
	"github.com/ngutman/esq/internal/outfmt"
)

var ansiPattern = regexp.MustCompile(`\x1b\[[0-9;]*[A-Za-z]`)

type runtimeEnv struct {
	Config        config.File
	ConfigPath    string
	ConfigExists  bool
	Selected      config.SelectedProfile
	Endpoint      string
	ResolvedAuth  config.Auth
	Client        *client.Client
	Engine        string
	EngineVersion string
}

func loadRuntime(flags *RootFlags, requireClient bool) (*runtimeEnv, error) {
	cfg, cfgPath, err := config.ReadConfig()
	if err != nil {
		return nil, configErr("load config: %v", err)
	}
	selected, err := config.ResolveSelectedProfile(cfg, flags.Profile)
	if err != nil {
		return nil, configErr("resolve profile: %v", err)
	}
	endpoint := config.ResolveEndpoint(flags.Endpoint, selected)
	resolvedAuth := config.ResolveAuth(selected)
	state := &runtimeEnv{
		Config:       cfg,
		ConfigPath:   cfgPath,
		ConfigExists: config.ConfigExists(cfgPath),
		Selected:     selected,
		Endpoint:     endpoint,
		ResolvedAuth: resolvedAuth,
	}
	if !requireClient {
		return state, nil
	}
	cli, err := client.New(endpoint, resolvedAuth)
	if err != nil {
		return nil, configErr("init client: %v", err)
	}
	state.Client = cli
	return state, nil
}

func emit(ctx context.Context, data any, human func() error) error {
	if outfmt.IsJSON(ctx) {
		return outfmt.WriteJSON(ctx, os.Stdout, data)
	}
	return human()
}

func emitPrettyJSON(value any) error {
	encoder := json.NewEncoder(os.Stdout)
	encoder.SetEscapeHTML(false)
	encoder.SetIndent("", "  ")
	return encoder.Encode(value)
}

func printKeyValue(ctx context.Context, pairs [][2]string) error {
	tw, flush := outfmt.TableWriter(ctx, os.Stdout)
	defer flush()
	for _, pair := range pairs {
		if _, err := fmt.Fprintf(tw, "%s\t%s\n", pair[0], pair[1]); err != nil {
			return err
		}
	}
	return nil
}

func compactValue(value any) string {
	switch typed := value.(type) {
	case nil:
		return ""
	case string:
		return sanitizeCell(typed)
	case []any:
		parts := make([]string, 0, len(typed))
		for _, item := range typed {
			parts = append(parts, compactValue(item))
		}
		return strings.Join(parts, ",")
	default:
		return sanitizeCell(fmt.Sprint(typed))
	}
}

func sanitizeCell(value string) string {
	value = ansiPattern.ReplaceAllString(value, "")
	value = strings.ReplaceAll(value, "\t", " ")
	value = strings.ReplaceAll(value, "\n", " ")
	value = strings.ReplaceAll(value, "\r", " ")
	return strings.TrimSpace(value)
}

func renderHitsTable(ctx context.Context, hits []map[string]any, columns []string) error {
	tw, flush := outfmt.TableWriter(ctx, os.Stdout)
	defer flush()
	if _, err := fmt.Fprintln(tw, strings.Join(columns, "\t")); err != nil {
		return err
	}
	for _, hit := range hits {
		source, _ := hit["_source"].(map[string]any)
		row := make([]string, 0, len(columns))
		for _, column := range columns {
			if column == "_id" {
				row = append(row, compactValue(hit["_id"]))
				continue
			}
			if column == "_index" {
				row = append(row, compactValue(hit["_index"]))
				continue
			}
			value, ok := outfmt.GetAtPath(source, column)
			if !ok {
				value, ok = outfmt.GetAtPath(hit, column)
			}
			row = append(row, compactValue(value))
		}
		if _, err := fmt.Fprintln(tw, strings.Join(row, "\t")); err != nil {
			return err
		}
	}
	return nil
}

func totalHitsValue(response map[string]any) int64 {
	hitsSection, _ := response["hits"].(map[string]any)
	totalAny := hitsSection["total"]
	switch typed := totalAny.(type) {
	case map[string]any:
		switch value := typed["value"].(type) {
		case float64:
			return int64(value)
		case int64:
			return value
		case int:
			return int64(value)
		}
	case float64:
		return int64(typed)
	}
	return 0
}

func searchHits(response map[string]any) []map[string]any {
	hitsSection, _ := response["hits"].(map[string]any)
	rawHits, _ := hitsSection["hits"].([]any)
	out := make([]map[string]any, 0, len(rawHits))
	for _, item := range rawHits {
		if hit, ok := item.(map[string]any); ok {
			out = append(out, hit)
		}
	}
	return out
}
