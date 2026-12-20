// Package app implements "mealie app": public server information. It is the reference implementation for
// command packages.
package app

import "github.com/damione1/mealie-cli/internal/cmdutil"

// Cmd is the "mealie app" command group.
type Cmd struct {
	Info        InfoCmd        `cmd:"" help:"Server version and public settings."`
	StartupInfo StartupInfoCmd `cmd:"" name:"startup-info" help:"First login and demo state."`
	Theme       ThemeCmd       `cmd:"" help:"Server theme colors."`
	Logo        LogoCmd        `cmd:"" help:"Download the custom branding logo."`
}

// InfoCmd is "mealie app info".
type InfoCmd struct{}

func (c *InfoCmd) OperationIDs() []string { return []string{"get_app_info_api_app_about_get"} }

func (c *InfoCmd) Run(env *cmdutil.Env) error {
	return env.Print(env.Client().GetAppInfoApiAppAboutGet(env.Ctx))
}

// StartupInfoCmd is "mealie app startup-info".
type StartupInfoCmd struct{}

func (c *StartupInfoCmd) OperationIDs() []string {
	return []string{"get_startup_info_api_app_about_startup_info_get"}
}

func (c *StartupInfoCmd) Run(env *cmdutil.Env) error {
	return env.Print(env.Client().GetStartupInfoApiAppAboutStartupInfoGet(env.Ctx))
}

// ThemeCmd is "mealie app theme".
type ThemeCmd struct{}

func (c *ThemeCmd) OperationIDs() []string { return []string{"get_app_theme_api_app_about_theme_get"} }

func (c *ThemeCmd) Run(env *cmdutil.Env) error {
	return env.Print(env.Client().GetAppThemeApiAppAboutThemeGet(env.Ctx))
}

// LogoCmd is "mealie app logo [--out FILE]".
type LogoCmd struct {
	cmdutil.OutFlags
}

func (c *LogoCmd) OperationIDs() []string {
	return []string{"get_app_branding_logo_api_app_about_branding_logo_get"}
}

func (c *LogoCmd) Run(env *cmdutil.Env) error {
	return env.Print(env.Client().GetAppBrandingLogoApiAppAboutBrandingLogoGet(env.Ctx))
}
