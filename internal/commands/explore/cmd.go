// Package explore implements "mealie explore": public, read only browsing of a group.
package explore

import (
	"context"
	"net/http"
	"net/url"
	"strings"

	"github.com/alecthomas/kong"

	"github.com/damione1/mealie-cli/internal/cmdutil"
	"github.com/damione1/mealie-cli/internal/mealie"
)

// Cmd is the "mealie explore" command group.
type Cmd struct {
	Group string `name:"group" required:"" env:"MEALIE_GROUP_SLUG" placeholder:"SLUG" help:"Slug of the group to browse."`

	Recipe    RecipeCmd    `cmd:"" help:"Public recipes."`
	Food      FoodCmd      `cmd:"" help:"Public foods."`
	Tag       TagCmd       `cmd:"" help:"Public tags."`
	Category  CategoryCmd  `cmd:"" help:"Public categories."`
	Tool      ToolCmd      `cmd:"" help:"Public tools."`
	Label     LabelCmd     `cmd:"" help:"Public labels."`
	Cookbook  CookbookCmd  `cmd:"" help:"Public cookbooks."`
	Household HouseholdCmd `cmd:"" help:"Public households."`
}

// AfterApply hands the group slug to the selected leaf, so leaves keep the plain Run(env) signature.
func (c *Cmd) AfterApply(kctx *kong.Context) error {
	if node := kctx.Selected(); node != nil && node.Target.CanAddr() {
		if g, ok := node.Target.Addr().Interface().(grouped); ok {
			g.setGroup(c.Group)
		}
	}
	return nil
}

type grouped interface{ setGroup(string) }

// groupSlug is embedded by every leaf to receive the --group value.
type groupSlug struct{ slug string }

func (g *groupSlug) setGroup(s string) { g.slug = s }

// searchFlag is the --search filter of list commands.
type searchFlag struct {
	Search *string `name:"search" placeholder:"TEXT" help:"Search text."`
}

// RecipeCmd is "mealie explore recipe".
type RecipeCmd struct {
	List    RecipeListCmd    `cmd:"" help:"List public recipes."`
	Get     RecipeGetCmd     `cmd:"" help:"Show one public recipe."`
	Suggest RecipeSuggestCmd `cmd:"" help:"Suggest recipes from the foods and tools you have."`
}

// RecipeListCmd is "mealie explore recipe list".
type RecipeListCmd struct {
	groupSlug
	cmdutil.PageFlags
	searchFlag
	Category             []string `name:"category" placeholder:"ID|SLUG" help:"Filter by category id or slug (repeatable)."`
	Tag                  []string `name:"tag" placeholder:"ID|SLUG" help:"Filter by tag id or slug (repeatable)."`
	Tool                 []string `name:"tool" placeholder:"ID|SLUG" help:"Filter by tool id or slug (repeatable)."`
	Food                 []string `name:"food" placeholder:"ID|SLUG" help:"Filter by food id or slug (repeatable)."`
	Household            []string `name:"household" placeholder:"ID|SLUG" help:"Filter by household id or slug (repeatable)."`
	Cookbook             *string  `name:"cookbook" placeholder:"ID|SLUG" help:"Only recipes of this cookbook."`
	RequireAllCategories *bool    `name:"require-all-categories" help:"Match every given category instead of any."`
	RequireAllTags       *bool    `name:"require-all-tags" help:"Match every given tag instead of any."`
	RequireAllTools      *bool    `name:"require-all-tools" help:"Match every given tool instead of any."`
	RequireAllFoods      *bool    `name:"require-all-foods" help:"Match every given food instead of any."`
}

func (c *RecipeListCmd) OperationIDs() []string {
	return []string{"get_all_api_explore_groups__group_slug__recipes_get"}
}

func (c *RecipeListCmd) Columns() cmdutil.Columns { return cmdutil.Columns{"id", "slug", "name"} }

func (c *RecipeListCmd) Run(env *cmdutil.Env) error {
	p := &mealie.GetAllApiExploreGroupsGroupSlugRecipesGetParams{
		Search:               c.Search,
		RequireAllCategories: c.RequireAllCategories,
		RequireAllTags:       c.RequireAllTags,
		RequireAllTools:      c.RequireAllTools,
		RequireAllFoods:      c.RequireAllFoods,
	}
	if err := c.Fill(p); err != nil {
		return err
	}
	// The union typed filters cannot be serialized by the generated client, so they are added to the query here.
	filters := url.Values{}
	for key, vals := range map[string][]string{
		"categories": c.Category, "tags": c.Tag, "tools": c.Tool, "foods": c.Food, "households": c.Household,
	} {
		for _, v := range vals {
			filters.Add(key, v)
		}
	}
	if c.Cookbook != nil {
		filters.Set("cookbook", *c.Cookbook)
	}
	addQuery := func(_ context.Context, req *http.Request) error {
		q := req.URL.Query()
		for k, vs := range filters {
			q[k] = vs
		}
		req.URL.RawQuery = q.Encode()
		return nil
	}
	return env.PrintPages(&c.PageFlags, func(edit mealie.RequestEditorFn) (*http.Response, error) {
		return env.Client().GetAllApiExploreGroupsGroupSlugRecipesGet(env.Ctx, c.slug, p, addQuery, edit)
	})
}

// RecipeGetCmd is "mealie explore recipe get".
type RecipeGetCmd struct {
	groupSlug
	RecipeSlug string `arg:"" name:"recipe-slug" help:"Recipe slug."`
}

func (c *RecipeGetCmd) OperationIDs() []string {
	return []string{"get_recipe_api_explore_groups__group_slug__recipes__recipe_slug__get"}
}

func (c *RecipeGetCmd) Run(env *cmdutil.Env) error {
	return env.Print(env.Client().GetRecipeApiExploreGroupsGroupSlugRecipesRecipeSlugGet(env.Ctx, c.slug, c.RecipeSlug, nil))
}

// RecipeSuggestCmd is "mealie explore recipe suggest".
type RecipeSuggestCmd struct {
	groupSlug
	Food                 []string `name:"food" placeholder:"ID" help:"Food id you have (repeatable)."`
	Tool                 []string `name:"tool" placeholder:"ID" help:"Tool id you have (repeatable)."`
	Limit                *int     `name:"limit" help:"Maximum number of suggestions."`
	MaxMissingFoods      *int     `name:"max-missing-foods" help:"Maximum number of missing foods."`
	MaxMissingTools      *int     `name:"max-missing-tools" help:"Maximum number of missing tools."`
	IncludeFoodsOnHand   *bool    `name:"include-foods-on-hand" negatable:"" help:"Count foods marked on hand as available."`
	IncludeToolsOnHand   *bool    `name:"include-tools-on-hand" negatable:"" help:"Count tools marked on hand as available."`
	IncludeSubstitutions *bool    `name:"include-substitutions" negatable:"" help:"Accept food substitutions."`
	OrderBy              *string  `name:"order-by" placeholder:"FIELD" help:"Field to order by."`
	OrderDirection       *string  `name:"order-direction" placeholder:"asc|desc" help:"Order direction: asc or desc."`
	OrderByNullPosition  *string  `name:"order-by-null-position" placeholder:"first|last" help:"Where nulls sort: first or last."`
	QueryFilter          *string  `name:"query-filter" placeholder:"FILTER" help:"Mealie query filter expression."`
	PaginationSeed       *string  `name:"pagination-seed" placeholder:"SEED" help:"Seed for random ordering."`
}

func (c *RecipeSuggestCmd) OperationIDs() []string {
	return []string{"suggest_recipes_api_explore_groups__group_slug__recipes_suggestions_get"}
}

func (c *RecipeSuggestCmd) Run(env *cmdutil.Env) error {
	p := &mealie.SuggestRecipesApiExploreGroupsGroupSlugRecipesSuggestionsGetParams{
		Limit:                c.Limit,
		MaxMissingFoods:      c.MaxMissingFoods,
		MaxMissingTools:      c.MaxMissingTools,
		IncludeFoodsOnHand:   c.IncludeFoodsOnHand,
		IncludeToolsOnHand:   c.IncludeToolsOnHand,
		IncludeSubstitutions: c.IncludeSubstitutions,
	}
	if len(c.Food) > 0 {
		p.Foods = &c.Food
	}
	if len(c.Tool) > 0 {
		p.Tools = &c.Tool
	}
	order := cmdutil.PageFlags{
		OrderBy: c.OrderBy, OrderDirection: c.OrderDirection, OrderByNullPosition: c.OrderByNullPosition,
		QueryFilter: c.QueryFilter, PaginationSeed: c.PaginationSeed,
	}
	if err := order.Fill(p); err != nil {
		return err
	}
	return env.Print(env.Client().SuggestRecipesApiExploreGroupsGroupSlugRecipesSuggestionsGet(env.Ctx, c.slug, p))
}

// FoodCmd is "mealie explore food".
type FoodCmd struct {
	List FoodListCmd `cmd:"" help:"List public foods."`
	Get  FoodGetCmd  `cmd:"" help:"Show one food."`
}

// FoodListCmd is "mealie explore food list".
type FoodListCmd struct {
	groupSlug
	cmdutil.PageFlags
	searchFlag
}

func (c *FoodListCmd) OperationIDs() []string {
	return []string{"get_all_api_explore_groups__group_slug__foods_get"}
}

func (c *FoodListCmd) Columns() cmdutil.Columns { return cmdutil.Columns{"id", "name", "pluralName"} }

func (c *FoodListCmd) Run(env *cmdutil.Env) error {
	p := &mealie.GetAllApiExploreGroupsGroupSlugFoodsGetParams{Search: c.Search}
	if err := c.Fill(p); err != nil {
		return err
	}
	return env.PrintPages(&c.PageFlags, func(edit mealie.RequestEditorFn) (*http.Response, error) {
		return env.Client().GetAllApiExploreGroupsGroupSlugFoodsGet(env.Ctx, c.slug, p, edit)
	})
}

// FoodGetCmd is "mealie explore food get".
type FoodGetCmd struct {
	groupSlug
	ID string `arg:"" name:"id" help:"Food id."`
}

func (c *FoodGetCmd) OperationIDs() []string {
	return []string{"get_one_api_explore_groups__group_slug__foods__item_id__get"}
}

func (c *FoodGetCmd) Run(env *cmdutil.Env) error {
	return env.Print(env.Client().GetOneApiExploreGroupsGroupSlugFoodsItemIdGet(env.Ctx, c.slug, c.ID, nil))
}

// TagCmd is "mealie explore tag".
type TagCmd struct {
	List TagListCmd `cmd:"" help:"List public tags."`
	Get  TagGetCmd  `cmd:"" help:"Show one tag."`
}

// TagListCmd is "mealie explore tag list".
type TagListCmd struct {
	groupSlug
	cmdutil.PageFlags
	searchFlag
}

func (c *TagListCmd) OperationIDs() []string {
	return []string{"get_all_api_explore_groups__group_slug__organizers_tags_get"}
}

func (c *TagListCmd) Columns() cmdutil.Columns { return cmdutil.Columns{"id", "slug", "name"} }

func (c *TagListCmd) Run(env *cmdutil.Env) error {
	p := &mealie.GetAllApiExploreGroupsGroupSlugOrganizersTagsGetParams{Search: c.Search}
	if err := c.Fill(p); err != nil {
		return err
	}
	return env.PrintPages(&c.PageFlags, func(edit mealie.RequestEditorFn) (*http.Response, error) {
		return env.Client().GetAllApiExploreGroupsGroupSlugOrganizersTagsGet(env.Ctx, c.slug, p, edit)
	})
}

// TagGetCmd is "mealie explore tag get".
type TagGetCmd struct {
	groupSlug
	ID string `arg:"" name:"id" help:"Tag id."`
}

func (c *TagGetCmd) OperationIDs() []string {
	return []string{"get_one_api_explore_groups__group_slug__organizers_tags__item_id__get"}
}

func (c *TagGetCmd) Run(env *cmdutil.Env) error {
	return env.Print(env.Client().GetOneApiExploreGroupsGroupSlugOrganizersTagsItemIdGet(env.Ctx, c.slug, c.ID, nil))
}

// CategoryCmd is "mealie explore category".
type CategoryCmd struct {
	List CategoryListCmd `cmd:"" help:"List public categories."`
	Get  CategoryGetCmd  `cmd:"" help:"Show one category."`
}

// CategoryListCmd is "mealie explore category list".
type CategoryListCmd struct {
	groupSlug
	cmdutil.PageFlags
	searchFlag
}

func (c *CategoryListCmd) OperationIDs() []string {
	return []string{"get_all_api_explore_groups__group_slug__organizers_categories_get"}
}

func (c *CategoryListCmd) Columns() cmdutil.Columns { return cmdutil.Columns{"id", "slug", "name"} }

func (c *CategoryListCmd) Run(env *cmdutil.Env) error {
	p := &mealie.GetAllApiExploreGroupsGroupSlugOrganizersCategoriesGetParams{Search: c.Search}
	if err := c.Fill(p); err != nil {
		return err
	}
	return env.PrintPages(&c.PageFlags, func(edit mealie.RequestEditorFn) (*http.Response, error) {
		return env.Client().GetAllApiExploreGroupsGroupSlugOrganizersCategoriesGet(env.Ctx, c.slug, p, edit)
	})
}

// CategoryGetCmd is "mealie explore category get".
type CategoryGetCmd struct {
	groupSlug
	ID string `arg:"" name:"id" help:"Category id."`
}

func (c *CategoryGetCmd) OperationIDs() []string {
	return []string{"get_one_api_explore_groups__group_slug__organizers_categories__item_id__get"}
}

func (c *CategoryGetCmd) Run(env *cmdutil.Env) error {
	return env.Print(env.Client().GetOneApiExploreGroupsGroupSlugOrganizersCategoriesItemIdGet(env.Ctx, c.slug, c.ID, nil))
}

// ToolCmd is "mealie explore tool".
type ToolCmd struct {
	List ToolListCmd `cmd:"" help:"List public tools."`
	Get  ToolGetCmd  `cmd:"" help:"Show one tool."`
}

// ToolListCmd is "mealie explore tool list".
type ToolListCmd struct {
	groupSlug
	cmdutil.PageFlags
	searchFlag
}

func (c *ToolListCmd) OperationIDs() []string {
	return []string{"get_all_api_explore_groups__group_slug__organizers_tools_get"}
}

func (c *ToolListCmd) Columns() cmdutil.Columns { return cmdutil.Columns{"id", "slug", "name"} }

func (c *ToolListCmd) Run(env *cmdutil.Env) error {
	p := &mealie.GetAllApiExploreGroupsGroupSlugOrganizersToolsGetParams{Search: c.Search}
	if err := c.Fill(p); err != nil {
		return err
	}
	return env.PrintPages(&c.PageFlags, func(edit mealie.RequestEditorFn) (*http.Response, error) {
		return env.Client().GetAllApiExploreGroupsGroupSlugOrganizersToolsGet(env.Ctx, c.slug, p, edit)
	})
}

// ToolGetCmd is "mealie explore tool get".
type ToolGetCmd struct {
	groupSlug
	ID string `arg:"" name:"id" help:"Tool id."`
}

func (c *ToolGetCmd) OperationIDs() []string {
	return []string{"get_one_api_explore_groups__group_slug__organizers_tools__item_id__get"}
}

func (c *ToolGetCmd) Run(env *cmdutil.Env) error {
	return env.Print(env.Client().GetOneApiExploreGroupsGroupSlugOrganizersToolsItemIdGet(env.Ctx, c.slug, c.ID, nil))
}

// LabelCmd is "mealie explore label".
type LabelCmd struct {
	List LabelListCmd `cmd:"" help:"List public labels."`
	Get  LabelGetCmd  `cmd:"" help:"Show one label."`
}

// LabelListCmd is "mealie explore label list".
type LabelListCmd struct {
	groupSlug
	cmdutil.PageFlags
	searchFlag
}

func (c *LabelListCmd) OperationIDs() []string {
	return []string{"get_all_api_explore_groups__group_slug__labels_get"}
}

func (c *LabelListCmd) Columns() cmdutil.Columns { return cmdutil.Columns{"id", "name", "color"} }

func (c *LabelListCmd) Run(env *cmdutil.Env) error {
	p := &mealie.GetAllApiExploreGroupsGroupSlugLabelsGetParams{Search: c.Search}
	if err := c.Fill(p); err != nil {
		return err
	}
	return env.PrintPages(&c.PageFlags, func(edit mealie.RequestEditorFn) (*http.Response, error) {
		return env.Client().GetAllApiExploreGroupsGroupSlugLabelsGet(env.Ctx, c.slug, p, edit)
	})
}

// LabelGetCmd is "mealie explore label get".
type LabelGetCmd struct {
	groupSlug
	ID string `arg:"" name:"id" help:"Label id."`
}

func (c *LabelGetCmd) OperationIDs() []string {
	return []string{"get_one_api_explore_groups__group_slug__labels__item_id__get"}
}

func (c *LabelGetCmd) Run(env *cmdutil.Env) error {
	return env.Print(env.Client().GetOneApiExploreGroupsGroupSlugLabelsItemIdGet(env.Ctx, c.slug, c.ID, nil))
}

// CookbookCmd is "mealie explore cookbook".
type CookbookCmd struct {
	List CookbookListCmd `cmd:"" help:"List public cookbooks."`
	Get  CookbookGetCmd  `cmd:"" help:"Show one cookbook."`
}

// CookbookListCmd is "mealie explore cookbook list".
type CookbookListCmd struct {
	groupSlug
	cmdutil.PageFlags
	searchFlag
}

func (c *CookbookListCmd) OperationIDs() []string {
	return []string{"get_all_api_explore_groups__group_slug__cookbooks_get"}
}

func (c *CookbookListCmd) Columns() cmdutil.Columns { return cmdutil.Columns{"id", "slug", "name"} }

func (c *CookbookListCmd) Run(env *cmdutil.Env) error {
	p := &mealie.GetAllApiExploreGroupsGroupSlugCookbooksGetParams{Search: c.Search}
	if err := c.Fill(p); err != nil {
		return err
	}
	return env.PrintPages(&c.PageFlags, func(edit mealie.RequestEditorFn) (*http.Response, error) {
		return env.Client().GetAllApiExploreGroupsGroupSlugCookbooksGet(env.Ctx, c.slug, p, edit)
	})
}

// CookbookGetCmd is "mealie explore cookbook get".
type CookbookGetCmd struct {
	groupSlug
	ID string `arg:"" name:"id" help:"Cookbook id or slug."`
}

func (c *CookbookGetCmd) OperationIDs() []string {
	return []string{"get_one_api_explore_groups__group_slug__cookbooks__item_id__get"}
}

// Run builds the request by hand: the generated method takes an anonymous union struct for item_id that cannot be
// constructed outside the mealie package, and the runtime panics when styling it.
func (c *CookbookGetCmd) Run(env *cmdutil.Env) error {
	return env.Print(get(env, "/api/explore/groups/"+url.PathEscape(c.slug)+"/cookbooks/"+url.PathEscape(c.ID)))
}

// HouseholdCmd is "mealie explore household".
type HouseholdCmd struct {
	List HouseholdListCmd `cmd:"" help:"List public households."`
	Get  HouseholdGetCmd  `cmd:"" help:"Show one household."`
}

// HouseholdListCmd is "mealie explore household list".
type HouseholdListCmd struct {
	groupSlug
	cmdutil.PageFlags
}

func (c *HouseholdListCmd) OperationIDs() []string {
	return []string{"get_all_api_explore_groups__group_slug__households_get"}
}

func (c *HouseholdListCmd) Columns() cmdutil.Columns { return cmdutil.Columns{"id", "slug", "name"} }

func (c *HouseholdListCmd) Run(env *cmdutil.Env) error {
	p := &mealie.GetAllApiExploreGroupsGroupSlugHouseholdsGetParams{}
	if err := c.Fill(p); err != nil {
		return err
	}
	return env.PrintPages(&c.PageFlags, func(edit mealie.RequestEditorFn) (*http.Response, error) {
		return env.Client().GetAllApiExploreGroupsGroupSlugHouseholdsGet(env.Ctx, c.slug, p, edit)
	})
}

// HouseholdGetCmd is "mealie explore household get".
type HouseholdGetCmd struct {
	groupSlug
	HouseholdSlug string `arg:"" name:"household-slug" help:"Household slug."`
}

func (c *HouseholdGetCmd) OperationIDs() []string {
	return []string{"get_household_api_explore_groups__group_slug__households__household_slug__get"}
}

func (c *HouseholdGetCmd) Run(env *cmdutil.Env) error {
	return env.Print(env.Client().GetHouseholdApiExploreGroupsGroupSlugHouseholdsHouseholdSlugGet(env.Ctx, c.slug, c.HouseholdSlug, nil))
}

// get sends a GET through the configured client (base URL, auth and language editors, timeout, verbose log).
func get(env *cmdutil.Env, path string) (*http.Response, error) {
	c := env.Client()
	req, err := http.NewRequestWithContext(env.Ctx, http.MethodGet, strings.TrimSuffix(c.Server, "/")+path, nil)
	if err != nil {
		return nil, cmdutil.Internalf("building request: %v", err)
	}
	for _, edit := range c.RequestEditors {
		if err := edit(env.Ctx, req); err != nil {
			return nil, err
		}
	}
	return c.Client.Do(req)
}
