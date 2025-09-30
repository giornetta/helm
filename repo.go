package helm

import (
	"fmt"
	"log/slog"
	"os"
	"path/filepath"

	"helm.sh/helm/v3/pkg/getter"
	"helm.sh/helm/v3/pkg/repo"
)

// AddRepository adds a Helm repository with detailed explanation
func (c *Client) AddRepository(name, url string) error {
	c.logger.Info("Adding Helm repository",
		slog.String("name", name),
		slog.String("url", url))

	// Get the repository configuration file path
	repoFile := c.settings.RepositoryConfig
	c.logger.Debug("Repository config file location",
		slog.String("path", repoFile))

	// Ensure the directory exists
	if err := os.MkdirAll(filepath.Dir(repoFile), 0755); err != nil {
		c.logger.Error("Failed to create repository config directory",
			slog.String("path", filepath.Dir(repoFile)),
			slog.String("error", err.Error()))
		return fmt.Errorf("could not create repository config directory: %w", err)
	}

	// Load the existing repository file
	// If the file doesn't exist yet (first time setup), we create a new empty File.
	f, err := repo.LoadFile(repoFile)
	if err != nil {
		c.logger.Debug("Repository file doesn't exist, creating new one",
			slog.String("error", err.Error()))
		f = repo.NewFile()
	} else {
		c.logger.Debug("Loaded existing repository file",
			slog.Int("repository_count", len(f.Repositories)))
	}

	// Check if repository already exists
	if f.Has(name) {
		c.logger.Info("Repository already exists, skipping",
			slog.String("name", name))
		return nil
	}

	entry := &repo.Entry{
		Name: name,
		URL:  url,
	}

	c.logger.Debug("Creating chart repository instance")
	// Create a ChartRepository to handle interactions with the remote repository
	chartRepo, err := repo.NewChartRepository(entry, getter.All(c.settings))
	if err != nil {
		c.logger.Error("Failed to create chart repository",
			slog.String("error", err.Error()))
		return fmt.Errorf("could not create chart repository: %w", err)
	}

	// Download the repository index
	c.logger.Debug("Downloading repository index",
		slog.String("url", url))
	indexFilePath, err := chartRepo.DownloadIndexFile()
	if err != nil {
		c.logger.Error("Failed to download repository index",
			slog.String("url", url),
			slog.String("error", err.Error()))
		return fmt.Errorf("could not download repository index from '%s': %w", url, err)
	}

	c.logger.Debug("Repository index downloaded",
		slog.String("index_path", indexFilePath))

	// Add the repository to the configuration file
	f.Update(entry)

	// Write the updated configuration to disk
	if err := f.WriteFile(repoFile, 0644); err != nil {
		c.logger.Error("Failed to write repository config file",
			slog.String("path", repoFile),
			slog.String("error", err.Error()))
		return fmt.Errorf("could not write repository config file: %w", err)
	}

	c.logger.Info("Repository added successfully",
		slog.String("name", name),
		slog.String("url", url))

	return nil
}

// RemoveRepository removes a repository from the configuration
// This is equivalent to running: helm repo remove <name>
func (c *Client) RemoveRepository(name string) error {
	c.logger.Info("Removing Helm repository",
		slog.String("name", name))

	// Load the repository file
	repoFile := c.settings.RepositoryConfig
	c.logger.Debug("Repository config file location",
		slog.String("path", repoFile))

	f, err := repo.LoadFile(repoFile)
	if err != nil {
		c.logger.Debug("Failed to load repository file",
			slog.String("error", err.Error()))
		return fmt.Errorf("could not load repository file: %w", err)
	}

	// Check if repository exists
	if !f.Has(name) {
		c.logger.Info("Repository does not exist",
			slog.String("name", name))
		return fmt.Errorf("repository '%s' not found", name)
	}

	// Remove the repository from the configuration
	if !f.Remove(name) {
		c.logger.Error("Failed to remove repository",
			slog.String("name", name))
		return fmt.Errorf("could not remove repository '%s'", name)
	}

	// Write the updated configuration back to disk
	if err := f.WriteFile(repoFile, 0644); err != nil {
		c.logger.Error("Failed to write repository config file",
			slog.String("path", repoFile),
			slog.String("error", err.Error()))
		return fmt.Errorf("failed to write repository config file: %w", err)
	}

	c.logger.Info("Repository added successfully",
		slog.String("name", name))
	return nil
}
