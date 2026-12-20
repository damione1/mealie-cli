package recipesocial

import (
	"github.com/damione1/mealie-cli/internal/cmdutil"
	"github.com/damione1/mealie-cli/internal/mealie"
)

// ShareListCmd is "mealie recipe share list".
type ShareListCmd struct {
	RecipeID *string `name:"recipe-id" placeholder:"ID" help:"Only the tokens of this recipe."`
}

func (c *ShareListCmd) OperationIDs() []string { return []string{"get_all_api_shared_recipes_get"} }

func (c *ShareListCmd) Columns() cmdutil.Columns {
	return cmdutil.Columns{"id", "recipeId", "recipe.slug", "expiresAt"}
}

func (c *ShareListCmd) Run(env *cmdutil.Env) error {
	if err := env.RequireAuth(); err != nil {
		return err
	}
	return env.Print(env.Client().GetAllApiSharedRecipesGet(env.Ctx, &mealie.GetAllApiSharedRecipesGetParams{RecipeId: c.RecipeID}))
}

// ShareGetCmd is "mealie recipe share get".
type ShareGetCmd struct {
	ID string `arg:"" name:"id" help:"Share token id."`
}

func (c *ShareGetCmd) OperationIDs() []string {
	return []string{"get_one_api_shared_recipes__item_id__get"}
}

func (c *ShareGetCmd) Run(env *cmdutil.Env) error {
	if err := env.RequireAuth(); err != nil {
		return err
	}
	return env.Print(env.Client().GetOneApiSharedRecipesItemIdGet(env.Ctx, c.ID, nil))
}

// ShareCreateCmd is "mealie recipe share create".
type ShareCreateCmd struct {
	cmdutil.DataFlags
	RecipeID  *string `name:"recipe-id" placeholder:"ID" help:"Recipe id (recipeId)."`
	ExpiresAt *string `name:"expires-at" placeholder:"RFC3339" help:"Expiry time (expiresAt), the server default otherwise."`
}

func (c *ShareCreateCmd) OperationIDs() []string {
	return []string{"create_one_api_shared_recipes_post"}
}

func (c *ShareCreateCmd) Run(env *cmdutil.Env) error {
	if err := env.RequireAuth(); err != nil {
		return err
	}
	body, err := c.Body(env, cmdutil.Fields{"recipeId": c.RecipeID, "expiresAt": c.ExpiresAt})
	if err != nil {
		return err
	}
	return env.Print(env.Client().CreateOneApiSharedRecipesPostWithBody(env.Ctx, nil, cmdutil.JSON, cmdutil.Reader(body)))
}

// ShareDeleteCmd is "mealie recipe share delete".
type ShareDeleteCmd struct {
	ID string `arg:"" name:"id" help:"Share token id."`
}

func (c *ShareDeleteCmd) OperationIDs() []string {
	return []string{"delete_one_api_shared_recipes__item_id__delete"}
}

func (c *ShareDeleteCmd) Run(env *cmdutil.Env) error {
	if err := env.RequireAuth(); err != nil {
		return err
	}
	return env.Print(env.Client().DeleteOneApiSharedRecipesItemIdDelete(env.Ctx, c.ID, nil))
}

// ShareViewCmd is "mealie recipe share view".
type ShareViewCmd struct {
	Token string `arg:"" name:"token" help:"Share token id."`
}

func (c *ShareViewCmd) OperationIDs() []string {
	return []string{"get_shared_recipe_api_recipes_shared__token_id__get"}
}

func (c *ShareViewCmd) Run(env *cmdutil.Env) error {
	return env.Print(env.Client().GetSharedRecipeApiRecipesSharedTokenIdGet(env.Ctx, c.Token))
}

// ShareZipCmd is "mealie recipe share zip".
type ShareZipCmd struct {
	cmdutil.OutFlags
	Token string `arg:"" name:"token" help:"Share token id."`
}

func (c *ShareZipCmd) OperationIDs() []string {
	return []string{"get_shared_recipe_as_zip_api_recipes_shared__token_id__zip_get"}
}

func (c *ShareZipCmd) Run(env *cmdutil.Env) error {
	return env.Print(env.Client().GetSharedRecipeAsZipApiRecipesSharedTokenIdZipGet(env.Ctx, c.Token))
}
