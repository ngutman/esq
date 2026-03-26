package cmd

import (
	"context"
	"fmt"
	"os"
	"reflect"
	"sort"
	"strings"

	"github.com/alecthomas/kong"
	"github.com/ngutman/esq/internal/outfmt"
)

type SchemaCmd struct {
	Command       []string `arg:"" optional:"" name:"command" help:"Optional command path to describe, e.g. search or profile test"`
	IncludeHidden bool     `name:"include-hidden" help:"Include hidden commands and flags"`
}

type schemaDoc struct {
	SchemaVersion int         `json:"schema_version"`
	Build         string      `json:"build"`
	Command       *schemaNode `json:"command"`
}

type schemaNode struct {
	Type        string        `json:"type"`
	Name        string        `json:"name"`
	Aliases     []string      `json:"aliases,omitempty"`
	Help        string        `json:"help,omitempty"`
	Path        string        `json:"path"`
	Usage       string        `json:"usage,omitempty"`
	Hidden      bool          `json:"hidden,omitempty"`
	DefaultCmd  string        `json:"default_cmd,omitempty"`
	Flags       []schemaFlag  `json:"flags,omitempty"`
	Positionals []schemaArg   `json:"positionals,omitempty"`
	Subcommands []*schemaNode `json:"subcommands,omitempty"`
}

type schemaFlag struct {
	Name       string   `json:"name"`
	Aliases    []string `json:"aliases,omitempty"`
	Short      string   `json:"short,omitempty"`
	Help       string   `json:"help,omitempty"`
	Type       string   `json:"type"`
	Required   bool     `json:"required,omitempty"`
	Default    string   `json:"default,omitempty"`
	HasDefault bool     `json:"has_default,omitempty"`
	Enum       []string `json:"enum,omitempty"`
	Hidden     bool     `json:"hidden,omitempty"`
	Envs       []string `json:"envs,omitempty"`
}

type schemaArg struct {
	Name       string   `json:"name"`
	Help       string   `json:"help,omitempty"`
	Type       string   `json:"type"`
	Required   bool     `json:"required,omitempty"`
	Default    string   `json:"default,omitempty"`
	HasDefault bool     `json:"has_default,omitempty"`
	Enum       []string `json:"enum,omitempty"`
}

func (c *SchemaCmd) Run(ctx context.Context, kctx *kong.Context) error {
	ctx = outfmt.WithJSONTransform(ctx, outfmt.JSONTransform{})
	root := kctx.Model.Node
	node := root
	if len(c.Command) > 0 {
		found, err := findCommandNode(root, splitCommandPath(c.Command))
		if err != nil {
			return err
		}
		node = found
	}
	doc := schemaDoc{
		SchemaVersion: 1,
		Build:         VersionString(),
		Command:       buildSchemaNode(node, !c.IncludeHidden),
	}
	return outfmt.WriteJSON(ctx, os.Stdout, doc)
}

func splitCommandPath(parts []string) []string {
	out := make([]string, 0, len(parts))
	for _, part := range parts {
		for _, token := range strings.Fields(strings.TrimSpace(part)) {
			if token != "" {
				out = append(out, token)
			}
		}
	}
	return out
}

func findCommandNode(root *kong.Node, path []string) (*kong.Node, error) {
	current := root
	for _, token := range path {
		next := findChildCommand(current, token)
		if next == nil {
			return nil, usagef("unknown command %q under %q", token, strings.TrimSpace(current.FullPath()))
		}
		current = next
	}
	return current, nil
}

func findChildCommand(parent *kong.Node, token string) *kong.Node {
	token = strings.ToLower(strings.TrimSpace(token))
	for _, child := range parent.Children {
		if child == nil || child.Type != kong.CommandNode {
			continue
		}
		if strings.ToLower(child.Name) == token {
			return child
		}
		for _, alias := range child.Aliases {
			if strings.ToLower(strings.TrimSpace(alias)) == token {
				return child
			}
		}
	}
	return nil
}

func buildSchemaNode(node *kong.Node, hide bool) *schemaNode {
	if node == nil {
		return nil
	}
	out := &schemaNode{
		Type:    schemaNodeType(node),
		Name:    node.Name,
		Aliases: sortedStrings(node.Aliases),
		Help:    strings.TrimSpace(node.Help),
		Path:    strings.TrimSpace(node.FullPath()),
		Usage:   strings.TrimSpace(node.Summary()),
		Hidden:  node.Hidden,
	}
	if node.DefaultCmd != nil {
		out.DefaultCmd = node.DefaultCmd.Name
	}
	out.Flags = schemaFlags(node, hide)
	out.Positionals = schemaPositionals(node)
	children := make([]*kong.Node, 0, len(node.Children))
	for _, child := range node.Children {
		if child == nil || child.Type != kong.CommandNode {
			continue
		}
		if hide && child.Hidden {
			continue
		}
		children = append(children, child)
	}
	sort.Slice(children, func(i, j int) bool { return children[i].Name < children[j].Name })
	for _, child := range children {
		out.Subcommands = append(out.Subcommands, buildSchemaNode(child, hide))
	}
	return out
}

func schemaNodeType(node *kong.Node) string {
	if node == nil {
		return ""
	}
	switch node.Type {
	case kong.ApplicationNode:
		return "application"
	case kong.CommandNode:
		return "command"
	case kong.ArgumentNode:
		return "argument"
	default:
		return "unknown"
	}
}

func schemaFlags(node *kong.Node, hide bool) []schemaFlag {
	out := []schemaFlag{}
	for _, group := range node.AllFlags(hide) {
		for _, flag := range group {
			if flag == nil {
				continue
			}
			entry := schemaFlag{
				Name:       flag.Name,
				Aliases:    sortedStrings(flag.Aliases),
				Short:      shortFlag(flag.Short),
				Help:       strings.TrimSpace(flag.Help),
				Type:       typeString(flag.Target),
				Required:   flag.Required,
				Default:    strings.TrimSpace(flag.Default),
				HasDefault: flag.HasDefault,
				Enum:       splitEnum(flag.Enum),
				Hidden:     flag.Hidden,
				Envs:       sortedStrings(flag.Envs),
			}
			out = append(out, entry)
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Name < out[j].Name })
	return out
}

func schemaPositionals(node *kong.Node) []schemaArg {
	out := []schemaArg{}
	for _, arg := range node.Positional {
		if arg == nil {
			continue
		}
		out = append(out, schemaArg{
			Name:       arg.Name,
			Help:       strings.TrimSpace(arg.Help),
			Type:       typeString(arg.Target),
			Required:   arg.Required,
			Default:    strings.TrimSpace(arg.Default),
			HasDefault: arg.HasDefault,
			Enum:       splitEnum(arg.Enum),
		})
	}
	return out
}

func sortedStrings(values []string) []string {
	copyValues := append([]string(nil), values...)
	sort.Strings(copyValues)
	return copyValues
}

func splitEnum(value string) []string {
	if strings.TrimSpace(value) == "" {
		return nil
	}
	parts := strings.Split(value, ",")
	out := make([]string, 0, len(parts))
	for _, part := range parts {
		part = strings.TrimSpace(part)
		if part != "" {
			out = append(out, part)
		}
	}
	sort.Strings(out)
	return out
}

func shortFlag(value rune) string {
	if value == 0 {
		return ""
	}
	return fmt.Sprintf("-%c", value)
}

func typeString(value any) string {
	if value == nil {
		return ""
	}
	typeOf := reflect.TypeOf(value)
	for typeOf.Kind() == reflect.Pointer {
		typeOf = typeOf.Elem()
	}
	return typeOf.String()
}
