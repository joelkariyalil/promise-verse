package config_test

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"github.com/joelkariyalil/promise-verse/internal/config"
	"github.com/stretchr/testify/suite"
)

const invalidVersesYAML = `
verses:
  - book: "Genesis"
    chapter: [invalid yaml structure
`

type ConfigTestSuite struct {
	suite.Suite
}

func TestConfigTestSuite(t *testing.T) {
	suite.Run(t, new(ConfigTestSuite))
}

func (c *ConfigTestSuite) TestInitVersesConfig_ReturnsExpectedConfig() {
	versesConfig, err := config.InitVersesConfig(context.Background(), os.DirFS("."), "verses/commands.yml", "verses/promises.yml")
	c.Require().NoError(err)
	c.Require().NotNil(versesConfig)
}

func (c *ConfigTestSuite) TestInitVersesConfig_ReturnsErrorForInvalidFilePath() {
	versesConfig, err := config.InitVersesConfig(context.Background(), os.DirFS("."), "invalid/commands.yml", "invalid/promises.yml")
	c.Require().Error(err)
	c.Require().Nil(versesConfig)
}

func (c *ConfigTestSuite) TestInitVersesConfig_ReturnsErrorForInvalidYAML() {
	tempDir := c.T().TempDir()
	filePath := filepath.Join(tempDir, "invalid_commands.yml")

	err := os.WriteFile(filePath, []byte(invalidVersesYAML), 0600)
	c.Require().NoError(err)

	versesConfig, err := config.InitVersesConfig(context.Background(), os.DirFS(tempDir), filepath.Base(filePath), filepath.Base(filePath))
	c.Require().Error(err)
	c.Require().Nil(versesConfig)
}
