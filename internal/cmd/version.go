package cmd

import (
	"context"
	"fmt"
	"os"

	"github.com/ngutman/esq/internal/outfmt"
)

type VersionCmd struct{}

func (c *VersionCmd) Run(ctx context.Context) error {
	payload := map[string]any{
		"version": version,
		"commit":  commit,
		"date":    date,
		"build":   VersionString(),
	}
	return emit(ctx, payload, func() error {
		if outfmt.IsPlain(ctx) {
			_, err := fmt.Fprintln(os.Stdout, VersionString())
			return err
		}
		return printKeyValue(ctx, [][2]string{{"version", version}, {"commit", commit}, {"date", date}, {"build", VersionString()}})
	})
}
