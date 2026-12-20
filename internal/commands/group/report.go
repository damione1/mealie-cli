package group

import (
	"github.com/damione1/mealie-cli/internal/cmdutil"
	"github.com/damione1/mealie-cli/internal/mealie"
)

// ReportCmd is "mealie group report".
type ReportCmd struct {
	List   ReportListCmd   `cmd:"" help:"List reports."`
	Get    ReportGetCmd    `cmd:"" help:"Show a report with its entries."`
	Delete ReportDeleteCmd `cmd:"" help:"Delete a report."`
}

// ReportListCmd is "mealie group report list".
type ReportListCmd struct {
	ReportType *string `name:"report-type" placeholder:"TYPE" help:"Only reports of this type: backup, restore, migration or bulk_import."`
}

func (c *ReportListCmd) OperationIDs() []string {
	return []string{"get_all_api_groups_reports_get"}
}

func (c *ReportListCmd) Columns() cmdutil.Columns {
	return cmdutil.Columns{"id", "name", "category", "status", "timestamp"}
}

func (c *ReportListCmd) Run(env *cmdutil.Env) error {
	if err := env.RequireAuth(); err != nil {
		return err
	}
	params := &mealie.GetAllApiGroupsReportsGetParams{}
	if c.ReportType != nil {
		rt := mealie.ReportCategory(*c.ReportType)
		params.ReportType = &rt
	}
	return env.Print(env.Client().GetAllApiGroupsReportsGet(env.Ctx, params))
}

// ReportGetCmd is "mealie group report get <id>".
type ReportGetCmd struct {
	ID string `arg:"" name:"id" help:"Report id."`
}

func (c *ReportGetCmd) OperationIDs() []string {
	return []string{"get_one_api_groups_reports__item_id__get"}
}

func (c *ReportGetCmd) Run(env *cmdutil.Env) error {
	if err := env.RequireAuth(); err != nil {
		return err
	}
	return env.Print(env.Client().GetOneApiGroupsReportsItemIdGet(env.Ctx, c.ID, nil))
}

// ReportDeleteCmd is "mealie group report delete <id>".
type ReportDeleteCmd struct {
	ID string `arg:"" name:"id" help:"Report id."`
}

func (c *ReportDeleteCmd) OperationIDs() []string {
	return []string{"delete_one_api_groups_reports__item_id__delete"}
}

func (c *ReportDeleteCmd) Run(env *cmdutil.Env) error {
	if err := env.RequireAuth(); err != nil {
		return err
	}
	return env.Print(env.Client().DeleteOneApiGroupsReportsItemIdDelete(env.Ctx, c.ID, nil))
}
