// Package recipe implements "mealie recipe": recipe CRUD, imports, images, assets, exports, bulk actions and the
// ingredient parser.
package recipe

import (
	"context"
	"io"
	"net/http"
	"time"

	"github.com/damione1/mealie-cli/internal/cmdutil"
	"github.com/damione1/mealie-cli/internal/mealie"
)

// Cmd is the "mealie recipe" command group. Comment, Timeline and Share are siblings declared by the root.
type Cmd struct {
	List       ListCmd       `cmd:"" help:"List recipes with filters and pagination."`
	Get        GetCmd        `cmd:"" help:"Get a recipe by slug."`
	Create     CreateCmd     `cmd:"" help:"Create a recipe from a name and print its slug."`
	Update     UpdateCmd     `cmd:"" help:"Update a recipe (read, merge, write; --replace sends the body as given)."`
	Patch      PatchCmd      `cmd:"" help:"Patch a recipe with the given fields only."`
	UpdateMany UpdateManyCmd `cmd:"" name:"update-many" help:"Replace several recipes (body is a JSON array)."`
	PatchMany  PatchManyCmd  `cmd:"" name:"patch-many" help:"Patch several recipes (body is a JSON array)."`
	Delete     DeleteCmd     `cmd:"" help:"Delete a recipe."`
	Duplicate  DuplicateCmd  `cmd:"" help:"Duplicate a recipe."`
	LastMade   LastMadeCmd   `cmd:"" name:"last-made" help:"Set when a recipe was last made (default now)."`
	Suggest    SuggestCmd    `cmd:"" help:"Suggest recipes from the foods and tools at hand."`
	Import     ImportCmd     `cmd:"" help:"Create recipes from URLs, HTML, JSON, zip archives or AI."`
	Image      ImageCmd      `cmd:"" help:"Upload, scrape or delete the recipe image."`
	Asset      AssetCmd      `cmd:"" help:"Attach assets to a recipe."`
	Export     ExportCmd     `cmd:"" help:"Export a recipe with a template or as PDF."`
	Bulk       BulkCmd       `cmd:"" help:"Bulk actions on several recipes."`
	Parse      ParseCmd      `cmd:"" help:"Parse ingredient text into structured ingredients."`
}

var listColumns = cmdutil.Columns{"id", "slug", "name", "totalTime", "rating"}

// ListCmd is "mealie recipe list".
type ListCmd struct {
	cmdutil.PageFlags
	Category             []string `name:"category" sep:"none" placeholder:"ID|SLUG" help:"Filter by category id or slug (repeatable)."`
	Tag                  []string `name:"tag" sep:"none" placeholder:"ID|SLUG" help:"Filter by tag id or slug (repeatable)."`
	Tool                 []string `name:"tool" sep:"none" placeholder:"ID|SLUG" help:"Filter by tool id or slug (repeatable)."`
	Food                 []string `name:"food" sep:"none" placeholder:"ID|SLUG" help:"Filter by food id or slug (repeatable)."`
	Household            []string `name:"household" sep:"none" placeholder:"ID|SLUG" help:"Filter by household id or slug (repeatable)."`
	Cookbook             *string  `name:"cookbook" placeholder:"ID|SLUG" help:"Only recipes of this cookbook."`
	Search               *string  `name:"search" placeholder:"TEXT" help:"Full text search."`
	RequireAllCategories *bool    `name:"require-all-categories" help:"Match every --category instead of any."`
	RequireAllTags       *bool    `name:"require-all-tags" help:"Match every --tag instead of any."`
	RequireAllTools      *bool    `name:"require-all-tools" help:"Match every --tool instead of any."`
	RequireAllFoods      *bool    `name:"require-all-foods" help:"Match every --food instead of any."`
}

func (c *ListCmd) OperationIDs() []string { return []string{"get_all_api_recipes_get"} }

func (c *ListCmd) Columns() cmdutil.Columns { return listColumns }

func (c *ListCmd) Run(env *cmdutil.Env) error {
	if err := env.RequireAuth(); err != nil {
		return err
	}
	params := &mealie.GetAllApiRecipesGetParams{
		Search:               c.Search,
		RequireAllCategories: c.RequireAllCategories,
		RequireAllTags:       c.RequireAllTags,
		RequireAllTools:      c.RequireAllTools,
		RequireAllFoods:      c.RequireAllFoods,
	}
	if err := c.Fill(params); err != nil {
		return err
	}
	// The id-or-slug filters are unions in the generated params, so they are added to the query directly.
	filters := func(_ context.Context, req *http.Request) error {
		q := req.URL.Query()
		for key, values := range map[string][]string{
			"categories": c.Category, "tags": c.Tag, "tools": c.Tool, "foods": c.Food, "households": c.Household,
		} {
			for _, v := range values {
				q.Add(key, v)
			}
		}
		if c.Cookbook != nil {
			q.Set("cookbook", *c.Cookbook)
		}
		req.URL.RawQuery = q.Encode()
		return nil
	}
	return env.PrintPages(&c.PageFlags, func(edit mealie.RequestEditorFn) (*http.Response, error) {
		return env.Client().GetAllApiRecipesGet(env.Ctx, params, filters, edit)
	})
}

// GetCmd is "mealie recipe get <slug>".
type GetCmd struct {
	Slug string `arg:"" help:"Recipe slug."`
}

func (c *GetCmd) OperationIDs() []string { return []string{"get_one_api_recipes__slug__get"} }

func (c *GetCmd) Run(env *cmdutil.Env) error {
	if err := env.RequireAuth(); err != nil {
		return err
	}
	return env.Print(env.Client().GetOneApiRecipesSlugGet(env.Ctx, c.Slug, nil))
}

// CreateCmd is "mealie recipe create".
type CreateCmd struct {
	cmdutil.DataFlags
	Name *string `name:"name" help:"Recipe name."`
}

func (c *CreateCmd) OperationIDs() []string { return []string{"create_one_api_recipes_post"} }

func (c *CreateCmd) Run(env *cmdutil.Env) error {
	if err := env.RequireAuth(); err != nil {
		return err
	}
	body, err := c.Body(env, cmdutil.Fields{"name": c.Name})
	if err != nil {
		return err
	}
	return env.Print(env.Client().CreateOneApiRecipesPostWithBody(env.Ctx, nil, cmdutil.JSON, cmdutil.Reader(body)))
}

// RecipeFields are the field flags shared by update and patch.
type RecipeFields struct {
	Name           *string  `name:"name" help:"Recipe name."`
	Description    *string  `name:"description" help:"Description."`
	RecipeYield    *string  `name:"recipe-yield" placeholder:"TEXT" help:"Yield text, for example \"4 servings\"."`
	RecipeServings *float64 `name:"recipe-servings" placeholder:"N" help:"Number of servings."`
	TotalTime      *string  `name:"total-time" placeholder:"TEXT" help:"Total time text."`
	PrepTime       *string  `name:"prep-time" placeholder:"TEXT" help:"Preparation time text."`
	PerformTime    *string  `name:"perform-time" placeholder:"TEXT" help:"Cooking time text."`
	OrgURL         *string  `name:"org-url" placeholder:"URL" help:"Original recipe URL."`
	Rating         *float64 `name:"rating" placeholder:"N" help:"Rating."`
}

func (f *RecipeFields) fields() cmdutil.Fields {
	return cmdutil.Fields{
		"name":           f.Name,
		"description":    f.Description,
		"recipeYield":    f.RecipeYield,
		"recipeServings": f.RecipeServings,
		"totalTime":      f.TotalTime,
		"prepTime":       f.PrepTime,
		"performTime":    f.PerformTime,
		"orgURL":         f.OrgURL,
		"rating":         f.Rating,
	}
}

// UpdateCmd is "mealie recipe update <slug>".
type UpdateCmd struct {
	Slug string `arg:"" help:"Recipe slug."`
	cmdutil.UpdateFlags
	RecipeFields
}

func (c *UpdateCmd) OperationIDs() []string { return []string{"update_one_api_recipes__slug__put"} }

func (c *UpdateCmd) Run(env *cmdutil.Env) error {
	if err := env.RequireAuth(); err != nil {
		return err
	}
	return env.Update(&c.UpdateFlags, c.fields(),
		func() (*http.Response, error) { return env.Client().GetOneApiRecipesSlugGet(env.Ctx, c.Slug, nil) },
		func(body io.Reader) (*http.Response, error) {
			return env.Client().UpdateOneApiRecipesSlugPutWithBody(env.Ctx, c.Slug, nil, cmdutil.JSON, body)
		})
}

// PatchCmd is "mealie recipe patch <slug>".
type PatchCmd struct {
	Slug string `arg:"" help:"Recipe slug."`
	cmdutil.DataFlags
	RecipeFields
}

func (c *PatchCmd) OperationIDs() []string { return []string{"patch_one_api_recipes__slug__patch"} }

func (c *PatchCmd) Run(env *cmdutil.Env) error {
	if err := env.RequireAuth(); err != nil {
		return err
	}
	body, err := c.Body(env, c.fields())
	if err != nil {
		return err
	}
	return env.Print(env.Client().PatchOneApiRecipesSlugPatchWithBody(env.Ctx, c.Slug, nil, cmdutil.JSON, cmdutil.Reader(body)))
}

// UpdateManyCmd is "mealie recipe update-many".
type UpdateManyCmd struct {
	cmdutil.DataFlags
}

func (c *UpdateManyCmd) OperationIDs() []string { return []string{"update_many_api_recipes_put"} }

func (c *UpdateManyCmd) Run(env *cmdutil.Env) error {
	body, err := arrayBody(env, &c.DataFlags)
	if err != nil {
		return err
	}
	return env.Print(env.Client().UpdateManyApiRecipesPutWithBody(env.Ctx, nil, cmdutil.JSON, cmdutil.Reader(body)))
}

// PatchManyCmd is "mealie recipe patch-many".
type PatchManyCmd struct {
	cmdutil.DataFlags
}

func (c *PatchManyCmd) OperationIDs() []string { return []string{"patch_many_api_recipes_patch"} }

func (c *PatchManyCmd) Run(env *cmdutil.Env) error {
	body, err := arrayBody(env, &c.DataFlags)
	if err != nil {
		return err
	}
	return env.Print(env.Client().PatchManyApiRecipesPatchWithBody(env.Ctx, nil, cmdutil.JSON, cmdutil.Reader(body)))
}

func arrayBody(env *cmdutil.Env, d *cmdutil.DataFlags) (any, error) {
	if err := env.RequireAuth(); err != nil {
		return nil, err
	}
	if !d.HasData() {
		return nil, cmdutil.Usagef("--data or --file with a JSON array of recipes is required")
	}
	body, err := d.Body(env, nil)
	if err != nil {
		return nil, err
	}
	if _, ok := body.([]any); !ok {
		return nil, cmdutil.Usagef("the body must be a JSON array of recipes")
	}
	return body, nil
}

// DeleteCmd is "mealie recipe delete <slug>".
type DeleteCmd struct {
	Slug string `arg:"" help:"Recipe slug."`
}

func (c *DeleteCmd) OperationIDs() []string { return []string{"delete_one_api_recipes__slug__delete"} }

func (c *DeleteCmd) Run(env *cmdutil.Env) error {
	if err := env.RequireAuth(); err != nil {
		return err
	}
	return env.Print(env.Client().DeleteOneApiRecipesSlugDelete(env.Ctx, c.Slug, nil))
}

// DuplicateCmd is "mealie recipe duplicate <slug>".
type DuplicateCmd struct {
	Slug string `arg:"" help:"Recipe slug."`
	cmdutil.DataFlags
	Name *string `name:"name" help:"Name of the copy (default: the server picks one)."`
}

func (c *DuplicateCmd) OperationIDs() []string {
	return []string{"duplicate_one_api_recipes__slug__duplicate_post"}
}

func (c *DuplicateCmd) Run(env *cmdutil.Env) error {
	if err := env.RequireAuth(); err != nil {
		return err
	}
	body, err := c.Body(env, cmdutil.Fields{"name": c.Name})
	if err != nil {
		return err
	}
	return env.Print(env.Client().DuplicateOneApiRecipesSlugDuplicatePostWithBody(env.Ctx, c.Slug, nil, cmdutil.JSON, cmdutil.Reader(body)))
}

// LastMadeCmd is "mealie recipe last-made <slug>".
type LastMadeCmd struct {
	Slug      string  `arg:"" help:"Recipe slug."`
	Timestamp *string `name:"timestamp" placeholder:"RFC3339" help:"When the recipe was made (default now)."`
	cmdutil.DataFlags
}

func (c *LastMadeCmd) OperationIDs() []string {
	return []string{"update_last_made_api_recipes__slug__last_made_patch"}
}

func (c *LastMadeCmd) Run(env *cmdutil.Env) error {
	if err := env.RequireAuth(); err != nil {
		return err
	}
	body, err := c.Body(env, cmdutil.Fields{"timestamp": c.Timestamp})
	if err != nil {
		return err
	}
	if obj, ok := body.(map[string]any); ok {
		if _, set := obj["timestamp"]; !set {
			obj["timestamp"] = time.Now().UTC().Format(time.RFC3339)
		}
	}
	return env.Print(env.Client().UpdateLastMadeApiRecipesSlugLastMadePatchWithBody(env.Ctx, c.Slug, nil, cmdutil.JSON, cmdutil.Reader(body)))
}

// SuggestCmd is "mealie recipe suggest".
type SuggestCmd struct {
	cmdutil.PageFlags
	Food                 []string `name:"food" sep:"none" placeholder:"ID" help:"Food id at hand (repeatable)."`
	Tool                 []string `name:"tool" sep:"none" placeholder:"ID" help:"Tool id at hand (repeatable)."`
	Limit                *int     `name:"limit" help:"Maximum number of suggestions."`
	MaxMissingFoods      *int     `name:"max-missing-foods" help:"Maximum number of missing foods."`
	MaxMissingTools      *int     `name:"max-missing-tools" help:"Maximum number of missing tools."`
	IncludeFoodsOnHand   *bool    `name:"include-foods-on-hand" help:"Count foods marked on hand as available."`
	IncludeToolsOnHand   *bool    `name:"include-tools-on-hand" help:"Count tools marked on hand as available."`
	IncludeSubstitutions *bool    `name:"include-substitutions" help:"Allow food substitutions."`
}

func (c *SuggestCmd) OperationIDs() []string {
	return []string{"suggest_recipes_api_recipes_suggestions_get"}
}

func (c *SuggestCmd) Run(env *cmdutil.Env) error {
	if err := env.RequireAuth(); err != nil {
		return err
	}
	if c.All {
		return cmdutil.Usagef("--all is not supported by this command, use --limit")
	}
	params := &mealie.SuggestRecipesApiRecipesSuggestionsGetParams{
		Limit:                c.Limit,
		MaxMissingFoods:      c.MaxMissingFoods,
		MaxMissingTools:      c.MaxMissingTools,
		IncludeFoodsOnHand:   c.IncludeFoodsOnHand,
		IncludeToolsOnHand:   c.IncludeToolsOnHand,
		IncludeSubstitutions: c.IncludeSubstitutions,
	}
	if len(c.Food) > 0 {
		params.Foods = &c.Food
	}
	if len(c.Tool) > 0 {
		params.Tools = &c.Tool
	}
	if err := c.Fill(params); err != nil {
		return err
	}
	return env.Print(env.Client().SuggestRecipesApiRecipesSuggestionsGet(env.Ctx, params))
}
