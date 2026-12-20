package recipe

import (
	"github.com/damione1/mealie-cli/internal/cmdutil"
)

// BulkCmd is "mealie recipe bulk".
type BulkCmd struct {
	Tag            BulkTagCmd            `cmd:"" help:"Add tags to recipes."`
	Categorize     BulkCategorizeCmd     `cmd:"" help:"Add categories to recipes."`
	Settings       BulkSettingsCmd       `cmd:"" help:"Set the settings of recipes."`
	Delete         BulkDeleteCmd         `cmd:"" help:"Delete recipes (requires --yes)."`
	Export         BulkExportCmd         `cmd:"" help:"Start an export of recipes."`
	ExportList     BulkExportListCmd     `cmd:"" name:"export-list" help:"List recipe exports."`
	ExportDownload BulkExportDownloadCmd `cmd:"" name:"export-download" help:"Get a download token for an export (fetch it with 'media download')."`
	ExportPurge    BulkExportPurgeCmd    `cmd:"" name:"export-purge" help:"Delete every recipe export (requires --yes)."`
}

// RecipesFlag selects the recipes of a bulk action.
type RecipesFlag struct {
	Recipe []string `name:"recipe" sep:"none" placeholder:"SLUG" help:"Recipe slug (repeatable)."`
}

func (r *RecipesFlag) fields() cmdutil.Fields { return cmdutil.Fields{"recipes": r.Recipe} }

func bulkBody(env *cmdutil.Env, d *cmdutil.DataFlags, fields cmdutil.Fields) (any, error) {
	if err := env.RequireAuth(); err != nil {
		return nil, err
	}
	return d.Body(env, fields)
}

// BulkTagCmd is "mealie recipe bulk tag".
type BulkTagCmd struct {
	RecipesFlag
	cmdutil.DataFlags
}

func (c *BulkTagCmd) Help() string {
	return `Tags are objects: --data '{"tags": [{"id": "...", "name": "Quick", "slug": "quick"}]}' --recipe pasta`
}

func (c *BulkTagCmd) OperationIDs() []string {
	return []string{"bulk_tag_recipes_api_recipes_bulk_actions_tag_post"}
}

func (c *BulkTagCmd) Run(env *cmdutil.Env) error {
	body, err := bulkBody(env, &c.DataFlags, c.RecipesFlag.fields())
	if err != nil {
		return err
	}
	return env.Print(env.Client().BulkTagRecipesApiRecipesBulkActionsTagPostWithBody(env.Ctx, nil, cmdutil.JSON, cmdutil.Reader(body)))
}

// BulkCategorizeCmd is "mealie recipe bulk categorize".
type BulkCategorizeCmd struct {
	RecipesFlag
	cmdutil.DataFlags
}

func (c *BulkCategorizeCmd) Help() string {
	return `Categories are objects: --data '{"categories": [{"id": "...", "name": "Dinner", "slug": "dinner"}]}' --recipe pasta`
}

func (c *BulkCategorizeCmd) OperationIDs() []string {
	return []string{"bulk_categorize_recipes_api_recipes_bulk_actions_categorize_post"}
}

func (c *BulkCategorizeCmd) Run(env *cmdutil.Env) error {
	body, err := bulkBody(env, &c.DataFlags, c.RecipesFlag.fields())
	if err != nil {
		return err
	}
	return env.Print(env.Client().BulkCategorizeRecipesApiRecipesBulkActionsCategorizePostWithBody(env.Ctx, nil, cmdutil.JSON, cmdutil.Reader(body)))
}

// BulkSettingsCmd is "mealie recipe bulk settings".
type BulkSettingsCmd struct {
	RecipesFlag
	cmdutil.DataFlags
	Public          *bool `name:"public" negatable:"" help:"Recipe is public."`
	ShowNutrition   *bool `name:"show-nutrition" negatable:"" help:"Show nutrition."`
	ShowAssets      *bool `name:"show-assets" negatable:"" help:"Show assets."`
	LandscapeView   *bool `name:"landscape-view" negatable:"" help:"Landscape view."`
	DisableComments *bool `name:"disable-comments" negatable:"" help:"Disable comments."`
	Locked          *bool `name:"locked" negatable:"" help:"Lock the recipe."`
}

func (c *BulkSettingsCmd) OperationIDs() []string {
	return []string{"bulk_settings_recipes_api_recipes_bulk_actions_settings_post"}
}

func (c *BulkSettingsCmd) Run(env *cmdutil.Env) error {
	fields := c.RecipesFlag.fields()
	fields["settings.public"] = c.Public
	fields["settings.showNutrition"] = c.ShowNutrition
	fields["settings.showAssets"] = c.ShowAssets
	fields["settings.landscapeView"] = c.LandscapeView
	fields["settings.disableComments"] = c.DisableComments
	fields["settings.locked"] = c.Locked
	body, err := bulkBody(env, &c.DataFlags, fields)
	if err != nil {
		return err
	}
	return env.Print(env.Client().BulkSettingsRecipesApiRecipesBulkActionsSettingsPostWithBody(env.Ctx, nil, cmdutil.JSON, cmdutil.Reader(body)))
}

// BulkDeleteCmd is "mealie recipe bulk delete --yes".
type BulkDeleteCmd struct {
	RecipesFlag
	cmdutil.DataFlags
	cmdutil.YesFlag
}

func (c *BulkDeleteCmd) OperationIDs() []string {
	return []string{"bulk_delete_recipes_api_recipes_bulk_actions_delete_post"}
}

func (c *BulkDeleteCmd) Run(env *cmdutil.Env) error {
	if err := c.Confirm("recipe bulk delete"); err != nil {
		return err
	}
	body, err := bulkBody(env, &c.DataFlags, c.RecipesFlag.fields())
	if err != nil {
		return err
	}
	return env.Print(env.Client().BulkDeleteRecipesApiRecipesBulkActionsDeletePostWithBody(env.Ctx, nil, cmdutil.JSON, cmdutil.Reader(body)))
}

// BulkExportCmd is "mealie recipe bulk export".
type BulkExportCmd struct {
	RecipesFlag
	cmdutil.DataFlags
	ExportType *string `name:"export-type" placeholder:"json" help:"Export format (json)."`
}

func (c *BulkExportCmd) OperationIDs() []string {
	return []string{"bulk_export_recipes_api_recipes_bulk_actions_export_post"}
}

func (c *BulkExportCmd) Run(env *cmdutil.Env) error {
	fields := c.RecipesFlag.fields()
	fields["exportType"] = c.ExportType
	body, err := bulkBody(env, &c.DataFlags, fields)
	if err != nil {
		return err
	}
	return env.Print(env.Client().BulkExportRecipesApiRecipesBulkActionsExportPostWithBody(env.Ctx, nil, cmdutil.JSON, cmdutil.Reader(body)))
}

// BulkExportListCmd is "mealie recipe bulk export-list".
type BulkExportListCmd struct{}

func (c *BulkExportListCmd) OperationIDs() []string {
	return []string{"get_exported_data_api_recipes_bulk_actions_export_get"}
}

func (c *BulkExportListCmd) Columns() cmdutil.Columns {
	return cmdutil.Columns{"id", "name", "filename", "size", "expires"}
}

func (c *BulkExportListCmd) Run(env *cmdutil.Env) error {
	if err := env.RequireAuth(); err != nil {
		return err
	}
	return env.Print(env.Client().GetExportedDataApiRecipesBulkActionsExportGet(env.Ctx, nil))
}

// BulkExportDownloadCmd is "mealie recipe bulk export-download <export-id>".
type BulkExportDownloadCmd struct {
	ExportID string `arg:"" name:"export-id" help:"Export id (see 'recipe bulk export-list')."`
}

func (c *BulkExportDownloadCmd) OperationIDs() []string {
	return []string{"get_exported_data_token_api_recipes_bulk_actions_export__export_id__download_get"}
}

func (c *BulkExportDownloadCmd) Run(env *cmdutil.Env) error {
	if err := env.RequireAuth(); err != nil {
		return err
	}
	return env.Print(env.Client().GetExportedDataTokenApiRecipesBulkActionsExportExportIdDownloadGet(env.Ctx, c.ExportID, nil))
}

// BulkExportPurgeCmd is "mealie recipe bulk export-purge --yes".
type BulkExportPurgeCmd struct {
	cmdutil.YesFlag
}

func (c *BulkExportPurgeCmd) OperationIDs() []string {
	return []string{"purge_export_data_api_recipes_bulk_actions_export_purge_delete"}
}

func (c *BulkExportPurgeCmd) Run(env *cmdutil.Env) error {
	if err := c.Confirm("recipe bulk export-purge"); err != nil {
		return err
	}
	if err := env.RequireAuth(); err != nil {
		return err
	}
	return env.Print(env.Client().PurgeExportDataApiRecipesBulkActionsExportPurgeDelete(env.Ctx, nil))
}

// ParseCmd is "mealie recipe parse".
type ParseCmd struct {
	Ingredient  ParseIngredientCmd  `cmd:"" help:"Parse one ingredient line."`
	Ingredients ParseIngredientsCmd `cmd:"" help:"Parse several ingredient lines."`
}

// ParserFlag selects the server side ingredient parser.
type ParserFlag struct {
	Parser *string `name:"parser" enum:"nlp,brute,openai" optional:"" placeholder:"nlp|brute|openai" help:"Parser to use (server default: nlp)."`
}

// ParseIngredientCmd is "mealie recipe parse ingredient <text>".
type ParseIngredientCmd struct {
	Text string `arg:"" name:"text" help:"Ingredient line, for example \"2 cups flour\"."`
	ParserFlag
}

func (c *ParseIngredientCmd) OperationIDs() []string {
	return []string{"parse_ingredient_api_parser_ingredient_post"}
}

func (c *ParseIngredientCmd) Run(env *cmdutil.Env) error {
	if err := env.RequireAuth(); err != nil {
		return err
	}
	body := map[string]any{"ingredient": c.Text}
	if c.Parser != nil {
		body["parser"] = *c.Parser
	}
	return env.Print(env.Client().ParseIngredientApiParserIngredientPostWithBody(env.Ctx, nil, cmdutil.JSON, cmdutil.Reader(body)))
}

// ParseIngredientsCmd is "mealie recipe parse ingredients <text>...".
type ParseIngredientsCmd struct {
	Texts []string `arg:"" name:"text" sep:"none" help:"Ingredient lines."`
	ParserFlag
}

func (c *ParseIngredientsCmd) OperationIDs() []string {
	return []string{"parse_ingredients_api_parser_ingredients_post"}
}

func (c *ParseIngredientsCmd) Run(env *cmdutil.Env) error {
	if err := env.RequireAuth(); err != nil {
		return err
	}
	body := map[string]any{"ingredients": c.Texts}
	if c.Parser != nil {
		body["parser"] = *c.Parser
	}
	return env.Print(env.Client().ParseIngredientsApiParserIngredientsPostWithBody(env.Ctx, nil, cmdutil.JSON, cmdutil.Reader(body)))
}
