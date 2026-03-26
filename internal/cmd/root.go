package cmd

import (
	"context"
	"fmt"
	"os"
	"strings"

	"github.com/alecthomas/kong"

	"github.com/ngutman/esq/internal/outfmt"
)

var (
	version = "dev"
	commit  = ""
	date    = ""
)

type RootFlags struct {
	Profile     string `help:"Profile name from config" short:"p"`
	Endpoint    string `help:"Override cluster endpoint URL" env:"ESQ_ENDPOINT"`
	Color       string `help:"Color output: auto|always|never" default:"auto" enum:"auto,always,never"`
	JSON        bool   `help:"Output JSON to stdout" short:"j" aliases:"machine"`
	Plain       bool   `help:"Output stable parseable text to stdout" aliases:"tsv"`
	ResultsOnly bool   `name:"results-only" help:"In JSON mode, emit only primary result data where possible"`
	Select      string `help:"In JSON mode, select comma-separated fields" aliases:"pick,project"`
	NoInput     bool   `help:"Never prompt; fail instead"`
	Verbose     bool   `help:"Enable verbose logging" short:"v"`
}

type CLI struct {
	RootFlags `embed:""`

	Version kong.VersionFlag `help:"Print version and exit"`

	Profile    ProfileCmd  `cmd:"" help:"Inspect configured profiles"`
	Doctor     DoctorCmd   `cmd:"" help:"Validate config, auth, connectivity, and engine detection"`
	Search     SearchCmd   `cmd:"" help:"Search logs/documents using query_string or raw body"`
	Sample     SampleCmd   `cmd:"" help:"Fetch one or a few sample documents"`
	Count      CountCmd    `cmd:"" help:"Count matching documents"`
	Raw        RawCmd      `cmd:"" help:"Run an arbitrary HTTP request against the cluster"`
	Indices    IndicesCmd  `cmd:"" aliases:"index" help:"Index discovery helpers"`
	Fields     FieldsCmd   `cmd:"" aliases:"field" help:"Field discovery helpers"`
	Mappings   MappingsCmd `cmd:"" aliases:"mapping" help:"Mapping inspection helpers"`
	Target     TargetCmd   `cmd:"" help:"Inspect configured targets in the selected profile"`
	Schema     SchemaCmd   `cmd:"" help:"Machine-readable command schema"`
	VersionCmd VersionCmd  `cmd:"" name:"version" help:"Print version/build info"`
}

func Execute(args []string) error {
	if len(args) == 0 {
		args = []string{"--help"}
	}
	parser, cli, err := newParser()
	if err != nil {
		return err
	}
	kctx, err := parser.Parse(args)
	if err != nil {
		wrapped := usagef("%v", err)
		_, _ = fmt.Fprintln(os.Stderr, wrapped.Error())
		return wrapped
	}
	mode, err := outfmt.FromFlags(cli.JSON, cli.Plain)
	if err != nil {
		wrapped := usagef("%v", err)
		_, _ = fmt.Fprintln(os.Stderr, wrapped.Error())
		return wrapped
	}
	ctx := context.Background()
	ctx = outfmt.WithMode(ctx, mode)
	ctx = outfmt.WithJSONTransform(ctx, outfmt.JSONTransform{
		ResultsOnly: cli.ResultsOnly,
		Select:      outfmt.SplitCommaList(cli.Select),
	})
	kctx.BindTo(ctx, (*context.Context)(nil))
	kctx.Bind(&cli.RootFlags)
	if err := kctx.Run(); err != nil {
		if strings.TrimSpace(err.Error()) != "" {
			_, _ = fmt.Fprintln(os.Stderr, err.Error())
		}
		return err
	}
	return nil
}

func newParser() (*kong.Kong, *CLI, error) {
	cli := &CLI{}
	parser, err := kong.New(
		cli,
		kong.Name("esq"),
		kong.Description("Generic CLI for querying Elasticsearch/OpenSearch-compatible stacks"),
		kong.Vars(map[string]string{
			"version": VersionString(),
		}),
		kong.Writers(os.Stdout, os.Stderr),
	)
	if err != nil {
		return nil, nil, err
	}
	return parser, cli, nil
}

func VersionString() string {
	parts := []string{version}
	if commit != "" {
		parts = append(parts, commit)
	}
	if date != "" {
		parts = append(parts, date)
	}
	return strings.Join(parts, " ")
}
