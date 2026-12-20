package planning

import (
	"io"
	"net/http"
	"net/url"

	"github.com/damione1/mealie-cli/internal/cmdutil"
	"github.com/damione1/mealie-cli/internal/mealie"
)

// CookbookListCmd is "mealie cookbook list".
type CookbookListCmd struct {
	cmdutil.PageFlags
}

func (c *CookbookListCmd) OperationIDs() []string {
	return []string{"get_all_api_households_cookbooks_get"}
}

func (c *CookbookListCmd) Columns() cmdutil.Columns {
	return cmdutil.Columns{"id", "slug", "name", "position", "public"}
}

func (c *CookbookListCmd) Run(env *cmdutil.Env) error {
	if err := env.RequireAuth(); err != nil {
		return err
	}
	params := &mealie.GetAllApiHouseholdsCookbooksGetParams{}
	if err := c.Fill(params); err != nil {
		return err
	}
	return env.PrintPages(&c.PageFlags, func(edit mealie.RequestEditorFn) (*http.Response, error) {
		return env.Client().GetAllApiHouseholdsCookbooksGet(env.Ctx, params, edit)
	})
}

func cookbookPath(id string) string {
	return "/api/households/cookbooks/" + url.PathEscape(id)
}

// CookbookGetCmd is "mealie cookbook get <id>".
type CookbookGetCmd struct {
	ID string `arg:"" help:"Cookbook id or slug."`
}

func (c *CookbookGetCmd) OperationIDs() []string {
	return []string{"get_one_api_households_cookbooks__item_id__get"}
}

func (c *CookbookGetCmd) Run(env *cmdutil.Env) error {
	if err := env.RequireAuth(); err != nil {
		return err
	}
	return env.Print(get(env, cookbookPath(c.ID)))
}

// CookbookFields are the field flags shared by cookbook create and update.
type CookbookFields struct {
	Name              *string `name:"name" help:"Cookbook name."`
	Description       *string `name:"description" help:"Description."`
	Slug              *string `name:"slug" help:"URL slug."`
	Position          *int    `name:"position" help:"Position in the cookbook menu."`
	Public            *bool   `name:"public" negatable:"" help:"Make the cookbook public (--no-public hides it)."`
	QueryFilterString *string `name:"query-filter-string" placeholder:"FILTER" help:"Recipe query filter that selects the recipes."`
}

func (f *CookbookFields) fields() cmdutil.Fields {
	return cmdutil.Fields{
		"name": f.Name, "description": f.Description, "slug": f.Slug, "position": f.Position,
		"public": f.Public, "queryFilterString": f.QueryFilterString,
	}
}

// CookbookCreateCmd is "mealie cookbook create".
type CookbookCreateCmd struct {
	cmdutil.DataFlags
	CookbookFields
}

func (c *CookbookCreateCmd) OperationIDs() []string {
	return []string{"create_one_api_households_cookbooks_post"}
}

func (c *CookbookCreateCmd) Run(env *cmdutil.Env) error {
	if err := env.RequireAuth(); err != nil {
		return err
	}
	body, err := c.Body(env, c.fields())
	if err != nil {
		return err
	}
	return env.Print(env.Client().CreateOneApiHouseholdsCookbooksPostWithBody(env.Ctx, nil, cmdutil.JSON, cmdutil.Reader(body)))
}

// CookbookUpdateCmd is "mealie cookbook update <id>".
type CookbookUpdateCmd struct {
	ID string `arg:"" help:"Cookbook id."`
	cmdutil.UpdateFlags
	CookbookFields
}

func (c *CookbookUpdateCmd) OperationIDs() []string {
	return []string{"update_one_api_households_cookbooks__item_id__put"}
}

func (c *CookbookUpdateCmd) Run(env *cmdutil.Env) error {
	if err := env.RequireAuth(); err != nil {
		return err
	}
	return env.Update(&c.UpdateFlags, c.fields(),
		func() (*http.Response, error) { return get(env, cookbookPath(c.ID)) },
		func(body io.Reader) (*http.Response, error) {
			return env.Client().UpdateOneApiHouseholdsCookbooksItemIdPutWithBody(env.Ctx, c.ID, nil, cmdutil.JSON, body)
		})
}

// CookbookUpdateManyCmd is "mealie cookbook update-many".
type CookbookUpdateManyCmd struct {
	cmdutil.DataFlags
}

func (c *CookbookUpdateManyCmd) OperationIDs() []string {
	return []string{"update_many_api_households_cookbooks_put"}
}

func (c *CookbookUpdateManyCmd) Run(env *cmdutil.Env) error {
	if err := env.RequireAuth(); err != nil {
		return err
	}
	body, err := arrayBody(env, &c.DataFlags)
	if err != nil {
		return err
	}
	return env.Print(env.Client().UpdateManyApiHouseholdsCookbooksPutWithBody(env.Ctx, nil, cmdutil.JSON, cmdutil.Reader(body)))
}

// CookbookDeleteCmd is "mealie cookbook delete <id>".
type CookbookDeleteCmd struct {
	ID string `arg:"" help:"Cookbook id."`
}

func (c *CookbookDeleteCmd) OperationIDs() []string {
	return []string{"delete_one_api_households_cookbooks__item_id__delete"}
}

func (c *CookbookDeleteCmd) Run(env *cmdutil.Env) error {
	if err := env.RequireAuth(); err != nil {
		return err
	}
	return env.Print(env.Client().DeleteOneApiHouseholdsCookbooksItemIdDelete(env.Ctx, c.ID, nil))
}

// CookbookPdfCmd is "mealie cookbook pdf <id> [--out FILE]".
type CookbookPdfCmd struct {
	ID string `arg:"" help:"Cookbook id or slug."`
	cmdutil.OutFlags
}

func (c *CookbookPdfCmd) OperationIDs() []string {
	return []string{"get_one_as_pdf_api_households_cookbooks__item_id__pdf_get"}
}

func (c *CookbookPdfCmd) Run(env *cmdutil.Env) error {
	if err := env.RequireAuth(); err != nil {
		return err
	}
	return env.Print(get(env, cookbookPath(c.ID)+"/pdf"))
}
