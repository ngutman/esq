package cmd

import (
	"context"

	"github.com/ngutman/esq/internal/client"
)

type DoctorCmd struct{}

func (c *DoctorCmd) Run(ctx context.Context, flags *RootFlags) error {
	runtime, err := loadRuntime(flags, true)
	if err != nil {
		return err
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
		"config_path":      runtime.ConfigPath,
		"config_exists":    runtime.ConfigExists,
		"selected_profile": runtime.Selected.Name,
		"endpoint":         runtime.Endpoint,
		"engine":           engine.Engine,
		"version":          engine.Version,
		"cluster_name":     coalesceString(info.ClusterName, info.Name),
		"health":           health,
		"auth_type":        runtime.ResolvedAuth.Type,
	}
	return emit(ctx, payload, func() error {
		return printKeyValue(ctx, [][2]string{
			{"config_path", runtime.ConfigPath},
			{"config_exists", compactValue(runtime.ConfigExists)},
			{"selected_profile", runtime.Selected.Name},
			{"endpoint", runtime.Endpoint},
			{"auth_type", runtime.ResolvedAuth.Type},
			{"engine", engine.Engine},
			{"version", engine.Version},
			{"cluster_name", coalesceString(info.ClusterName, info.Name)},
			{"status", compactValue(health["status"])},
		})
	})
}
