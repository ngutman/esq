package cmd

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"os"
	"sort"
	"strings"

	"github.com/ngutman/esq/internal/outfmt"
	"github.com/ngutman/esq/internal/query"
)

type IndicesCmd struct {
	List IndicesListCmd `cmd:"" help:"List indices"`
}

type IndicesListCmd struct {
	Index []string `name:"index" short:"i" help:"Optional index pattern filter (repeatable)"`
}

type FieldsCmd struct {
	List FieldsListCmd `cmd:"" help:"List fields using _field_caps"`
}

type FieldsListCmd struct {
	Index  []string `name:"index" short:"i" help:"Index pattern (repeatable)"`
	Target string   `help:"Target name from selected profile"`
}

type MappingsCmd struct {
	Get MappingsGetCmd `cmd:"" help:"Get mappings for indices"`
}

type MappingsGetCmd struct {
	Index  []string `name:"index" short:"i" help:"Index pattern (repeatable)"`
	Target string   `help:"Target name from selected profile"`
}

type TargetCmd struct {
	List TargetListCmd `cmd:"" help:"List targets in the selected profile"`
	Show TargetShowCmd `cmd:"" help:"Show one target from the selected profile"`
}

type TargetListCmd struct{}

type TargetShowCmd struct {
	Name string `arg:"" help:"Target name"`
}

func (c *IndicesListCmd) Run(ctx context.Context, flags *RootFlags) error {
	runtime, err := loadRuntime(flags, true)
	if err != nil {
		return err
	}
	path := "/_cat/indices?format=json&expand_wildcards=all"
	patterns := query.CompactStrings(c.Index)
	if len(patterns) > 0 {
		path = "/_cat/indices/" + url.PathEscape(strings.Join(patterns, ",")) + "?format=json&expand_wildcards=all"
	}
	payload, _, err := runtime.Client.Do(ctx, http.MethodGet, path, nil)
	if err != nil {
		return apiErr("list indices failed: %v", err)
	}
	var response []map[string]any
	if err := json.Unmarshal(payload, &response); err != nil {
		return parseErr("decode indices response: %v", err)
	}
	return emit(ctx, map[string]any{"indices": response}, func() error {
		if len(response) == 0 {
			_, err := fmt.Fprintln(os.Stdout, "(no indices)")
			return err
		}
		return renderIndices(ctx, response)
	})
}

func (c *FieldsListCmd) Run(ctx context.Context, flags *RootFlags) error {
	runtime, err := loadRuntime(flags, true)
	if err != nil {
		return err
	}
	patterns, _, err := query.MergeIndexPatterns(c.Index, runtime.Selected, c.Target)
	if err != nil {
		return configErr("resolve indices: %v", err)
	}
	path := query.BuildIndexPath(patterns, "/_field_caps?fields=*")
	payload, _, err := runtime.Client.Do(ctx, http.MethodPost, path, map[string]any{})
	if err != nil {
		return apiErr("field caps failed: %v", err)
	}
	var response map[string]any
	if err := json.Unmarshal(payload, &response); err != nil {
		return parseErr("decode field caps response: %v", err)
	}
	rows := query.FlattenFields(response)
	return emit(ctx, map[string]any{"fields": rows}, func() error {
		if len(rows) == 0 {
			_, err := fmt.Fprintln(os.Stdout, "(no fields)")
			return err
		}
		return renderFields(ctx, rows)
	})
}

func (c *MappingsGetCmd) Run(ctx context.Context, flags *RootFlags) error {
	runtime, err := loadRuntime(flags, true)
	if err != nil {
		return err
	}
	patterns, _, err := query.MergeIndexPatterns(c.Index, runtime.Selected, c.Target)
	if err != nil {
		return configErr("resolve indices: %v", err)
	}
	payload, _, err := runtime.Client.Do(ctx, http.MethodGet, query.BuildIndexPath(patterns, "/_mapping"), nil)
	if err != nil {
		return apiErr("get mappings failed: %v", err)
	}
	var response any
	if err := json.Unmarshal(payload, &response); err != nil {
		return parseErr("decode mappings response: %v", err)
	}
	return emit(ctx, map[string]any{"mappings": response}, func() error {
		return emitPrettyJSON(response)
	})
}

func (c *TargetListCmd) Run(ctx context.Context, flags *RootFlags) error {
	runtime, err := loadRuntime(flags, false)
	if err != nil {
		return err
	}
	names := make([]string, 0, len(runtime.Selected.Profile.Targets))
	for name := range runtime.Selected.Profile.Targets {
		names = append(names, name)
	}
	sort.Strings(names)
	payload := map[string]any{"profile": runtime.Selected.Name, "targets": names}
	return emit(ctx, payload, func() error {
		if len(names) == 0 {
			_, err := fmt.Fprintln(os.Stdout, "(no targets)")
			return err
		}
		for _, name := range names {
			if _, err := fmt.Fprintln(os.Stdout, name); err != nil {
				return err
			}
		}
		return nil
	})
}

func (c *TargetShowCmd) Run(ctx context.Context, flags *RootFlags) error {
	runtime, err := loadRuntime(flags, false)
	if err != nil {
		return err
	}
	target, ok := runtime.Selected.Profile.Targets[c.Name]
	if !ok {
		return configErr("target %q not found", c.Name)
	}
	payload := map[string]any{"profile": runtime.Selected.Name, "name": c.Name, "target": target}
	return emit(ctx, payload, func() error {
		return emitPrettyJSON(payload)
	})
}

func renderIndices(ctx context.Context, rows []map[string]any) error {
	columns := []string{"health", "status", "index", "docs.count", "store.size"}
	tw, flush := outfmt.TableWriter(ctx, os.Stdout)
	defer flush()
	if _, err := fmt.Fprintln(tw, strings.Join(columns, "\t")); err != nil {
		return err
	}
	for _, row := range rows {
		values := make([]string, 0, len(columns))
		for _, column := range columns {
			values = append(values, compactValue(row[column]))
		}
		if _, err := fmt.Fprintln(tw, strings.Join(values, "\t")); err != nil {
			return err
		}
	}
	return nil
}

func renderFields(ctx context.Context, rows []map[string]any) error {
	columns := []string{"field", "types", "searchable", "aggregatable"}
	tw, flush := outfmt.TableWriter(ctx, os.Stdout)
	defer flush()
	if _, err := fmt.Fprintln(tw, strings.Join(columns, "\t")); err != nil {
		return err
	}
	for _, row := range rows {
		values := make([]string, 0, len(columns))
		for _, column := range columns {
			values = append(values, compactValue(row[column]))
		}
		if _, err := fmt.Fprintln(tw, strings.Join(values, "\t")); err != nil {
			return err
		}
	}
	return nil
}
