package helm

import (
	"fmt"
	"log/slog"
	"os"
	"strings"

	"helm.sh/helm/v3/pkg/action"
	"helm.sh/helm/v3/pkg/cli"
	"helm.sh/helm/v3/pkg/release"
)

// Client represents a generic Helm client.
type Client struct {
	settings     *cli.EnvSettings
	actionConfig *action.Configuration
	logger       *slog.Logger
}

// ClientConfig holds the configuration for a Helm client.
type ClientConfig struct {
	KubeConfig  string
	KubeContext string
	Namespace   string

	HelmDriver string

	Logger *slog.Logger
}

// NewClient creates a new Helm client with the provided configuration.
func NewClient(c ClientConfig) (*Client, error) {
	// Set up default logger if none provided
	logger := c.Logger
	if logger == nil {
		logger = slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{
			Level: slog.LevelInfo,
		}))
	}

	logger.Info("Initializing Helm client",
		slog.String("namespace", c.Namespace),
	)

	settings := cli.New()

	if c.KubeConfig != "" {
		settings.KubeConfig = c.KubeConfig
	}
	if c.KubeContext != "" {
		settings.KubeContext = c.KubeContext
	}

	settings.SetNamespace(c.Namespace)

	helmLogger := func(format string, v ...interface{}) {
		msg := fmt.Sprintf(format, v...)
		logger.Debug(msg, slog.String("source", "helm_action"))
	}

	actionConfig := new(action.Configuration)
	if err := actionConfig.Init(settings.RESTClientGetter(), settings.Namespace(), c.HelmDriver, helmLogger); err != nil {
		return nil, fmt.Errorf("could not initialize action config: %w", err)
	}

	client := &Client{
		settings:     settings,
		actionConfig: actionConfig,
		logger:       logger,
	}

	return client, nil
}

// Get retrieves information about a Helm release
func (c *Client) Get(releaseName string) (*release.Release, error) {
	client := action.NewGet(c.actionConfig)

	release, err := client.Run(releaseName)
	if err != nil {
		return nil, fmt.Errorf("could not get release: %w", err)
	}

	return release, nil
}

// List lists Helm releases
func (c *Client) List() ([]*release.Release, error) {
	client := action.NewList(c.actionConfig)

	releases, err := client.Run()
	if err != nil {
		return nil, fmt.Errorf("could not list releases: %w", err)
	}

	return releases, nil
}

// Status gets the status of a Helm release
func (c *Client) Status(releaseName string) (*release.Release, error) {
	client := action.NewStatus(c.actionConfig)

	release, err := client.Run(releaseName)
	if err != nil {
		return nil, fmt.Errorf("could not get release status: %w", err)
	}

	return release, nil
}

// IsInstalled checks if a release is installed
func (c *Client) IsInstalled(releaseName string) (bool, error) {
	_, err := c.Get(releaseName)
	if err != nil {
		if strings.Contains(err.Error(), "release: not found") {
			return false, nil
		}
		return false, err
	}
	return true, nil
}
