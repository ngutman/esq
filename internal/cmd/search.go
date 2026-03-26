package cmd

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"strings"

	"github.com/ngutman/esq/internal/outfmt"
	"github.com/ngutman/esq/internal/query"
)

type SearchCmd struct {
	Query     string   `arg:"" optional:"" name:"query" help:"query_string query"`
	QueryFlag string   `name:"query" short:"q" help:"query_string query (alternative to positional arg)"`
	Index     []string `name:"index" short:"i" help:"Index pattern to search (repeatable)"`
	Target    string   `help:"Target name from selected profile"`
	From      string   `help:"Start timestamp (RFC3339)"`
	To        string   `help:"End timestamp (RFC3339)"`
	Last      string   `help:"Relative lookback duration like 30m, 4h, 24h" default:"1h"`
	Size      int      `help:"Number of hits to return" default:"50"`
	Sort      string   `help:"Sort order for time field" enum:"asc,desc" default:"desc"`
	TimeField string   `name:"time-field" help:"Override time field"`
	Columns   string   `help:"Comma-separated fields to render in human output"`
	Source    string   `help:"Comma-separated _source fields to request"`
	Body      string   `help:"Inline JSON body or @path/to/file.json"`
}

type SampleCmd struct {
	Query     string   `arg:"" optional:"" name:"query" help:"query_string query"`
	QueryFlag string   `name:"query" short:"q" help:"query_string query (alternative to positional arg)"`
	Index     []string `name:"index" short:"i" help:"Index pattern to sample (repeatable)"`
	Target    string   `help:"Target name from selected profile"`
	From      string   `help:"Start timestamp (RFC3339)"`
	To        string   `help:"End timestamp (RFC3339)"`
	Last      string   `help:"Relative lookback duration like 30m, 4h, 24h" default:"1h"`
	Size      int      `help:"Number of sample hits to return" default:"3"`
	Sort      string   `help:"Sort order for time field" enum:"asc,desc" default:"desc"`
	TimeField string   `name:"time-field" help:"Override time field"`
	Columns   string   `help:"Comma-separated fields to render in human output"`
	Source    string   `help:"Comma-separated _source fields to request"`
	Body      string   `help:"Inline JSON body or @path/to/file.json"`
}

type CountCmd struct {
	Query     string   `arg:"" optional:"" name:"query" help:"query_string query"`
	QueryFlag string   `name:"query" short:"q" help:"query_string query (alternative to positional arg)"`
	Index     []string `name:"index" short:"i" help:"Index pattern to count (repeatable)"`
	Target    string   `help:"Target name from selected profile"`
	From      string   `help:"Start timestamp (RFC3339)"`
	To        string   `help:"End timestamp (RFC3339)"`
	Last      string   `help:"Relative lookback duration like 30m, 4h, 24h" default:"1h"`
	TimeField string   `name:"time-field" help:"Override time field"`
	Body      string   `help:"Inline JSON body or @path/to/file.json"`
}

type RawCmd struct {
	Method string `arg:"" help:"HTTP method" enum:"GET,POST,PUT,PATCH,DELETE,HEAD"`
	Path   string `arg:"" help:"Request path, e.g. /_cluster/health or /logs-*/_search"`
	Body   string `help:"Inline JSON body or @path/to/file.json"`
}

func (c *SearchCmd) Run(ctx context.Context, flags *RootFlags) error {
	return runSearchLike(ctx, flags, searchRequest{
		queryArg:  c.Query,
		queryFlag: c.QueryFlag,
		index:     c.Index,
		target:    c.Target,
		from:      c.From,
		to:        c.To,
		last:      c.Last,
		size:      c.Size,
		sort:      c.Sort,
		timeField: c.TimeField,
		columns:   c.Columns,
		source:    c.Source,
		body:      c.Body,
		command:   "search",
	})
}

func (c *SampleCmd) Run(ctx context.Context, flags *RootFlags) error {
	return runSearchLike(ctx, flags, searchRequest{
		queryArg:  c.Query,
		queryFlag: c.QueryFlag,
		index:     c.Index,
		target:    c.Target,
		from:      c.From,
		to:        c.To,
		last:      c.Last,
		size:      c.Size,
		sort:      c.Sort,
		timeField: c.TimeField,
		columns:   c.Columns,
		source:    c.Source,
		body:      c.Body,
		command:   "sample",
	})
}

func (c *CountCmd) Run(ctx context.Context, flags *RootFlags) error {
	runtime, err := loadRuntime(flags, true)
	if err != nil {
		return err
	}
	patterns, target, err := query.MergeIndexPatterns(c.Index, runtime.Selected, c.Target)
	if err != nil {
		return configErr("resolve indices: %v", err)
	}
	timeField := query.ResolveTimeField(c.TimeField, runtime.Selected, target)
	window, err := query.ResolveWindow(c.Last, c.From, c.To)
	if err != nil {
		return usagef("resolve time window: %v", err)
	}
	queryString, err := resolveQueryArg(c.Query, c.QueryFlag)
	if err != nil {
		return err
	}
	var body any
	if strings.TrimSpace(c.Body) != "" {
		data, err := query.ReadInlineOrFile(c.Body)
		if err != nil {
			return usagef("read --body: %v", err)
		}
		body, err = query.ParseJSONBody(data)
		if err != nil {
			return parseErr("%v", err)
		}
	} else {
		body = query.BuildCountBody(queryString, window, timeField, target.Query)
	}
	payload, _, err := runtime.Client.Do(ctx, http.MethodPost, query.BuildIndexPath(patterns, "/_count"), body)
	if err != nil {
		return apiErr("count request failed: %v", err)
	}
	var response map[string]any
	if err := json.Unmarshal(payload, &response); err != nil {
		return parseErr("decode count response: %v", err)
	}
	data := map[string]any{
		"profile": runtime.Selected.Name,
		"engine":  coalesceString(runtime.Selected.Profile.Engine, "auto"),
		"query": map[string]any{
			"index_patterns": patterns,
			"from":           window.From.Format(timeLayout()),
			"to":             window.To.Format(timeLayout()),
			"time_field":     timeField,
			"query_string":   queryString,
		},
		"count": response["count"],
	}
	return emit(ctx, data, func() error {
		_, err := fmt.Fprintln(os.Stdout, compactValue(response["count"]))
		return err
	})
}

func (c *RawCmd) Run(ctx context.Context, flags *RootFlags) error {
	runtime, err := loadRuntime(flags, true)
	if err != nil {
		return err
	}
	body, err := query.ReadInlineOrFile(c.Body)
	if err != nil {
		return usagef("read --body: %v", err)
	}
	payload, status, err := runtime.Client.Do(ctx, strings.ToUpper(c.Method), c.Path, body)
	if err != nil {
		return apiErr("raw request failed: %v", err)
	}
	var decoded any
	if json.Unmarshal(payload, &decoded) == nil {
		return emit(ctx, map[string]any{"status": status, "result": decoded}, func() error {
			return emitPrettyJSON(decoded)
		})
	}
	return emit(ctx, map[string]any{"status": status, "body": string(payload)}, func() error {
		_, writeErr := os.Stdout.Write(payload)
		if writeErr != nil {
			return writeErr
		}
		if len(payload) == 0 || payload[len(payload)-1] != '\n' {
			_, writeErr = fmt.Fprintln(os.Stdout)
		}
		return writeErr
	})
}

type searchRequest struct {
	queryArg  string
	queryFlag string
	index     []string
	target    string
	from      string
	to        string
	last      string
	size      int
	sort      string
	timeField string
	columns   string
	source    string
	body      string
	command   string
}

func runSearchLike(ctx context.Context, flags *RootFlags, request searchRequest) error {
	runtime, err := loadRuntime(flags, true)
	if err != nil {
		return err
	}
	patterns, target, err := query.MergeIndexPatterns(request.index, runtime.Selected, request.target)
	if err != nil {
		return configErr("resolve indices: %v", err)
	}
	timeField := query.ResolveTimeField(request.timeField, runtime.Selected, target)
	window, err := query.ResolveWindow(request.last, request.from, request.to)
	if err != nil {
		return usagef("resolve time window: %v", err)
	}
	queryString, err := resolveQueryArg(request.queryArg, request.queryFlag)
	if err != nil {
		return err
	}
	var body any
	if strings.TrimSpace(request.body) != "" {
		data, err := query.ReadInlineOrFile(request.body)
		if err != nil {
			return usagef("read --body: %v", err)
		}
		body, err = query.ParseJSONBody(data)
		if err != nil {
			return parseErr("%v", err)
		}
	} else {
		sourceFields := outfmt.SplitCommaList(request.source)
		if len(sourceFields) == 0 {
			sourceFields = query.ResolveColumns(request.columns, runtime.Selected, target)
		}
		body = query.BuildSearchBody(queryString, window, timeField, request.size, request.sort, sourceFields, target.Query)
	}
	payload, _, err := runtime.Client.Do(ctx, http.MethodPost, query.BuildIndexPath(patterns, "/_search"), body)
	if err != nil {
		return apiErr("search request failed: %v", err)
	}
	var response map[string]any
	if err := json.Unmarshal(payload, &response); err != nil {
		return parseErr("decode search response: %v", err)
	}
	hits := searchHits(response)
	columns := query.ResolveColumns(request.columns, runtime.Selected, target)
	result := map[string]any{
		"profile": runtime.Selected.Name,
		"engine":  coalesceString(runtime.Selected.Profile.Engine, "auto"),
		"query": map[string]any{
			"command":        request.command,
			"index_patterns": patterns,
			"from":           window.From.Format(timeLayout()),
			"to":             window.To.Format(timeLayout()),
			"time_field":     timeField,
			"query_string":   queryString,
			"sort":           request.sort,
			"size":           request.size,
		},
		"meta": map[string]any{
			"took_ms":  response["took"],
			"total":    totalHitsValue(response),
			"returned": len(hits),
		},
		"results": hits,
	}
	return emit(ctx, result, func() error {
		if len(hits) == 0 {
			_, err := fmt.Fprintln(os.Stdout, "(no results)")
			return err
		}
		return renderHitsTable(ctx, hits, columns)
	})
}

func resolveQueryArg(arg string, flag string) (string, error) {
	arg = strings.TrimSpace(arg)
	flag = strings.TrimSpace(flag)
	if arg != "" && flag != "" && arg != flag {
		return "", usagef("provide either positional query or --query, not both")
	}
	if flag != "" {
		return flag, nil
	}
	return arg, nil
}

func timeLayout() string {
	return "2006-01-02T15:04:05Z07:00"
}
