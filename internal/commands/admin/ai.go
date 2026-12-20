package admin

import (
	"io"
	"net/http"

	"github.com/alecthomas/kong"

	"github.com/damione1/mealie-cli/internal/cmdutil"
	"github.com/damione1/mealie-cli/internal/mealie"
)

// AICmd is "mealie admin ai --group-id ID". The group id is a flag of this node, bound for the leaves.
type AICmd struct {
	GroupID  string        `name:"group-id" required:"" placeholder:"ID" help:"Group whose AI configuration is managed."`
	Prompt   AIPromptCmd   `cmd:"" help:"AI prompt overrides of the group."`
	Provider AIProviderCmd `cmd:"" help:"AI providers of the group."`
}

type groupID string

func (c *AICmd) AfterApply(kctx *kong.Context) error {
	kctx.Bind(groupID(c.GroupID))
	return nil
}

// AIPromptCmd is "mealie admin ai prompt".
type AIPromptCmd struct {
	List   AIPromptListCmd   `cmd:"" help:"List AI prompts with their default and override."`
	Update AIPromptUpdateCmd `cmd:"" help:"Set the override of a prompt."`
	Delete AIPromptDeleteCmd `cmd:"" help:"Remove the override of a prompt, restoring the default."`
}

// AIPromptListCmd is "mealie admin ai prompt list".
type AIPromptListCmd struct{}

func (c *AIPromptListCmd) OperationIDs() []string {
	return []string{"get_ai_prompts_api_admin_groups__group_id__ai_providers_prompts_get"}
}

func (c *AIPromptListCmd) Run(env *cmdutil.Env, g groupID) error {
	return call(env, func(m *mealie.Client) (*http.Response, error) {
		return m.GetAiPromptsApiAdminGroupsGroupIdAiProvidersPromptsGet(env.Ctx, string(g), nil)
	})
}

// AIPromptUpdateCmd is "mealie admin ai prompt update <prompt-name>". There is no single prompt GET, so the body
// is sent as given.
type AIPromptUpdateCmd struct {
	PromptName string `arg:"" name:"prompt-name" help:"Prompt name."`
	cmdutil.DataFlags
	Mode    *string `name:"mode" enum:"append,override" placeholder:"append|override" help:"Append to the default prompt or replace it."`
	Content *string `name:"content" help:"Prompt text."`
}

func (c *AIPromptUpdateCmd) OperationIDs() []string {
	return []string{"update_ai_prompt_api_admin_groups__group_id__ai_providers_prompts__prompt_name__put"}
}

func (c *AIPromptUpdateCmd) Run(env *cmdutil.Env, g groupID) error {
	fields := cmdutil.Fields{"mode": c.Mode, "content": c.Content}
	return sendJSON(env, &c.DataFlags, fields, func(m *mealie.Client, body io.Reader) (*http.Response, error) {
		return m.UpdateAiPromptApiAdminGroupsGroupIdAiProvidersPromptsPromptNamePutWithBody(env.Ctx, string(g), c.PromptName, nil, cmdutil.JSON, body)
	})
}

// AIPromptDeleteCmd is "mealie admin ai prompt delete <prompt-name>".
type AIPromptDeleteCmd struct {
	PromptName string `arg:"" name:"prompt-name" help:"Prompt name."`
}

func (c *AIPromptDeleteCmd) OperationIDs() []string {
	return []string{"delete_ai_prompt_api_admin_groups__group_id__ai_providers_prompts__prompt_name__delete"}
}

func (c *AIPromptDeleteCmd) Run(env *cmdutil.Env, g groupID) error {
	return call(env, func(m *mealie.Client) (*http.Response, error) {
		return m.DeleteAiPromptApiAdminGroupsGroupIdAiProvidersPromptsPromptNameDelete(env.Ctx, string(g), c.PromptName, nil)
	})
}

// AIProviderCmd is "mealie admin ai provider".
type AIProviderCmd struct {
	Get    AIProviderGetCmd    `cmd:"" help:"Get an AI provider."`
	Create AIProviderCreateCmd `cmd:"" help:"Create an AI provider."`
	Update AIProviderUpdateCmd `cmd:"" help:"Update an AI provider (read, merge, write)."`
	Delete AIProviderDeleteCmd `cmd:"" help:"Delete an AI provider."`
}

// ProviderFields are the field flags shared by provider create and update. The names avoid the global
// --api-key and --timeout flags.
type ProviderFields struct {
	Name                *string `name:"name" help:"Provider name."`
	BaseURL             *string `name:"base-url" placeholder:"URL" help:"OpenAI compatible API base URL."`
	Model               *string `name:"model" help:"Model name."`
	RequestTimeout      *int    `name:"request-timeout" placeholder:"SECONDS" help:"Timeout of requests to the provider, in seconds."`
	ProviderAPIKeyStdin bool    `name:"provider-api-key-stdin" help:"Read the provider API key from stdin."`
}

func (p *ProviderFields) fields(env *cmdutil.Env, d *cmdutil.DataFlags) (cmdutil.Fields, error) {
	f := cmdutil.Fields{"name": p.Name, "baseUrl": p.BaseURL, "model": p.Model, "timeout": p.RequestTimeout}
	if p.ProviderAPIKeyStdin {
		key, err := readSecretStdin(env, d, "provider-api-key-stdin")
		if err != nil {
			return nil, err
		}
		f["apiKey"] = key
	}
	return f, nil
}

// AIProviderGetCmd is "mealie admin ai provider get <provider-id>".
type AIProviderGetCmd struct {
	ProviderID string `arg:"" name:"provider-id" help:"Provider id."`
}

func (c *AIProviderGetCmd) OperationIDs() []string {
	return []string{"get_ai_provider_api_admin_groups__group_id__ai_providers_providers__provider_id__get"}
}

func (c *AIProviderGetCmd) Run(env *cmdutil.Env, g groupID) error {
	return call(env, func(m *mealie.Client) (*http.Response, error) {
		return m.GetAiProviderApiAdminGroupsGroupIdAiProvidersProvidersProviderIdGet(env.Ctx, string(g), c.ProviderID, nil)
	})
}

// AIProviderCreateCmd is "mealie admin ai provider create".
type AIProviderCreateCmd struct {
	cmdutil.DataFlags
	ProviderFields
}

func (c *AIProviderCreateCmd) OperationIDs() []string {
	return []string{"create_ai_provider_api_admin_groups__group_id__ai_providers_providers_post"}
}

func (c *AIProviderCreateCmd) Run(env *cmdutil.Env, g groupID) error {
	fields, err := c.fields(env, &c.DataFlags)
	if err != nil {
		return err
	}
	return sendJSON(env, &c.DataFlags, fields, func(m *mealie.Client, body io.Reader) (*http.Response, error) {
		return m.CreateAiProviderApiAdminGroupsGroupIdAiProvidersProvidersPostWithBody(env.Ctx, string(g), nil, cmdutil.JSON, body)
	})
}

// AIProviderUpdateCmd is "mealie admin ai provider update <provider-id>".
type AIProviderUpdateCmd struct {
	ProviderID string `arg:"" name:"provider-id" help:"Provider id."`
	cmdutil.UpdateFlags
	ProviderFields
}

func (c *AIProviderUpdateCmd) OperationIDs() []string {
	return []string{"update_ai_provider_api_admin_groups__group_id__ai_providers_providers__provider_id__put"}
}

func (c *AIProviderUpdateCmd) Run(env *cmdutil.Env, g groupID) error {
	fields, err := c.fields(env, &c.DataFlags)
	if err != nil {
		return err
	}
	return update(env, &c.UpdateFlags, fields,
		func(m *mealie.Client) (*http.Response, error) {
			return m.GetAiProviderApiAdminGroupsGroupIdAiProvidersProvidersProviderIdGet(env.Ctx, string(g), c.ProviderID, nil)
		},
		func(m *mealie.Client, body io.Reader) (*http.Response, error) {
			return m.UpdateAiProviderApiAdminGroupsGroupIdAiProvidersProvidersProviderIdPutWithBody(env.Ctx, string(g), c.ProviderID, nil, cmdutil.JSON, body)
		})
}

// AIProviderDeleteCmd is "mealie admin ai provider delete <provider-id>".
type AIProviderDeleteCmd struct {
	ProviderID string `arg:"" name:"provider-id" help:"Provider id."`
}

func (c *AIProviderDeleteCmd) OperationIDs() []string {
	return []string{"delete_ai_provider_api_admin_groups__group_id__ai_providers_providers__provider_id__delete"}
}

func (c *AIProviderDeleteCmd) Run(env *cmdutil.Env, g groupID) error {
	return call(env, func(m *mealie.Client) (*http.Response, error) {
		return m.DeleteAiProviderApiAdminGroupsGroupIdAiProvidersProvidersProviderIdDelete(env.Ctx, string(g), c.ProviderID, nil)
	})
}
