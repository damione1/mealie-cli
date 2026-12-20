package planning

import (
	"io"
	"net/http"
	"time"

	openapi_types "github.com/oapi-codegen/runtime/types"

	"github.com/damione1/mealie-cli/internal/cmdutil"
	"github.com/damione1/mealie-cli/internal/mealie"
)

// MealplanListCmd is "mealie mealplan list".
type MealplanListCmd struct {
	cmdutil.PageFlags
	StartDate          *string `name:"start-date" placeholder:"YYYY-MM-DD" help:"First day to include."`
	EndDate            *string `name:"end-date" placeholder:"YYYY-MM-DD" help:"Last day to include."`
	IncludeWeekEntries *bool   `name:"include-week-entries" help:"Include entries that span a whole week."`
}

func (c *MealplanListCmd) OperationIDs() []string {
	return []string{"get_all_api_households_mealplans_get"}
}

func (c *MealplanListCmd) Columns() cmdutil.Columns {
	return cmdutil.Columns{"id", "date", "entryType", "title", "recipe.name"}
}

func (c *MealplanListCmd) Run(env *cmdutil.Env) error {
	if err := env.RequireAuth(); err != nil {
		return err
	}
	params := &mealie.GetAllApiHouseholdsMealplansGetParams{IncludeWeekEntries: c.IncludeWeekEntries}
	if err := c.Fill(params); err != nil {
		return err
	}
	var err error
	if params.StartDate, err = parseDate("start-date", c.StartDate); err != nil {
		return err
	}
	if params.EndDate, err = parseDate("end-date", c.EndDate); err != nil {
		return err
	}
	return env.PrintPages(&c.PageFlags, func(edit mealie.RequestEditorFn) (*http.Response, error) {
		return env.Client().GetAllApiHouseholdsMealplansGet(env.Ctx, params, edit)
	})
}

func parseDate(flag string, s *string) (*openapi_types.Date, error) {
	if s == nil {
		return nil, nil
	}
	t, err := time.Parse(time.DateOnly, *s)
	if err != nil {
		return nil, cmdutil.Usagef("--%s: want a date like 2026-01-31, got %q", flag, *s)
	}
	return &openapi_types.Date{Time: t}, nil
}

// MealplanGetCmd is "mealie mealplan get <id>".
type MealplanGetCmd struct {
	ID int `arg:"" help:"Meal plan entry id."`
}

func (c *MealplanGetCmd) OperationIDs() []string {
	return []string{"get_one_api_households_mealplans__item_id__get"}
}

func (c *MealplanGetCmd) Run(env *cmdutil.Env) error {
	if err := env.RequireAuth(); err != nil {
		return err
	}
	return env.Print(env.Client().GetOneApiHouseholdsMealplansItemIdGet(env.Ctx, c.ID, nil))
}

// EntryFields are the field flags shared by mealplan create and update.
type EntryFields struct {
	Date        *string  `name:"date" placeholder:"YYYY-MM-DD" help:"Day of the entry."`
	EndDate     *string  `name:"end-date" placeholder:"YYYY-MM-DD" help:"Last day, for entries spanning several days."`
	EntryType   *string  `name:"entry-type" placeholder:"TYPE" help:"breakfast, lunch, dinner, side, snack, drink or dessert."`
	Title       *string  `name:"title" help:"Title, for entries without a recipe."`
	Text        *string  `name:"text" help:"Note text."`
	RecipeID    *string  `name:"recipe-id" placeholder:"UUID" help:"Recipe id."`
	RecipeScale *float64 `name:"recipe-scale" help:"Recipe scale factor."`
}

func (f *EntryFields) fields() cmdutil.Fields {
	return cmdutil.Fields{
		"date": f.Date, "endDate": f.EndDate, "entryType": f.EntryType, "title": f.Title,
		"text": f.Text, "recipeId": f.RecipeID, "recipeScale": f.RecipeScale,
	}
}

// MealplanCreateCmd is "mealie mealplan create".
type MealplanCreateCmd struct {
	cmdutil.DataFlags
	EntryFields
}

func (c *MealplanCreateCmd) OperationIDs() []string {
	return []string{"create_one_api_households_mealplans_post"}
}

func (c *MealplanCreateCmd) Run(env *cmdutil.Env) error {
	if err := env.RequireAuth(); err != nil {
		return err
	}
	body, err := c.Body(env, c.fields())
	if err != nil {
		return err
	}
	return env.Print(env.Client().CreateOneApiHouseholdsMealplansPostWithBody(env.Ctx, nil, cmdutil.JSON, cmdutil.Reader(body)))
}

// MealplanUpdateCmd is "mealie mealplan update <id>".
type MealplanUpdateCmd struct {
	ID int `arg:"" help:"Meal plan entry id."`
	cmdutil.UpdateFlags
	EntryFields
}

func (c *MealplanUpdateCmd) OperationIDs() []string {
	return []string{"update_one_api_households_mealplans__item_id__put"}
}

func (c *MealplanUpdateCmd) Run(env *cmdutil.Env) error {
	if err := env.RequireAuth(); err != nil {
		return err
	}
	client := env.Client()
	return env.Update(&c.UpdateFlags, c.fields(),
		func() (*http.Response, error) {
			return client.GetOneApiHouseholdsMealplansItemIdGet(env.Ctx, c.ID, nil)
		},
		func(body io.Reader) (*http.Response, error) {
			return client.UpdateOneApiHouseholdsMealplansItemIdPutWithBody(env.Ctx, c.ID, nil, cmdutil.JSON, body)
		})
}

// MealplanDeleteCmd is "mealie mealplan delete <id>".
type MealplanDeleteCmd struct {
	ID int `arg:"" help:"Meal plan entry id."`
}

func (c *MealplanDeleteCmd) OperationIDs() []string {
	return []string{"delete_one_api_households_mealplans__item_id__delete"}
}

func (c *MealplanDeleteCmd) Run(env *cmdutil.Env) error {
	if err := env.RequireAuth(); err != nil {
		return err
	}
	return env.Print(env.Client().DeleteOneApiHouseholdsMealplansItemIdDelete(env.Ctx, c.ID, nil))
}

// MealplanTodayCmd is "mealie mealplan today".
type MealplanTodayCmd struct{}

func (c *MealplanTodayCmd) OperationIDs() []string {
	return []string{"get_todays_meals_api_households_mealplans_today_get"}
}

func (c *MealplanTodayCmd) Columns() cmdutil.Columns {
	return cmdutil.Columns{"id", "date", "entryType", "title", "recipe.name"}
}

func (c *MealplanTodayCmd) Run(env *cmdutil.Env) error {
	if err := env.RequireAuth(); err != nil {
		return err
	}
	return env.Print(env.Client().GetTodaysMealsApiHouseholdsMealplansTodayGet(env.Ctx, nil))
}

// MealplanRandomCmd is "mealie mealplan random".
type MealplanRandomCmd struct {
	cmdutil.DataFlags
	Date      *string `name:"date" placeholder:"YYYY-MM-DD" help:"Day of the entry."`
	EndDate   *string `name:"end-date" placeholder:"YYYY-MM-DD" help:"Last day, for entries spanning several days."`
	EntryType *string `name:"entry-type" placeholder:"TYPE" help:"breakfast, lunch, dinner, side, snack, drink or dessert."`
}

func (c *MealplanRandomCmd) OperationIDs() []string {
	return []string{"create_random_meal_api_households_mealplans_random_post"}
}

func (c *MealplanRandomCmd) Run(env *cmdutil.Env) error {
	if err := env.RequireAuth(); err != nil {
		return err
	}
	body, err := c.Body(env, cmdutil.Fields{"date": c.Date, "endDate": c.EndDate, "entryType": c.EntryType})
	if err != nil {
		return err
	}
	return env.Print(env.Client().CreateRandomMealApiHouseholdsMealplansRandomPostWithBody(env.Ctx, nil, cmdutil.JSON, cmdutil.Reader(body)))
}

// MealplanReorderCmd is "mealie mealplan reorder".
type MealplanReorderCmd struct {
	cmdutil.DataFlags
}

func (c *MealplanReorderCmd) OperationIDs() []string {
	return []string{"reorder_api_households_mealplans_reorder_put"}
}

func (c *MealplanReorderCmd) Run(env *cmdutil.Env) error {
	if err := env.RequireAuth(); err != nil {
		return err
	}
	body, err := arrayBody(env, &c.DataFlags)
	if err != nil {
		return err
	}
	return env.Print(env.Client().ReorderApiHouseholdsMealplansReorderPutWithBody(env.Ctx, nil, cmdutil.JSON, cmdutil.Reader(body)))
}

// RuleCmd is "mealie mealplan rule".
type RuleCmd struct {
	List   RuleListCmd   `cmd:"" help:"List meal plan rules."`
	Get    RuleGetCmd    `cmd:"" help:"Get a meal plan rule."`
	Create RuleCreateCmd `cmd:"" help:"Create a meal plan rule."`
	Update RuleUpdateCmd `cmd:"" help:"Update a meal plan rule (read, merge, write)."`
	Delete RuleDeleteCmd `cmd:"" help:"Delete a meal plan rule."`
}

// RuleListCmd is "mealie mealplan rule list".
type RuleListCmd struct {
	cmdutil.PageFlags
}

func (c *RuleListCmd) OperationIDs() []string {
	return []string{"get_all_api_households_mealplans_rules_get"}
}

func (c *RuleListCmd) Columns() cmdutil.Columns {
	return cmdutil.Columns{"id", "day", "entryType", "queryFilterString"}
}

func (c *RuleListCmd) Run(env *cmdutil.Env) error {
	if err := env.RequireAuth(); err != nil {
		return err
	}
	params := &mealie.GetAllApiHouseholdsMealplansRulesGetParams{}
	if err := c.Fill(params); err != nil {
		return err
	}
	return env.PrintPages(&c.PageFlags, func(edit mealie.RequestEditorFn) (*http.Response, error) {
		return env.Client().GetAllApiHouseholdsMealplansRulesGet(env.Ctx, params, edit)
	})
}

// RuleGetCmd is "mealie mealplan rule get <id>".
type RuleGetCmd struct {
	ID string `arg:"" help:"Rule id."`
}

func (c *RuleGetCmd) OperationIDs() []string {
	return []string{"get_one_api_households_mealplans_rules__item_id__get"}
}

func (c *RuleGetCmd) Run(env *cmdutil.Env) error {
	if err := env.RequireAuth(); err != nil {
		return err
	}
	return env.Print(env.Client().GetOneApiHouseholdsMealplansRulesItemIdGet(env.Ctx, c.ID, nil))
}

// RuleFields are the field flags shared by rule create and update.
type RuleFields struct {
	Day               *string `name:"day" placeholder:"DAY" help:"monday to sunday, or unset for every day."`
	EntryType         *string `name:"entry-type" placeholder:"TYPE" help:"breakfast, lunch, dinner, side, snack, drink, dessert or unset."`
	QueryFilterString *string `name:"query-filter-string" placeholder:"FILTER" help:"Recipe query filter the rule applies."`
}

func (f *RuleFields) fields() cmdutil.Fields {
	return cmdutil.Fields{"day": f.Day, "entryType": f.EntryType, "queryFilterString": f.QueryFilterString}
}

// RuleCreateCmd is "mealie mealplan rule create".
type RuleCreateCmd struct {
	cmdutil.DataFlags
	RuleFields
}

func (c *RuleCreateCmd) OperationIDs() []string {
	return []string{"create_one_api_households_mealplans_rules_post"}
}

func (c *RuleCreateCmd) Run(env *cmdutil.Env) error {
	if err := env.RequireAuth(); err != nil {
		return err
	}
	body, err := c.Body(env, c.fields())
	if err != nil {
		return err
	}
	return env.Print(env.Client().CreateOneApiHouseholdsMealplansRulesPostWithBody(env.Ctx, nil, cmdutil.JSON, cmdutil.Reader(body)))
}

// RuleUpdateCmd is "mealie mealplan rule update <id>".
type RuleUpdateCmd struct {
	ID string `arg:"" help:"Rule id."`
	cmdutil.UpdateFlags
	RuleFields
}

func (c *RuleUpdateCmd) OperationIDs() []string {
	return []string{"update_one_api_households_mealplans_rules__item_id__put"}
}

func (c *RuleUpdateCmd) Run(env *cmdutil.Env) error {
	if err := env.RequireAuth(); err != nil {
		return err
	}
	client := env.Client()
	return env.Update(&c.UpdateFlags, c.fields(),
		func() (*http.Response, error) {
			return client.GetOneApiHouseholdsMealplansRulesItemIdGet(env.Ctx, c.ID, nil)
		},
		func(body io.Reader) (*http.Response, error) {
			return client.UpdateOneApiHouseholdsMealplansRulesItemIdPutWithBody(env.Ctx, c.ID, nil, cmdutil.JSON, body)
		})
}

// RuleDeleteCmd is "mealie mealplan rule delete <id>".
type RuleDeleteCmd struct {
	ID string `arg:"" help:"Rule id."`
}

func (c *RuleDeleteCmd) OperationIDs() []string {
	return []string{"delete_one_api_households_mealplans_rules__item_id__delete"}
}

func (c *RuleDeleteCmd) Run(env *cmdutil.Env) error {
	if err := env.RequireAuth(); err != nil {
		return err
	}
	return env.Print(env.Client().DeleteOneApiHouseholdsMealplansRulesItemIdDelete(env.Ctx, c.ID, nil))
}

// IcalCmd is "mealie mealplan ical".
type IcalCmd struct {
	GetToken    IcalGetTokenCmd    `cmd:"" name:"get-token" help:"Show the household iCal feed token."`
	CreateToken IcalCreateTokenCmd `cmd:"" name:"create-token" help:"Create (or rotate) the iCal feed token."`
	DeleteToken IcalDeleteTokenCmd `cmd:"" name:"delete-token" help:"Delete the iCal feed token."`
	Feed        IcalFeedCmd        `cmd:"" help:"Download the iCal feed for a token (public)."`
}

// IcalGetTokenCmd is "mealie mealplan ical get-token".
type IcalGetTokenCmd struct{}

func (c *IcalGetTokenCmd) OperationIDs() []string {
	return []string{"get_ical_token_api_households_mealplans_ical_get"}
}

func (c *IcalGetTokenCmd) Run(env *cmdutil.Env) error {
	if err := env.RequireAuth(); err != nil {
		return err
	}
	return env.Print(env.Client().GetIcalTokenApiHouseholdsMealplansIcalGet(env.Ctx, nil))
}

// IcalCreateTokenCmd is "mealie mealplan ical create-token".
type IcalCreateTokenCmd struct{}

func (c *IcalCreateTokenCmd) OperationIDs() []string {
	return []string{"create_ical_token_api_households_mealplans_ical_post"}
}

func (c *IcalCreateTokenCmd) Run(env *cmdutil.Env) error {
	if err := env.RequireAuth(); err != nil {
		return err
	}
	return env.Print(env.Client().CreateIcalTokenApiHouseholdsMealplansIcalPost(env.Ctx, nil))
}

// IcalDeleteTokenCmd is "mealie mealplan ical delete-token".
type IcalDeleteTokenCmd struct{}

func (c *IcalDeleteTokenCmd) OperationIDs() []string {
	return []string{"delete_ical_token_api_households_mealplans_ical_delete"}
}

func (c *IcalDeleteTokenCmd) Run(env *cmdutil.Env) error {
	if err := env.RequireAuth(); err != nil {
		return err
	}
	return env.Print(env.Client().DeleteIcalTokenApiHouseholdsMealplansIcalDelete(env.Ctx, nil))
}

// IcalFeedCmd is "mealie mealplan ical feed <token> [--out FILE]". The feed is public: the token is the credential.
type IcalFeedCmd struct {
	Token string `arg:"" help:"iCal feed token."`
	cmdutil.OutFlags
	Types        []string `name:"type" placeholder:"TYPE" help:"Entry types to include (repeatable)."`
	IncludeNotes *bool    `name:"include-notes" help:"Include note only entries."`
	Tz           *string  `name:"tz" placeholder:"ZONE" help:"Time zone of the events, for example Europe/Paris."`
	// --lang is a global flag (Accept-Language), so the feed's own lang query parameter gets another name.
	FeedLang    *string `name:"feed-lang" placeholder:"LANG" help:"Language of the feed text (lang query parameter)."`
	Duration    *int    `name:"duration" placeholder:"MINUTES" help:"Event duration in minutes."`
	Summary     *string `name:"summary" placeholder:"TEMPLATE" help:"Event summary template."`
	Description *string `name:"description" placeholder:"TEMPLATE" help:"Event description template."`
	Breakfast   *string `name:"breakfast" placeholder:"HH:MM" help:"Breakfast time."`
	Lunch       *string `name:"lunch" placeholder:"HH:MM" help:"Lunch time."`
	Dinner      *string `name:"dinner" placeholder:"HH:MM" help:"Dinner time."`
	Side        *string `name:"side" placeholder:"HH:MM" help:"Side time."`
	Snack       *string `name:"snack" placeholder:"HH:MM" help:"Snack time."`
	Drink       *string `name:"drink" placeholder:"HH:MM" help:"Drink time."`
	Dessert     *string `name:"dessert" placeholder:"HH:MM" help:"Dessert time."`
}

func (c *IcalFeedCmd) OperationIDs() []string {
	return []string{"get_mealplan_ical_feed_api_households_mealplans_ical__token__get"}
}

func (c *IcalFeedCmd) Run(env *cmdutil.Env) error {
	params := &mealie.GetMealplanIcalFeedApiHouseholdsMealplansIcalTokenGetParams{
		IncludeNotes: c.IncludeNotes, Tz: c.Tz, Lang: c.FeedLang, Duration: c.Duration,
		Summary: c.Summary, Description: c.Description, Breakfast: c.Breakfast, Lunch: c.Lunch,
		Dinner: c.Dinner, Side: c.Side, Snack: c.Snack, Drink: c.Drink, Dessert: c.Dessert,
	}
	if len(c.Types) > 0 {
		types := make([]mealie.PlanEntryType, len(c.Types))
		for i, t := range c.Types {
			types[i] = mealie.PlanEntryType(t)
		}
		params.Types = &types
	}
	return env.Print(env.Client().GetMealplanIcalFeedApiHouseholdsMealplansIcalTokenGet(env.Ctx, c.Token, params))
}
