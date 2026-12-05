package codegen

import (
	"github.com/nicolasbonnici/gorest/config"
	"github.com/nicolasbonnici/gorest/database"
	"github.com/nicolasbonnici/gorest/plugin"
)

const modulePath = "github.com/nicolasbonnici/gorest-codegen"

var (
	_ plugin.Plugin           = (*CodegenPlugin)(nil)
	_ plugin.CommandProvider  = (*CodegenPlugin)(nil)
	_ plugin.ManifestProvider = (*CodegenPlugin)(nil)
)

// CodegenPlugin implements the plugin.Plugin interface
type CodegenPlugin struct {
	db        database.Database
	appConfig *config.Config
}

// NewPlugin creates a new instance of the codegen plugin
func NewPlugin() plugin.Plugin {
	return &CodegenPlugin{}
}

// Name returns the plugin name
func (p *CodegenPlugin) Name() string {
	return "codegen"
}

// Initialize initializes the plugin with configuration
func (p *CodegenPlugin) Manifest() plugin.Manifest {
	return plugin.Manifest{
		Version: plugin.ModuleVersion(modulePath),
		GoREST:  ">=0.8.0 <0.9.0",
	}
}

// Initialize initializes the plugin with configuration
func (p *CodegenPlugin) Initialize(cfg map[string]any) error {
	if db, ok := cfg[plugin.ConfigKeyDatabase].(database.Database); ok {
		p.db = db
	}
	if appConfig, ok := cfg[plugin.ConfigKeyAppConfig].(*config.Config); ok {
		p.appConfig = appConfig
	}
	return nil
}

// Commands returns the list of available commands
func (p *CodegenPlugin) Commands() []plugin.Command {
	return []plugin.Command{
		&ModelsCommand{plugin: p},
		&ResourcesCommand{plugin: p},
		&OpenAPICommand{plugin: p},
		&AllCommand{plugin: p},
	}
}
