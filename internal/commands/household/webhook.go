package household

import (
	"io"
	"net/http"

	"github.com/damione1/mealie-cli/internal/cmdutil"
)

// WebhookCmd is "mealie household webhook".
type WebhookCmd struct {
	List   WebhookListCmd   `cmd:"" help:"List webhooks."`
	Get    WebhookGetCmd    `cmd:"" help:"Show a webhook."`
	Create WebhookCreateCmd `cmd:"" help:"Create a webhook."`
	Update WebhookUpdateCmd `cmd:"" help:"Update a webhook (read, merge, write)."`
	Delete WebhookDeleteCmd `cmd:"" help:"Delete a webhook."`
	Test   WebhookTestCmd   `cmd:"" help:"Send a test call to a webhook."`
	Rerun  WebhookRerunCmd  `cmd:"" help:"Run today's scheduled webhooks again."`
}

// webhookFields are the body flags shared by create and update. The target is --target-url because --url is
// the global server flag.
type webhookFields struct {
	Name          *string `name:"name" help:"Webhook name."`
	TargetURL     *string `name:"target-url" placeholder:"URL" help:"URL the webhook posts to (body key url)."`
	Enabled       *bool   `name:"enabled" negatable:"" help:"Enable the webhook."`
	WebhookType   *string `name:"webhook-type" placeholder:"mealplan" help:"Webhook type (mealplan)."`
	ScheduledTime *string `name:"scheduled-time" placeholder:"HH:MM" help:"Time of day the webhook runs (UTC)."`
}

func (f *webhookFields) fields() cmdutil.Fields {
	return cmdutil.Fields{
		"name":          f.Name,
		"url":           f.TargetURL,
		"enabled":       f.Enabled,
		"webhookType":   f.WebhookType,
		"scheduledTime": f.ScheduledTime,
	}
}

// WebhookListCmd is "mealie household webhook list".
type WebhookListCmd struct {
	cmdutil.PageFlags
}

func (c *WebhookListCmd) OperationIDs() []string {
	return []string{"get_all_api_households_webhooks_get"}
}

func (c *WebhookListCmd) Columns() cmdutil.Columns {
	return cmdutil.Columns{"id", "name", "url", "webhookType", "scheduledTime", "enabled"}
}

func (c *WebhookListCmd) Run(env *cmdutil.Env) error {
	if err := env.RequireAuth(); err != nil {
		return err
	}
	return cmdutil.ListPages(env, &c.PageFlags, env.Client().GetAllApiHouseholdsWebhooksGet)
}

// WebhookGetCmd is "mealie household webhook get <id>".
type WebhookGetCmd struct {
	ID string `arg:"" name:"id" help:"Webhook id."`
}

func (c *WebhookGetCmd) OperationIDs() []string {
	return []string{"get_one_api_households_webhooks__item_id__get"}
}

func (c *WebhookGetCmd) Run(env *cmdutil.Env) error {
	if err := env.RequireAuth(); err != nil {
		return err
	}
	return env.Print(env.Client().GetOneApiHouseholdsWebhooksItemIdGet(env.Ctx, c.ID, nil))
}

// WebhookCreateCmd is "mealie household webhook create".
type WebhookCreateCmd struct {
	cmdutil.DataFlags
	webhookFields
}

func (c *WebhookCreateCmd) OperationIDs() []string {
	return []string{"create_one_api_households_webhooks_post"}
}

func (c *WebhookCreateCmd) Run(env *cmdutil.Env) error {
	if err := env.RequireAuth(); err != nil {
		return err
	}
	body, err := c.Body(env, c.fields())
	if err != nil {
		return err
	}
	return env.Print(env.Client().CreateOneApiHouseholdsWebhooksPostWithBody(env.Ctx, nil, cmdutil.JSON, cmdutil.Reader(body)))
}

// WebhookUpdateCmd is "mealie household webhook update <id>".
type WebhookUpdateCmd struct {
	ID string `arg:"" name:"id" help:"Webhook id."`
	cmdutil.UpdateFlags
	webhookFields
}

func (c *WebhookUpdateCmd) OperationIDs() []string {
	return []string{"update_one_api_households_webhooks__item_id__put"}
}

func (c *WebhookUpdateCmd) Run(env *cmdutil.Env) error {
	if err := env.RequireAuth(); err != nil {
		return err
	}
	client := env.Client()
	return env.Update(&c.UpdateFlags, c.fields(),
		func() (*http.Response, error) { return client.GetOneApiHouseholdsWebhooksItemIdGet(env.Ctx, c.ID, nil) },
		func(body io.Reader) (*http.Response, error) {
			return client.UpdateOneApiHouseholdsWebhooksItemIdPutWithBody(env.Ctx, c.ID, nil, cmdutil.JSON, body)
		})
}

// WebhookDeleteCmd is "mealie household webhook delete <id>".
type WebhookDeleteCmd struct {
	ID string `arg:"" name:"id" help:"Webhook id."`
}

func (c *WebhookDeleteCmd) OperationIDs() []string {
	return []string{"delete_one_api_households_webhooks__item_id__delete"}
}

func (c *WebhookDeleteCmd) Run(env *cmdutil.Env) error {
	if err := env.RequireAuth(); err != nil {
		return err
	}
	return env.Print(env.Client().DeleteOneApiHouseholdsWebhooksItemIdDelete(env.Ctx, c.ID, nil))
}

// WebhookTestCmd is "mealie household webhook test <id>".
type WebhookTestCmd struct {
	ID string `arg:"" name:"id" help:"Webhook id."`
}

func (c *WebhookTestCmd) OperationIDs() []string {
	return []string{"test_one_api_households_webhooks__item_id__test_post"}
}

func (c *WebhookTestCmd) Run(env *cmdutil.Env) error {
	if err := env.RequireAuth(); err != nil {
		return err
	}
	return env.Print(env.Client().TestOneApiHouseholdsWebhooksItemIdTestPost(env.Ctx, c.ID, nil))
}

// WebhookRerunCmd is "mealie household webhook rerun".
type WebhookRerunCmd struct{}

func (c *WebhookRerunCmd) OperationIDs() []string {
	return []string{"rerun_webhooks_api_households_webhooks_rerun_post"}
}

func (c *WebhookRerunCmd) Run(env *cmdutil.Env) error {
	if err := env.RequireAuth(); err != nil {
		return err
	}
	return env.Print(env.Client().RerunWebhooksApiHouseholdsWebhooksRerunPost(env.Ctx, nil))
}
