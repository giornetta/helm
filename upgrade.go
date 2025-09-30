package helm

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	"helm.sh/helm/v3/pkg/action"
	"helm.sh/helm/v3/pkg/chart/loader"
	"helm.sh/helm/v3/pkg/release"
)

// UpgradeOptions holds options for upgrading a Helm chart
type UpgradeOptions struct {
	ReleaseName  string
	ChartName    string
	ChartVersion string
	Values       map[string]interface{}
	Wait         bool
	Timeout      time.Duration
	// Install if release doesn't exist
	Install bool
	DryRun  bool
}

// Upgrade upgrades a Helm release
func (c *Client) Upgrade(ctx context.Context, options UpgradeOptions) (*release.Release, error) {
	c.logger.Info("Upgrading Helm release",
		slog.String("name", options.ReleaseName),
		slog.String("chart_name", options.ChartName),
		slog.String("chart_version", options.ChartName),
		slog.Bool("dry_run", options.DryRun))

	up := action.NewUpgrade(c.actionConfig)

	up.Namespace = c.settings.Namespace()

	up.Version = options.ChartVersion

	// Miscellaneous settings
	up.Wait = options.Wait
	up.Timeout = options.Timeout
	up.Install = options.Install
	up.DryRun = options.DryRun

	// Load the chart
	c.logger.Debug("Locating chart",
		slog.String("name", options.ChartName))
	chartPath, err := up.LocateChart(options.ChartName, c.settings)
	if err != nil {
		c.logger.Error("Failed to locate chart",
			slog.String("name", options.ChartName),
			slog.String("error", err.Error()))
		return nil, fmt.Errorf("could not locate chart: %w", err)
	}

	chart, err := loader.Load(chartPath)
	if err != nil {
		c.logger.Error("Failed to load chart",
			slog.String("path", chartPath),
			slog.String("error", err.Error()))
		return nil, fmt.Errorf("could not load chart: %w", err)
	}

	// Validate chart
	if err := chart.Validate(); err != nil {
		c.logger.Error("Failed to validate chart",
			slog.String("error", err.Error()))
		return nil, fmt.Errorf("could not validate chart: %w", err)
	}

	// Upgrade the release
	release, err := up.RunWithContext(ctx, options.ReleaseName, chart, options.Values)
	if err != nil {
		c.logger.Error("Failed to upgrade release",
			slog.String("error", err.Error()))
		return nil, fmt.Errorf("could not upgrade release: %w", err)
	}

	c.logger.Info("Release upgraded successfully",
		slog.String("name", release.Name))

	return release, nil
}
