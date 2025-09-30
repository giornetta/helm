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

// InstallOptions holds options for installing a Helm chart
type InstallOptions struct {
	ReleaseName     string
	ChartName       string
	ChartVersion    string
	Values          map[string]any
	Wait            bool
	Timeout         time.Duration
	CreateNamespace bool
	DryRun          bool
}

// Install installs a Helm chart
func (c *Client) Install(ctx context.Context, options InstallOptions) (*release.Release, error) {
	c.logger.Info("Installing Helm release",
		slog.String("name", options.ReleaseName),
		slog.String("chart_name", options.ChartName),
		slog.String("chart_version", options.ChartName),
		slog.Bool("dry_run", options.DryRun))

	// Setup configuration
	in := action.NewInstall(c.actionConfig)

	in.Namespace = c.settings.Namespace()
	in.CreateNamespace = options.CreateNamespace

	in.ReleaseName = options.ReleaseName

	in.Version = options.ChartVersion

	// Miscellaneous settings
	in.Wait = options.Wait
	in.Timeout = options.Timeout
	in.DryRun = options.DryRun

	// Load the chart
	c.logger.Debug("Locating chart",
		slog.String("name", options.ChartName))
	chartPath, err := in.LocateChart(options.ChartName, c.settings)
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

	// Install the chart
	release, err := in.RunWithContext(ctx, chart, options.Values)
	if err != nil {
		c.logger.Error("Failed to install release",
			slog.String("error", err.Error()))
		return nil, fmt.Errorf("could not install release: %w", err)
	}

	c.logger.Info("Release installed successfully",
		slog.String("name", release.Name))

	return release, nil
}

// UninstallOptions holds options for uninstalling a Helm release
type UninstallOptions struct {
	ReleaseName string
	Wait        bool
	Timeout     time.Duration
	DryRun      bool
}

// Uninstall uninstalls a Helm release
func (c *Client) Uninstall(ctx context.Context, options UninstallOptions) (*release.UninstallReleaseResponse, error) {
	c.logger.Info("Uninstalling Helm release",
		slog.String("name", options.ReleaseName),
		slog.Bool("dry_run", options.DryRun))

	client := action.NewUninstall(c.actionConfig)

	client.Wait = options.Wait
	client.Timeout = options.Timeout
	client.DryRun = options.DryRun

	response, err := client.Run(options.ReleaseName)
	if err != nil {
		c.logger.Error("Failed to uninstall release",
			slog.String("error", err.Error()))
		return nil, fmt.Errorf("could not uninstall release: %w", err)
	}

	c.logger.Info("Release uninstalled successfully",
		slog.String("name", options.ReleaseName))

	return response, nil
}
