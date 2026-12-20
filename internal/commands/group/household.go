package group

import "github.com/damione1/mealie-cli/internal/cmdutil"

// HouseholdCmd is "mealie group household".
type HouseholdCmd struct {
	List HouseholdListCmd `cmd:"" help:"List the households of the group."`
	Get  HouseholdGetCmd  `cmd:"" help:"Show a household by slug."`
}

// HouseholdListCmd is "mealie group household list".
type HouseholdListCmd struct {
	cmdutil.PageFlags
}

func (c *HouseholdListCmd) OperationIDs() []string {
	return []string{"get_all_households_api_groups_households_get"}
}

func (c *HouseholdListCmd) Columns() cmdutil.Columns {
	return cmdutil.Columns{"id", "slug", "name"}
}

func (c *HouseholdListCmd) Run(env *cmdutil.Env) error {
	if err := env.RequireAuth(); err != nil {
		return err
	}
	return cmdutil.ListPages(env, &c.PageFlags, env.Client().GetAllHouseholdsApiGroupsHouseholdsGet)
}

// HouseholdGetCmd is "mealie group household get <household-slug>".
type HouseholdGetCmd struct {
	Slug string `arg:"" name:"household-slug" help:"Household slug."`
}

func (c *HouseholdGetCmd) OperationIDs() []string {
	return []string{"get_one_household_api_groups_households__household_slug__get"}
}

func (c *HouseholdGetCmd) Run(env *cmdutil.Env) error {
	if err := env.RequireAuth(); err != nil {
		return err
	}
	return env.Print(env.Client().GetOneHouseholdApiGroupsHouseholdsHouseholdSlugGet(env.Ctx, c.Slug, nil))
}
