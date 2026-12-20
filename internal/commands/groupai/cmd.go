// Package groupai implements "mealie group ai": AI providers, prompt overrides and provider settings of the group.
package groupai

import (
	"io"
	"net/http"
	"os"
	"strings"

	"github.com/damione1/mealie-cli/internal/cmdutil"
)

// Cmd is the "mealie group ai" command group.
type Cmd struct {
	Settings SettingsCmd `cmd:"" help:"Default providers and AI import settings (also lists providers)."`
	Provider ProviderCmd `cmd:"" help:"AI providers."`
	Prompt   PromptCmd   `cmd:"" help:"AI prompt overrides."`
}

// SettingsCmd is "mealie group ai settings".
type SettingsCmd struct {
	Get    SettingsGetCmd    `cmd:"" help:"Show AI settings and the configured providers."`
	Update SettingsUpdateCmd `cmd:"" help:"Update AI settings (read, merge, write)."`
}

// SettingsGetCmd is "mealie group ai settings get".
type SettingsGetCmd struct{}

func (c *SettingsGetCmd) OperationIDs() []string {
	return []string{"get_ai_provider_settings_api_groups_ai_providers_settings_get"}
}

func (c *SettingsGetCmd) Run(env *cmdutil.Env) error {
	if err := env.RequireAuth(); err != nil {
		return err
	}
	return env.Print(env.Client().GetAiProviderSettingsApiGroupsAiProvidersSettingsGet(env.Ctx, nil))
}

// SettingsUpdateCmd is "mealie group ai settings update".
type SettingsUpdateCmd struct {
	cmdutil.UpdateFlags
	DefaultProviderID  *string `name:"default-provider-id" help:"Default provider id, empty string to unset."`
	AudioProviderID    *string `name:"audio-provider-id" help:"Audio provider id, empty string to unset."`
	ImageProviderID    *string `name:"image-provider-id" help:"Image provider id, empty string to unset."`
	EnrichNonAIImports *bool   `name:"enrich-non-ai-imports" help:"Enrich recipes imported without AI."`
}

func (c *SettingsUpdateCmd) OperationIDs() []string {
	return []string{"update_ai_provider_settings_api_groups_ai_providers_settings_put"}
}

func (c *SettingsUpdateCmd) Run(env *cmdutil.Env) error {
	if err := env.RequireAuth(); err != nil {
		return err
	}
	cl := env.Client()
	fields := cmdutil.Fields{
		"defaultProviderId":  idOrNull(c.DefaultProviderID),
		"audioProviderId":    idOrNull(c.AudioProviderID),
		"imageProviderId":    idOrNull(c.ImageProviderID),
		"enrichNonAiImports": c.EnrichNonAIImports,
	}
	return env.Update(&c.UpdateFlags, fields,
		func() (*http.Response, error) {
			return cl.GetAiProviderSettingsApiGroupsAiProvidersSettingsGet(env.Ctx, nil)
		},
		func(body io.Reader) (*http.Response, error) {
			return cl.UpdateAiProviderSettingsApiGroupsAiProvidersSettingsPutWithBody(env.Ctx, nil, cmdutil.JSON, body)
		})
}

// idOrNull maps an empty id flag to JSON null, which clears the setting.
func idOrNull(v *string) any {
	if v != nil && *v == "" {
		return cmdutil.Null
	}
	return v
}

// ProviderCmd is "mealie group ai provider". The spec has no list operation: use "group ai settings get".
type ProviderCmd struct {
	Get    ProviderGetCmd    `cmd:"" help:"Show a provider."`
	Create ProviderCreateCmd `cmd:"" help:"Create a provider."`
	Update ProviderUpdateCmd `cmd:"" help:"Update a provider (read, merge, write). The API never returns the key, so pass --key-stdin again if the server clears it."`
	Delete ProviderDeleteCmd `cmd:"" help:"Delete a provider."`
	Test   ProviderTestCmd   `cmd:"" help:"Test a saved provider, or an unsaved configuration when no id is given."`
}

// ProviderFields are the body flags shared by provider create, update and test. The API key is read from stdin
// so it never shows in the process list.
type ProviderFields struct {
	Name           *string           `name:"name" help:"Provider name."`
	BaseURL        *string           `name:"base-url" help:"Base URL of an OpenAI compatible API, empty string to unset."`
	Model          *string           `name:"model" help:"Model name."`
	RequestTimeout *int              `name:"request-timeout" help:"Request timeout in seconds."`
	Header         map[string]string `name:"header" mapsep:"none" placeholder:"KEY=VALUE" help:"Extra request header (repeatable)."`
	Param          map[string]string `name:"param" mapsep:"none" placeholder:"KEY=VALUE" help:"Extra request parameter (repeatable)."`
	KeyStdin       bool              `name:"key-stdin" help:"Read the provider API key from stdin."`
}

func (p *ProviderFields) fields(env *cmdutil.Env) (cmdutil.Fields, error) {
	f := cmdutil.Fields{
		"name":           p.Name,
		"model":          p.Model,
		"timeout":        p.RequestTimeout,
		"requestHeaders": stringMap(p.Header),
		"requestParams":  stringMap(p.Param),
	}
	if p.BaseURL != nil {
		f["baseUrl"] = idOrNull(p.BaseURL)
	}
	if p.KeyStdin {
		b, err := io.ReadAll(env.Stdin)
		if err != nil {
			return nil, cmdutil.Internalf("reading stdin: %v", err)
		}
		key := strings.TrimRight(string(b), "\r\n")
		f["apiKey"] = &key
	}
	return f, nil
}

func (p *ProviderFields) usesStdin() bool { return p.KeyStdin }

func (p *ProviderFields) set() bool {
	return p.Name != nil || p.BaseURL != nil || p.Model != nil || p.RequestTimeout != nil ||
		len(p.Header) > 0 || len(p.Param) > 0 || p.KeyStdin
}

// stringMap converts to map[string]any so the values merge key by key into the current object.
func stringMap(m map[string]string) map[string]any {
	if len(m) == 0 {
		return nil
	}
	out := make(map[string]any, len(m))
	for k, v := range m {
		out[k] = v
	}
	return out
}

func checkStdin(d *cmdutil.DataFlags, p *ProviderFields) error {
	if p.usesStdin() && d.Data == "-" {
		return cmdutil.Usagef("--key-stdin and --data - both read stdin, use --data @FILE")
	}
	return nil
}

// ProviderGetCmd is "mealie group ai provider get <provider-id>".
type ProviderGetCmd struct {
	ProviderID string `arg:"" name:"provider-id" help:"Provider id."`
}

func (c *ProviderGetCmd) OperationIDs() []string {
	return []string{"get_ai_provider_api_groups_ai_providers_providers__provider_id__get"}
}

func (c *ProviderGetCmd) Run(env *cmdutil.Env) error {
	if err := env.RequireAuth(); err != nil {
		return err
	}
	return env.Print(env.Client().GetAiProviderApiGroupsAiProvidersProvidersProviderIdGet(env.Ctx, c.ProviderID, nil))
}

// ProviderCreateCmd is "mealie group ai provider create".
type ProviderCreateCmd struct {
	cmdutil.DataFlags
	ProviderFields
}

func (c *ProviderCreateCmd) OperationIDs() []string {
	return []string{"create_ai_provider_api_groups_ai_providers_providers_post"}
}

func (c *ProviderCreateCmd) Run(env *cmdutil.Env) error {
	if err := env.RequireAuth(); err != nil {
		return err
	}
	if err := checkStdin(&c.DataFlags, &c.ProviderFields); err != nil {
		return err
	}
	f, err := c.fields(env)
	if err != nil {
		return err
	}
	body, err := c.Body(env, f)
	if err != nil {
		return err
	}
	return env.Print(env.Client().CreateAiProviderApiGroupsAiProvidersProvidersPostWithBody(env.Ctx, nil, cmdutil.JSON, cmdutil.Reader(body)))
}

// ProviderUpdateCmd is "mealie group ai provider update <provider-id>".
type ProviderUpdateCmd struct {
	ProviderID string `arg:"" name:"provider-id" help:"Provider id."`
	cmdutil.UpdateFlags
	ProviderFields
}

func (c *ProviderUpdateCmd) OperationIDs() []string {
	return []string{"update_ai_provider_api_groups_ai_providers_providers__provider_id__put"}
}

func (c *ProviderUpdateCmd) Run(env *cmdutil.Env) error {
	if err := env.RequireAuth(); err != nil {
		return err
	}
	if err := checkStdin(&c.DataFlags, &c.ProviderFields); err != nil {
		return err
	}
	f, err := c.fields(env)
	if err != nil {
		return err
	}
	cl := env.Client()
	return env.Update(&c.UpdateFlags, f,
		func() (*http.Response, error) {
			return cl.GetAiProviderApiGroupsAiProvidersProvidersProviderIdGet(env.Ctx, c.ProviderID, nil)
		},
		func(body io.Reader) (*http.Response, error) {
			return cl.UpdateAiProviderApiGroupsAiProvidersProvidersProviderIdPutWithBody(env.Ctx, c.ProviderID, nil, cmdutil.JSON, body)
		})
}

// ProviderDeleteCmd is "mealie group ai provider delete <provider-id>".
type ProviderDeleteCmd struct {
	ProviderID string `arg:"" name:"provider-id" help:"Provider id."`
}

func (c *ProviderDeleteCmd) OperationIDs() []string {
	return []string{"delete_ai_provider_api_groups_ai_providers_providers__provider_id__delete"}
}

func (c *ProviderDeleteCmd) Run(env *cmdutil.Env) error {
	if err := env.RequireAuth(); err != nil {
		return err
	}
	return env.Print(env.Client().DeleteAiProviderApiGroupsAiProvidersProvidersProviderIdDelete(env.Ctx, c.ProviderID, nil))
}

// ProviderTestCmd is "mealie group ai provider test [<provider-id>]". With an id it tests the saved provider,
// optionally with overrides from the body flags; without one it tests the configuration given by the body flags.
type ProviderTestCmd struct {
	ProviderID string `arg:"" optional:"" name:"provider-id" help:"Saved provider id."`
	cmdutil.DataFlags
	ProviderFields
}

const (
	opTestUnsaved = "test_ai_provider_api_groups_ai_providers_providers_test_post"
	opTestSaved   = "test_saved_ai_provider_api_groups_ai_providers_providers__provider_id__test_post"
)

func (c *ProviderTestCmd) OperationIDs() []string { return []string{opTestUnsaved, opTestSaved} }

func (c *ProviderTestCmd) Run(env *cmdutil.Env) error {
	if c.ProviderID == "" {
		env.SetOperation(opTestUnsaved)
	} else {
		env.SetOperation(opTestSaved)
	}
	if err := env.RequireAuth(); err != nil {
		return err
	}
	if err := checkStdin(&c.DataFlags, &c.ProviderFields); err != nil {
		return err
	}
	f, err := c.fields(env)
	if err != nil {
		return err
	}
	cl := env.Client()
	if c.ProviderID == "" {
		body, err := c.Body(env, f)
		if err != nil {
			return err
		}
		return env.Print(cl.TestAiProviderApiGroupsAiProvidersProvidersTestPostWithBody(env.Ctx, nil, cmdutil.JSON, cmdutil.Reader(body)))
	}
	var reader io.Reader
	if c.HasData() || c.set() {
		body, err := c.Body(env, f)
		if err != nil {
			return err
		}
		reader = cmdutil.Reader(body)
	}
	return env.Print(cl.TestSavedAiProviderApiGroupsAiProvidersProvidersProviderIdTestPostWithBody(env.Ctx, c.ProviderID, nil, cmdutil.JSON, reader))
}

// PromptCmd is "mealie group ai prompt".
type PromptCmd struct {
	List   PromptListCmd   `cmd:"" help:"List AI prompts with the group overrides."`
	Update PromptUpdateCmd `cmd:"" help:"Set the group override of a prompt (sent as given)."`
	Delete PromptDeleteCmd `cmd:"" help:"Remove the group override of a prompt."`
}

// PromptListCmd is "mealie group ai prompt list".
type PromptListCmd struct{}

func (c *PromptListCmd) OperationIDs() []string {
	return []string{"get_ai_prompts_api_groups_ai_providers_prompts_get"}
}

func (c *PromptListCmd) Run(env *cmdutil.Env) error {
	if err := env.RequireAuth(); err != nil {
		return err
	}
	return env.Print(env.Client().GetAiPromptsApiGroupsAiProvidersPromptsGet(env.Ctx, nil))
}

// PromptUpdateCmd is "mealie group ai prompt update <prompt-name>".
type PromptUpdateCmd struct {
	PromptName string `arg:"" name:"prompt-name" help:"Prompt name."`
	cmdutil.DataFlags
	Mode        *string `name:"mode" placeholder:"append|override" help:"Append to or override the built in prompt."`
	Content     *string `name:"content" help:"Prompt text."`
	ContentFile string  `name:"content-file" placeholder:"PATH" help:"Read the prompt text from a file, - for stdin."`
}

func (c *PromptUpdateCmd) OperationIDs() []string {
	return []string{"update_ai_prompt_api_groups_ai_providers_prompts__prompt_name__put"}
}

func (c *PromptUpdateCmd) Run(env *cmdutil.Env) error {
	if err := env.RequireAuth(); err != nil {
		return err
	}
	content := c.Content
	if c.ContentFile != "" {
		if content != nil {
			return cmdutil.Usagef("use either --content or --content-file, not both")
		}
		text, err := readText(env, c.ContentFile)
		if err != nil {
			return err
		}
		content = &text
	}
	body, err := c.Body(env, cmdutil.Fields{"mode": c.Mode, "content": content})
	if err != nil {
		return err
	}
	return env.Print(env.Client().UpdateAiPromptApiGroupsAiProvidersPromptsPromptNamePutWithBody(env.Ctx, c.PromptName, nil, cmdutil.JSON, cmdutil.Reader(body)))
}

func readText(env *cmdutil.Env, path string) (string, error) {
	if path == "-" {
		b, err := io.ReadAll(env.Stdin)
		if err != nil {
			return "", cmdutil.Internalf("reading stdin: %v", err)
		}
		return string(b), nil
	}
	b, err := os.ReadFile(path)
	if err != nil {
		return "", cmdutil.Internalf("reading %s: %v", path, err)
	}
	return string(b), nil
}

// PromptDeleteCmd is "mealie group ai prompt delete <prompt-name>".
type PromptDeleteCmd struct {
	PromptName string `arg:"" name:"prompt-name" help:"Prompt name."`
}

func (c *PromptDeleteCmd) OperationIDs() []string {
	return []string{"delete_ai_prompt_api_groups_ai_providers_prompts__prompt_name__delete"}
}

func (c *PromptDeleteCmd) Run(env *cmdutil.Env) error {
	if err := env.RequireAuth(); err != nil {
		return err
	}
	return env.Print(env.Client().DeleteAiPromptApiGroupsAiProvidersPromptsPromptNameDelete(env.Ctx, c.PromptName, nil))
}
