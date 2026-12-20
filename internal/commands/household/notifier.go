package household

import (
	"io"
	"net/http"

	"github.com/damione1/mealie-cli/internal/cmdutil"
)

// NotifierCmd is "mealie household notifier".
type NotifierCmd struct {
	List   NotifierListCmd   `cmd:"" help:"List event notifiers."`
	Get    NotifierGetCmd    `cmd:"" help:"Show an event notifier."`
	Create NotifierCreateCmd `cmd:"" help:"Create an event notifier."`
	Update NotifierUpdateCmd `cmd:"" help:"Update an event notifier (read, merge, write)."`
	Delete NotifierDeleteCmd `cmd:"" help:"Delete an event notifier."`
	Test   NotifierTestCmd   `cmd:"" help:"Send a test notification."`
}

// NotifierListCmd is "mealie household notifier list".
type NotifierListCmd struct {
	cmdutil.PageFlags
}

func (c *NotifierListCmd) OperationIDs() []string {
	return []string{"get_all_api_households_events_notifications_get"}
}

func (c *NotifierListCmd) Columns() cmdutil.Columns {
	return cmdutil.Columns{"id", "name", "enabled"}
}

func (c *NotifierListCmd) Run(env *cmdutil.Env) error {
	if err := env.RequireAuth(); err != nil {
		return err
	}
	return cmdutil.ListPages(env, &c.PageFlags, env.Client().GetAllApiHouseholdsEventsNotificationsGet)
}

// NotifierGetCmd is "mealie household notifier get <id>".
type NotifierGetCmd struct {
	ID string `arg:"" name:"id" help:"Notifier id."`
}

func (c *NotifierGetCmd) OperationIDs() []string {
	return []string{"get_one_api_households_events_notifications__item_id__get"}
}

func (c *NotifierGetCmd) Run(env *cmdutil.Env) error {
	if err := env.RequireAuth(); err != nil {
		return err
	}
	return env.Print(env.Client().GetOneApiHouseholdsEventsNotificationsItemIdGet(env.Ctx, c.ID, nil))
}

// NotifierCreateCmd is "mealie household notifier create".
type NotifierCreateCmd struct {
	cmdutil.DataFlags
	Name       *string `name:"name" help:"Notifier name."`
	AppriseURL *string `name:"apprise-url" placeholder:"URL" help:"Apprise URL the events are sent to."`
}

func (c *NotifierCreateCmd) OperationIDs() []string {
	return []string{"create_one_api_households_events_notifications_post"}
}

func (c *NotifierCreateCmd) Run(env *cmdutil.Env) error {
	if err := env.RequireAuth(); err != nil {
		return err
	}
	body, err := c.Body(env, cmdutil.Fields{"name": c.Name, "appriseUrl": c.AppriseURL})
	if err != nil {
		return err
	}
	return env.Print(env.Client().CreateOneApiHouseholdsEventsNotificationsPostWithBody(env.Ctx, nil, cmdutil.JSON, cmdutil.Reader(body)))
}

// NotifierUpdateCmd is "mealie household notifier update <id>". Event switches live under "options" and are set
// with --data, for example --data '{"options":{"recipeCreated":true}}'.
type NotifierUpdateCmd struct {
	ID string `arg:"" name:"id" help:"Notifier id."`
	cmdutil.UpdateFlags
	Name       *string `name:"name" help:"Notifier name."`
	AppriseURL *string `name:"apprise-url" placeholder:"URL" help:"Apprise URL the events are sent to."`
	Enabled    *bool   `name:"enabled" negatable:"" help:"Enable the notifier."`
}

func (c *NotifierUpdateCmd) OperationIDs() []string {
	return []string{"update_one_api_households_events_notifications__item_id__put"}
}

func (c *NotifierUpdateCmd) Run(env *cmdutil.Env) error {
	if err := env.RequireAuth(); err != nil {
		return err
	}
	client := env.Client()
	fields := cmdutil.Fields{"name": c.Name, "appriseUrl": c.AppriseURL, "enabled": c.Enabled}
	return env.Update(&c.UpdateFlags, fields,
		func() (*http.Response, error) {
			return client.GetOneApiHouseholdsEventsNotificationsItemIdGet(env.Ctx, c.ID, nil)
		},
		func(body io.Reader) (*http.Response, error) {
			return client.UpdateOneApiHouseholdsEventsNotificationsItemIdPutWithBody(env.Ctx, c.ID, nil, cmdutil.JSON, body)
		})
}

// NotifierDeleteCmd is "mealie household notifier delete <id>".
type NotifierDeleteCmd struct {
	ID string `arg:"" name:"id" help:"Notifier id."`
}

func (c *NotifierDeleteCmd) OperationIDs() []string {
	return []string{"delete_one_api_households_events_notifications__item_id__delete"}
}

func (c *NotifierDeleteCmd) Run(env *cmdutil.Env) error {
	if err := env.RequireAuth(); err != nil {
		return err
	}
	return env.Print(env.Client().DeleteOneApiHouseholdsEventsNotificationsItemIdDelete(env.Ctx, c.ID, nil))
}

// NotifierTestCmd is "mealie household notifier test <id>".
type NotifierTestCmd struct {
	ID string `arg:"" name:"id" help:"Notifier id."`
}

func (c *NotifierTestCmd) OperationIDs() []string {
	return []string{"test_notification_api_households_events_notifications__item_id__test_post"}
}

func (c *NotifierTestCmd) Run(env *cmdutil.Env) error {
	if err := env.RequireAuth(); err != nil {
		return err
	}
	return env.Print(env.Client().TestNotificationApiHouseholdsEventsNotificationsItemIdTestPost(env.Ctx, c.ID, nil))
}
