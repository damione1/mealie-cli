// Package group implements "mealie group": the current group, its members, preferences, storage, households,
// reports and data migrations. The "group ai" sub tree lives in package groupai.
package group

import (
	"context"
	"net/http"
	"net/url"
	"strings"

	"github.com/damione1/mealie-cli/internal/cmdutil"
	"github.com/damione1/mealie-cli/internal/mealie"
)

// Cmd is the "mealie group" command group.
type Cmd struct {
	Show        ShowCmd        `cmd:"" help:"The group of the authenticated user."`
	Members     MembersCmd     `cmd:"" help:"Members of the current group."`
	Member      MemberCmd      `cmd:"" help:"Show one group member."`
	Storage     StorageCmd     `cmd:"" help:"Storage used by the group."`
	Preferences PreferencesCmd `cmd:"" help:"Group preferences."`
	Migrate     MigrateCmd     `cmd:"" help:"Import recipes from another application's export."`
	Household   HouseholdCmd   `cmd:"" help:"Households of the current group."`
	Report      ReportCmd      `cmd:"" help:"Group reports (backups, migrations, bulk imports)."`
}

// ShowCmd is "mealie group show".
type ShowCmd struct{}

func (c *ShowCmd) OperationIDs() []string {
	return []string{"get_logged_in_user_group_api_groups_self_get"}
}

func (c *ShowCmd) Run(env *cmdutil.Env) error {
	if err := env.RequireAuth(); err != nil {
		return err
	}
	return env.Print(env.Client().GetLoggedInUserGroupApiGroupsSelfGet(env.Ctx, nil))
}

// MembersCmd is "mealie group members".
type MembersCmd struct {
	cmdutil.PageFlags
}

func (c *MembersCmd) OperationIDs() []string {
	return []string{"get_group_members_api_groups_members_get"}
}

func (c *MembersCmd) Columns() cmdutil.Columns {
	return cmdutil.Columns{"id", "username", "fullName", "email", "household"}
}

func (c *MembersCmd) Run(env *cmdutil.Env) error {
	if err := env.RequireAuth(); err != nil {
		return err
	}
	return listPages(env, &c.PageFlags, env.Client().GetGroupMembersApiGroupsMembersGet)
}

// MemberCmd is "mealie group member <username-or-id>".
type MemberCmd struct {
	UsernameOrID string `arg:"" name:"username-or-id" help:"Username or user id."`
}

func (c *MemberCmd) OperationIDs() []string {
	return []string{"get_group_member_api_groups_members__username_or_id__get"}
}

// Run sends the request through the members list method with the path extended by one segment: the generated
// method for this operation takes its path parameter as a union struct that cannot be built outside package mealie.
func (c *MemberCmd) Run(env *cmdutil.Env) error {
	if err := env.RequireAuth(); err != nil {
		return err
	}
	return env.Print(env.Client().GetGroupMembersApiGroupsMembersGet(env.Ctx, nil, appendPathSegment(c.UsernameOrID)))
}

func appendPathSegment(seg string) mealie.RequestEditorFn {
	return func(_ context.Context, req *http.Request) error {
		p := strings.TrimSuffix(req.URL.EscapedPath(), "/") + "/" + url.PathEscape(seg)
		unescaped, err := url.PathUnescape(p)
		if err != nil {
			return err
		}
		req.URL.Path, req.URL.RawPath = unescaped, p
		return nil
	}
}

// StorageCmd is "mealie group storage".
type StorageCmd struct{}

func (c *StorageCmd) OperationIDs() []string {
	return []string{"get_storage_api_groups_storage_get"}
}

func (c *StorageCmd) Run(env *cmdutil.Env) error {
	if err := env.RequireAuth(); err != nil {
		return err
	}
	return env.Print(env.Client().GetStorageApiGroupsStorageGet(env.Ctx, nil))
}

// PreferencesCmd is "mealie group preferences".
type PreferencesCmd struct {
	Get    PreferencesGetCmd    `cmd:"" help:"Show the group preferences."`
	Update PreferencesUpdateCmd `cmd:"" help:"Replace the group preferences (body sent as given)."`
}

// PreferencesGetCmd is "mealie group preferences get".
type PreferencesGetCmd struct{}

func (c *PreferencesGetCmd) OperationIDs() []string {
	return []string{"get_group_preferences_api_groups_preferences_get"}
}

func (c *PreferencesGetCmd) Run(env *cmdutil.Env) error {
	if err := env.RequireAuth(); err != nil {
		return err
	}
	return env.Print(env.Client().GetGroupPreferencesApiGroupsPreferencesGet(env.Ctx, nil))
}

// PreferencesUpdateCmd is "mealie group preferences update". Unset fields fall back to their defaults on the
// server: pass the output of "preferences get" with --data to keep them.
type PreferencesUpdateCmd struct {
	cmdutil.DataFlags
	PrivateGroup      *bool `name:"private-group" negatable:"" help:"Hide the group from public browsing."`
	ShowAnnouncements *bool `name:"show-announcements" negatable:"" help:"Show announcements."`
}

func (c *PreferencesUpdateCmd) OperationIDs() []string {
	return []string{"update_group_preferences_api_groups_preferences_put"}
}

func (c *PreferencesUpdateCmd) Run(env *cmdutil.Env) error {
	if err := env.RequireAuth(); err != nil {
		return err
	}
	body, err := c.Body(env, cmdutil.Fields{"privateGroup": c.PrivateGroup, "showAnnouncements": c.ShowAnnouncements})
	if err != nil {
		return err
	}
	return env.Print(env.Client().UpdateGroupPreferencesApiGroupsPreferencesPutWithBody(env.Ctx, nil, cmdutil.JSON, cmdutil.Reader(body)))
}

// MigrateCmd is "mealie group migrate <file> --type TYPE".
type MigrateCmd struct {
	Archive         string `arg:"" name:"file" type:"existingfile" help:"Export archive to import."`
	Type            string `name:"type" required:"" enum:"nextcloud,chowdown,copymethat,paprika,mealie_alpha,tandoor,plantoeat,myrecipebox,recipekeeper,cookn" help:"Source application: ${enum}."`
	AddMigrationTag bool   `name:"add-migration-tag" help:"Tag imported recipes with the migration name."`
}

func (c *MigrateCmd) OperationIDs() []string {
	return []string{"start_data_migration_api_groups_migrations_post"}
}

func (c *MigrateCmd) Run(env *cmdutil.Env) error {
	if err := env.RequireAuth(); err != nil {
		return err
	}
	tag := "false"
	if c.AddMigrationTag {
		tag = "true"
	}
	ct, body, err := cmdutil.Multipart(
		cmdutil.FieldPart("migration_type", c.Type),
		cmdutil.FieldPart("add_migration_tag", tag),
		cmdutil.FilePart("archive", c.Archive),
	)
	if err != nil {
		return err
	}
	return env.Print(env.Client().StartDataMigrationApiGroupsMigrationsPostWithBody(env.Ctx, nil, ct, body))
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
