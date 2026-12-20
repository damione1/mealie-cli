package household

import (
	"io"
	"net/http"

	"github.com/damione1/mealie-cli/internal/cmdutil"
)

// ActionCmd is "mealie household action".
type ActionCmd struct {
	List    ActionListCmd    `cmd:"" help:"List recipe actions."`
	Get     ActionGetCmd     `cmd:"" help:"Show a recipe action."`
	Create  ActionCreateCmd  `cmd:"" help:"Create a recipe action."`
	Update  ActionUpdateCmd  `cmd:"" help:"Update a recipe action (read, merge, write)."`
	Delete  ActionDeleteCmd  `cmd:"" help:"Delete a recipe action."`
	Trigger ActionTriggerCmd `cmd:"" help:"Run a recipe action on a recipe."`
}

// actionFields are the body flags shared by create and update. The target is --target-url because --url is
// the global server flag.
type actionFields struct {
	Title      *string `name:"title" help:"Action title."`
	TargetURL  *string `name:"target-url" placeholder:"URL" help:"Action URL (body key url)."`
	ActionType *string `name:"action-type" placeholder:"link|post" help:"Action type: link or post."`
}

func (f *actionFields) fields() cmdutil.Fields {
	return cmdutil.Fields{"title": f.Title, "url": f.TargetURL, "actionType": f.ActionType}
}

// ActionListCmd is "mealie household action list".
type ActionListCmd struct {
	cmdutil.PageFlags
}

func (c *ActionListCmd) OperationIDs() []string {
	return []string{"get_all_api_households_recipe_actions_get"}
}

func (c *ActionListCmd) Columns() cmdutil.Columns {
	return cmdutil.Columns{"id", "title", "actionType", "url"}
}

func (c *ActionListCmd) Run(env *cmdutil.Env) error {
	if err := env.RequireAuth(); err != nil {
		return err
	}
	return cmdutil.ListPages(env, &c.PageFlags, env.Client().GetAllApiHouseholdsRecipeActionsGet)
}

// ActionGetCmd is "mealie household action get <id>".
type ActionGetCmd struct {
	ID string `arg:"" name:"id" help:"Recipe action id."`
}

func (c *ActionGetCmd) OperationIDs() []string {
	return []string{"get_one_api_households_recipe_actions__item_id__get"}
}

func (c *ActionGetCmd) Run(env *cmdutil.Env) error {
	if err := env.RequireAuth(); err != nil {
		return err
	}
	return env.Print(env.Client().GetOneApiHouseholdsRecipeActionsItemIdGet(env.Ctx, c.ID, nil))
}

// ActionCreateCmd is "mealie household action create".
type ActionCreateCmd struct {
	cmdutil.DataFlags
	actionFields
}

func (c *ActionCreateCmd) OperationIDs() []string {
	return []string{"create_one_api_households_recipe_actions_post"}
}

func (c *ActionCreateCmd) Run(env *cmdutil.Env) error {
	if err := env.RequireAuth(); err != nil {
		return err
	}
	body, err := c.Body(env, c.fields())
	if err != nil {
		return err
	}
	return env.Print(env.Client().CreateOneApiHouseholdsRecipeActionsPostWithBody(env.Ctx, nil, cmdutil.JSON, cmdutil.Reader(body)))
}

// ActionUpdateCmd is "mealie household action update <id>".
type ActionUpdateCmd struct {
	ID string `arg:"" name:"id" help:"Recipe action id."`
	cmdutil.UpdateFlags
	actionFields
}

func (c *ActionUpdateCmd) OperationIDs() []string {
	return []string{"update_one_api_households_recipe_actions__item_id__put"}
}

func (c *ActionUpdateCmd) Run(env *cmdutil.Env) error {
	if err := env.RequireAuth(); err != nil {
		return err
	}
	client := env.Client()
	return env.Update(&c.UpdateFlags, c.fields(),
		func() (*http.Response, error) {
			return client.GetOneApiHouseholdsRecipeActionsItemIdGet(env.Ctx, c.ID, nil)
		},
		func(body io.Reader) (*http.Response, error) {
			return client.UpdateOneApiHouseholdsRecipeActionsItemIdPutWithBody(env.Ctx, c.ID, nil, cmdutil.JSON, body)
		})
}

// ActionDeleteCmd is "mealie household action delete <id>".
type ActionDeleteCmd struct {
	ID string `arg:"" name:"id" help:"Recipe action id."`
}

func (c *ActionDeleteCmd) OperationIDs() []string {
	return []string{"delete_one_api_households_recipe_actions__item_id__delete"}
}

func (c *ActionDeleteCmd) Run(env *cmdutil.Env) error {
	if err := env.RequireAuth(); err != nil {
		return err
	}
	return env.Print(env.Client().DeleteOneApiHouseholdsRecipeActionsItemIdDelete(env.Ctx, c.ID, nil))
}

// ActionTriggerCmd is "mealie household action trigger <id> <recipe-slug>".
type ActionTriggerCmd struct {
	ID         string `arg:"" name:"id" help:"Recipe action id."`
	RecipeSlug string `arg:"" name:"recipe-slug" help:"Recipe slug."`
	cmdutil.DataFlags
	Scale *float64 `name:"scale" help:"Recipe scale sent to the action (body key recipe_scale)."`
}

func (c *ActionTriggerCmd) OperationIDs() []string {
	return []string{"trigger_action_api_households_recipe_actions__item_id__trigger__recipe_slug__post"}
}

func (c *ActionTriggerCmd) Run(env *cmdutil.Env) error {
	if err := env.RequireAuth(); err != nil {
		return err
	}
	body, err := c.Body(env, cmdutil.Fields{"recipe_scale": c.Scale})
	if err != nil {
		return err
	}
	return env.Print(env.Client().TriggerActionApiHouseholdsRecipeActionsItemIdTriggerRecipeSlugPostWithBody(env.Ctx, c.ID, c.RecipeSlug, nil, cmdutil.JSON, cmdutil.Reader(body)))
}
