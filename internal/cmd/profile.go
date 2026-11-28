package cmd

import (
	"context"
	"fmt"
	"os"
	"sort"

	"github.com/ngutman/esq/internal/client"
	"github.com/ngutman/esq/internal/outfmt"
)

type ProfileCmd struct {
	List ProfileListCmd `cmd:"" help:"List configured profiles"`
	Show ProfileShowCmd `cmd:"" help:"Show one configured profile"`
	Path ProfilePathCmd `cmd:"" help:"Print config file path"`
	Test ProfileTestCmd `cmd:"" help:"Test connectivity using a configured profile"`
}

type ProfileListCmd struct{}

type ProfileShowCmd struct {
	Name string `arg:"" help:"Profile name"`
}

type ProfilePathCmd struct{}

type ProfileTestCmd struct {
	Name string `arg:"" optional:"" help:"Profile name (defaults to selected/default profile)"`
}

func (c *ProfileListCmd) Run(ctx context.Context, flags *RootFlags) error {
	runtime, err := loadRuntime(flags, false)
	if err != nil {
		return err
	}
	names := make([]string, 0, len(runtime.Config.Profiles))
	for name := range runtime.Config.Profiles {
		names = append(names, name)
	}
	sort.Strings(names)
	payload := map[string]any{
		"config_path":     runtime.ConfigPath,
		"config_exists":   runtime.ConfigExists,
		"default_profile": runtime.Config.DefaultProfile,
		"profiles":        names,
	}
	return emit(ctx, payload, func() error {
		if len(names) == 0 {
			_, err := fmt.Fprintln(os.Stdout, "(no profiles configured)")
			return err
		}
		for _, name := range names {
			marker := ""
			if name == runtime.Config.DefaultProfile {
				marker = " (default)"
			}
			if _, err := fmt.Fprintln(os.Stdout, name+marker); err != nil {
				return err
			}
		}
		return nil
	})
}

func (c *ProfileShowCmd) Run(ctx context.Context, flags *RootFlags) error {
	runtime, err := loadRuntime(&RootFlags{Profile: c.Name}, false)
	if err != nil {
		return err
	}
	if runtime.Selected.Name == "" {
		return configErr("no profile selected")
	}
	payload := map[string]any{
		"name":    runtime.Selected.Name,
		"profile": runtime.Selected.Profile.Redacted(),
	}
	return emit(ctx, payload, func() error {
		if outfmt.IsPlain(ctx) {
			_, err := fmt.Fprintln(os.Stdout, runtime.Selected.Name)
			return err
		}
		return emitPrettyJSON(payload)
	})
}

func (c *ProfilePathCmd) Run(ctx context.Context, flags *RootFlags) error {
	runtime, err := loadRuntime(flags, false)
	if err != nil {
		return err
	}
	payload := map[string]any{"config_path": runtime.ConfigPath, "config_exists": runtime.ConfigExists}
	return emit(ctx, payload, func() error {
		_, err := fmt.Fprintln(os.Stdout, runtime.ConfigPath)
		return err
	})
}

func (c *ProfileTestCmd) Run(ctx context.Context, flags *RootFlags) error {
	localFlags := *flags
	if c.Name != "" {
		localFlags.Profile = c.Name
	}
	runtime, err := loadRuntime(&localFlags, true)
	if err != nil {
		return err
	}
	if runtime.Selected.Name == "" {
		return configErr("profile test requires a selected profile")
	}
	info, err := runtime.Client.RootInfo(ctx)
	if err != nil {
		return transportErr("fetch root info: %v", err)
	}
	health, err := runtime.Client.ClusterHealth(ctx)
	if err != nil {
		return transportErr("fetch cluster health: %v", err)
	}
	engine := client.DetectEngine(info)
	payload := map[string]any{
		"profile":      runtime.Selected.Name,
		"endpoint":     runtime.Endpoint,
		"engine":       engine.Engine,
		"version":      engine.Version,
		"cluster_name": coalesceString(info.ClusterName, info.Name),
		"health":       health,
	}
	return emit(ctx, payload, func() error {
		return printKeyValue(ctx, [][2]string{
			{"profile", runtime.Selected.Name},
			{"endpoint", runtime.Endpoint},
			{"engine", engine.Engine},
			{"version", engine.Version},
			{"cluster_name", coalesceString(info.ClusterName, info.Name)},
			{"status", compactValue(health["status"])},
		})
	})
}

func coalesceString(values ...string) string {
	for _, value := range values {
		if value != "" {
			return value
		}
	}
	return ""
}
