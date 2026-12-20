// Package household implements "mealie household": the current household, its members, preferences and
// permissions, invitations, webhooks, event notifiers and recipe actions.
package household

import (
	"context"
	"net/http"

	"github.com/damione1/mealie-cli/internal/cmdutil"
	"github.com/damione1/mealie-cli/internal/mealie"
)

// Cmd is the "mealie household" command group.
type Cmd struct {
	Show        ShowCmd        `cmd:"" help:"The household of the authenticated user."`
	Members     MembersCmd     `cmd:"" help:"Members of the current household."`
	Stats       StatsCmd       `cmd:"" help:"Household statistics."`
	Recipe      RecipeCmd      `cmd:"" help:"Household specific data of a recipe (last made, rating)."`
	Preferences PreferencesCmd `cmd:"" help:"Household preferences."`
	Permissions PermissionsCmd `cmd:"" help:"Member permissions."`
	Invite      InviteCmd      `cmd:"" help:"Invitation tokens."`
	Webhook     WebhookCmd     `cmd:"" help:"Household webhooks."`
	Notifier    NotifierCmd    `cmd:"" help:"Event notifiers (Apprise)."`
	Action      ActionCmd      `cmd:"" help:"Recipe actions (links and POST hooks)."`
}

var memberColumns = cmdutil.Columns{"id", "username", "fullName", "email", "admin"}

// ShowCmd is "mealie household show".
type ShowCmd struct{}

func (c *ShowCmd) OperationIDs() []string {
	return []string{"get_logged_in_user_household_api_households_self_get"}
}

func (c *ShowCmd) Run(env *cmdutil.Env) error {
	if err := env.RequireAuth(); err != nil {
		return err
	}
	return env.Print(env.Client().GetLoggedInUserHouseholdApiHouseholdsSelfGet(env.Ctx, nil))
}

// MembersCmd is "mealie household members".
type MembersCmd struct {
	cmdutil.PageFlags
}

func (c *MembersCmd) OperationIDs() []string {
	return []string{"get_household_members_api_households_members_get"}
}

func (c *MembersCmd) Columns() cmdutil.Columns { return memberColumns }

func (c *MembersCmd) Run(env *cmdutil.Env) error {
	if err := env.RequireAuth(); err != nil {
		return err
	}
	return listPages(env, &c.PageFlags, env.Client().GetHouseholdMembersApiHouseholdsMembersGet)
}

// StatsCmd is "mealie household stats".
type StatsCmd struct{}

func (c *StatsCmd) OperationIDs() []string {
	return []string{"get_statistics_api_households_statistics_get"}
}

func (c *StatsCmd) Run(env *cmdutil.Env) error {
	if err := env.RequireAuth(); err != nil {
		return err
	}
	return env.Print(env.Client().GetStatisticsApiHouseholdsStatisticsGet(env.Ctx, nil))
}

// RecipeCmd is "mealie household recipe <recipe-slug>".
type RecipeCmd struct {
	RecipeSlug string `arg:"" name:"recipe-slug" help:"Recipe slug."`
}

func (c *RecipeCmd) OperationIDs() []string {
	return []string{"get_household_recipe_api_households_self_recipes__recipe_slug__get"}
}

func (c *RecipeCmd) Run(env *cmdutil.Env) error {
	if err := env.RequireAuth(); err != nil {
		return err
	}
	return env.Print(env.Client().GetHouseholdRecipeApiHouseholdsSelfRecipesRecipeSlugGet(env.Ctx, c.RecipeSlug, nil))
}

// PreferencesCmd is "mealie household preferences".
type PreferencesCmd struct {
	Get    PreferencesGetCmd    `cmd:"" help:"Show the household preferences."`
	Update PreferencesUpdateCmd `cmd:"" help:"Replace the household preferences (body sent as given)."`
}

// PreferencesGetCmd is "mealie household preferences get".
type PreferencesGetCmd struct{}

func (c *PreferencesGetCmd) OperationIDs() []string {
	return []string{"get_household_preferences_api_households_preferences_get"}
}

func (c *PreferencesGetCmd) Run(env *cmdutil.Env) error {
	if err := env.RequireAuth(); err != nil {
		return err
	}
	return env.Print(env.Client().GetHouseholdPreferencesApiHouseholdsPreferencesGet(env.Ctx, nil))
}

// PreferencesUpdateCmd is "mealie household preferences update". The server replaces every field, so unset
// fields fall back to their defaults: pass the output of "preferences get" with --data to keep them.
type PreferencesUpdateCmd struct {
	cmdutil.DataFlags
	PrivateHousehold                   *bool `name:"private-household" negatable:"" help:"Hide the household from public browsing."`
	ShowAnnouncements                  *bool `name:"show-announcements" negatable:"" help:"Show announcements."`
	LockRecipeEditsFromOtherHouseholds *bool `name:"lock-recipe-edits" negatable:"" help:"Prevent other households from editing this household's recipes."`
	FirstDayOfWeek                     *int  `name:"first-day-of-week" help:"First day of the week (0 is Sunday)."`
	RecipePublic                       *bool `name:"recipe-public" negatable:"" help:"New recipes are public by default."`
	RecipeShowNutrition                *bool `name:"recipe-show-nutrition" negatable:"" help:"Show nutrition by default."`
	RecipeShowAssets                   *bool `name:"recipe-show-assets" negatable:"" help:"Show assets by default."`
	RecipeLandscapeView                *bool `name:"recipe-landscape-view" negatable:"" help:"Use the landscape recipe view by default."`
	RecipeDisableComments              *bool `name:"recipe-disable-comments" negatable:"" help:"Disable comments by default."`
}

func (c *PreferencesUpdateCmd) OperationIDs() []string {
	return []string{"update_household_preferences_api_households_preferences_put"}
}

func (c *PreferencesUpdateCmd) Run(env *cmdutil.Env) error {
	if err := env.RequireAuth(); err != nil {
		return err
	}
	body, err := c.Body(env, cmdutil.Fields{
		"privateHousehold":                   c.PrivateHousehold,
		"showAnnouncements":                  c.ShowAnnouncements,
		"lockRecipeEditsFromOtherHouseholds": c.LockRecipeEditsFromOtherHouseholds,
		"firstDayOfWeek":                     c.FirstDayOfWeek,
		"recipePublic":                       c.RecipePublic,
		"recipeShowNutrition":                c.RecipeShowNutrition,
		"recipeShowAssets":                   c.RecipeShowAssets,
		"recipeLandscapeView":                c.RecipeLandscapeView,
		"recipeDisableComments":              c.RecipeDisableComments,
	})
	if err != nil {
		return err
	}
	return env.Print(env.Client().UpdateHouseholdPreferencesApiHouseholdsPreferencesPutWithBody(env.Ctx, nil, cmdutil.JSON, cmdutil.Reader(body)))
}

// PermissionsCmd is "mealie household permissions".
type PermissionsCmd struct {
	Set PermissionsSetCmd `cmd:"" help:"Set the permissions of a household member (body sent as given)."`
}

// PermissionsSetCmd is "mealie household permissions set".
type PermissionsSetCmd struct {
	cmdutil.DataFlags
	UserID             *string `name:"user-id" placeholder:"UUID" help:"Member to update."`
	CanManageHousehold *bool   `name:"can-manage-household" negatable:"" help:"Allow managing the household."`
	CanManage          *bool   `name:"can-manage" negatable:"" help:"Allow managing members."`
	CanInvite          *bool   `name:"can-invite" negatable:"" help:"Allow inviting users."`
	CanOrganize        *bool   `name:"can-organize" negatable:"" help:"Allow organizing tags, categories and tools."`
}

func (c *PermissionsSetCmd) OperationIDs() []string {
	return []string{"set_member_permissions_api_households_permissions_put"}
}

func (c *PermissionsSetCmd) Run(env *cmdutil.Env) error {
	if err := env.RequireAuth(); err != nil {
		return err
	}
	body, err := c.Body(env, cmdutil.Fields{
		"userId":             c.UserID,
		"canManageHousehold": c.CanManageHousehold,
		"canManage":          c.CanManage,
		"canInvite":          c.CanInvite,
		"canOrganize":        c.CanOrganize,
	})
	if err != nil {
		return err
	}
	return env.Print(env.Client().SetMemberPermissionsApiHouseholdsPermissionsPutWithBody(env.Ctx, nil, cmdutil.JSON, cmdutil.Reader(body)))
}

// listPages fills the generated params from the page flags and prints one page or every page.
func listPages[P any](env *cmdutil.Env, p *cmdutil.PageFlags, list func(ctx context.Context, params *P, edits ...mealie.RequestEditorFn) (*http.Response, error)) error {
	params := new(P)
	if err := p.Fill(params); err != nil {
		return err
	}
	return env.PrintPages(p, func(edit mealie.RequestEditorFn) (*http.Response, error) {
		return list(env.Ctx, params, edit)
	})
}
