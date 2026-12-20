package admin

import (
	"io"
	"net/http"

	"github.com/damione1/mealie-cli/internal/cmdutil"
	"github.com/damione1/mealie-cli/internal/mealie"
)

// GroupCmd is "mealie admin group".
type GroupCmd struct {
	List   GroupListCmd   `cmd:"" help:"List groups."`
	Get    GroupGetCmd    `cmd:"" help:"Get a group by id."`
	Create GroupCreateCmd `cmd:"" help:"Create a group."`
	Update GroupUpdateCmd `cmd:"" help:"Update a group (read, merge, write)."`
	Delete GroupDeleteCmd `cmd:"" help:"Delete a group."`
}

// GroupListCmd is "mealie admin group list".
type GroupListCmd struct {
	cmdutil.PageFlags
}

func (c *GroupListCmd) OperationIDs() []string { return []string{"get_all_api_admin_groups_get"} }

func (c *GroupListCmd) Columns() cmdutil.Columns { return cmdutil.Columns{"id", "name", "slug"} }

func (c *GroupListCmd) Run(env *cmdutil.Env) error {
	if err := env.RequireAuth(); err != nil {
		return err
	}
	var p mealie.GetAllApiAdminGroupsGetParams
	if err := c.Fill(&p); err != nil {
		return err
	}
	return env.PrintPages(&c.PageFlags, func(edit mealie.RequestEditorFn) (*http.Response, error) {
		return env.Client().GetAllApiAdminGroupsGet(env.Ctx, &p, edit)
	})
}

// GroupGetCmd is "mealie admin group get <id>".
type GroupGetCmd struct {
	ID string `arg:"" name:"id" help:"Group id."`
}

func (c *GroupGetCmd) OperationIDs() []string {
	return []string{"get_one_api_admin_groups__item_id__get"}
}

func (c *GroupGetCmd) Run(env *cmdutil.Env) error {
	return call(env, func(m *mealie.Client) (*http.Response, error) {
		return m.GetOneApiAdminGroupsItemIdGet(env.Ctx, c.ID, nil)
	})
}

// GroupCreateCmd is "mealie admin group create".
type GroupCreateCmd struct {
	cmdutil.DataFlags
	Name *string `name:"name" help:"Group name."`
}

func (c *GroupCreateCmd) OperationIDs() []string { return []string{"create_one_api_admin_groups_post"} }

func (c *GroupCreateCmd) Run(env *cmdutil.Env) error {
	return sendJSON(env, &c.DataFlags, cmdutil.Fields{"name": c.Name}, func(m *mealie.Client, body io.Reader) (*http.Response, error) {
		return m.CreateOneApiAdminGroupsPostWithBody(env.Ctx, nil, cmdutil.JSON, body)
	})
}

// GroupUpdateCmd is "mealie admin group update <id>".
type GroupUpdateCmd struct {
	ID string `arg:"" name:"id" help:"Group id."`
	cmdutil.UpdateFlags
	Name *string `name:"name" help:"Group name."`
}

func (c *GroupUpdateCmd) OperationIDs() []string {
	return []string{"update_one_api_admin_groups__item_id__put"}
}

func (c *GroupUpdateCmd) Run(env *cmdutil.Env) error {
	return update(env, &c.UpdateFlags, cmdutil.Fields{"name": c.Name},
		func(m *mealie.Client) (*http.Response, error) {
			return m.GetOneApiAdminGroupsItemIdGet(env.Ctx, c.ID, nil)
		},
		func(m *mealie.Client, body io.Reader) (*http.Response, error) {
			return m.UpdateOneApiAdminGroupsItemIdPutWithBody(env.Ctx, c.ID, nil, cmdutil.JSON, body)
		})
}

// GroupDeleteCmd is "mealie admin group delete <id> --yes".
type GroupDeleteCmd struct {
	ID string `arg:"" name:"id" help:"Group id."`
	cmdutil.YesFlag
}

func (c *GroupDeleteCmd) OperationIDs() []string {
	return []string{"delete_one_api_admin_groups__item_id__delete"}
}

func (c *GroupDeleteCmd) Run(env *cmdutil.Env) error {
	if err := c.Confirm("deleting a group"); err != nil {
		return err
	}
	return call(env, func(m *mealie.Client) (*http.Response, error) {
		return m.DeleteOneApiAdminGroupsItemIdDelete(env.Ctx, c.ID, nil)
	})
}

// HouseholdCmd is "mealie admin household".
type HouseholdCmd struct {
	List   HouseholdListCmd   `cmd:"" help:"List households of every group."`
	Get    HouseholdGetCmd    `cmd:"" help:"Get a household by id."`
	Create HouseholdCreateCmd `cmd:"" help:"Create a household."`
	Update HouseholdUpdateCmd `cmd:"" help:"Update a household (read, merge, write)."`
	Delete HouseholdDeleteCmd `cmd:"" help:"Delete a household."`
}

// HouseholdListCmd is "mealie admin household list".
type HouseholdListCmd struct {
	cmdutil.PageFlags
}

func (c *HouseholdListCmd) OperationIDs() []string {
	return []string{"get_all_api_admin_households_get"}
}

func (c *HouseholdListCmd) Columns() cmdutil.Columns {
	return cmdutil.Columns{"id", "name", "slug", "groupId"}
}

func (c *HouseholdListCmd) Run(env *cmdutil.Env) error {
	if err := env.RequireAuth(); err != nil {
		return err
	}
	var p mealie.GetAllApiAdminHouseholdsGetParams
	if err := c.Fill(&p); err != nil {
		return err
	}
	return env.PrintPages(&c.PageFlags, func(edit mealie.RequestEditorFn) (*http.Response, error) {
		return env.Client().GetAllApiAdminHouseholdsGet(env.Ctx, &p, edit)
	})
}

// HouseholdGetCmd is "mealie admin household get <id>".
type HouseholdGetCmd struct {
	ID string `arg:"" name:"id" help:"Household id."`
}

func (c *HouseholdGetCmd) OperationIDs() []string {
	return []string{"get_one_api_admin_households__item_id__get"}
}

func (c *HouseholdGetCmd) Run(env *cmdutil.Env) error {
	return call(env, func(m *mealie.Client) (*http.Response, error) {
		return m.GetOneApiAdminHouseholdsItemIdGet(env.Ctx, c.ID, nil)
	})
}

// HouseholdCreateCmd is "mealie admin household create".
type HouseholdCreateCmd struct {
	cmdutil.DataFlags
	Name    *string `name:"name" help:"Household name."`
	GroupID *string `name:"group-id" placeholder:"ID" help:"Group the household belongs to (default: your group)."`
}

func (c *HouseholdCreateCmd) OperationIDs() []string {
	return []string{"create_one_api_admin_households_post"}
}

func (c *HouseholdCreateCmd) Run(env *cmdutil.Env) error {
	fields := cmdutil.Fields{"name": c.Name, "groupId": c.GroupID}
	return sendJSON(env, &c.DataFlags, fields, func(m *mealie.Client, body io.Reader) (*http.Response, error) {
		return m.CreateOneApiAdminHouseholdsPostWithBody(env.Ctx, nil, cmdutil.JSON, body)
	})
}

// HouseholdUpdateCmd is "mealie admin household update <id>".
type HouseholdUpdateCmd struct {
	ID string `arg:"" name:"id" help:"Household id."`
	cmdutil.UpdateFlags
	Name    *string `name:"name" help:"Household name."`
	GroupID *string `name:"group-id" placeholder:"ID" help:"Move the household to this group."`
}

func (c *HouseholdUpdateCmd) OperationIDs() []string {
	return []string{"update_one_api_admin_households__item_id__put"}
}

func (c *HouseholdUpdateCmd) Run(env *cmdutil.Env) error {
	return update(env, &c.UpdateFlags, cmdutil.Fields{"name": c.Name, "groupId": c.GroupID},
		func(m *mealie.Client) (*http.Response, error) {
			return m.GetOneApiAdminHouseholdsItemIdGet(env.Ctx, c.ID, nil)
		},
		func(m *mealie.Client, body io.Reader) (*http.Response, error) {
			return m.UpdateOneApiAdminHouseholdsItemIdPutWithBody(env.Ctx, c.ID, nil, cmdutil.JSON, body)
		})
}

// HouseholdDeleteCmd is "mealie admin household delete <id> --yes".
type HouseholdDeleteCmd struct {
	ID string `arg:"" name:"id" help:"Household id."`
	cmdutil.YesFlag
}

func (c *HouseholdDeleteCmd) OperationIDs() []string {
	return []string{"delete_one_api_admin_households__item_id__delete"}
}

func (c *HouseholdDeleteCmd) Run(env *cmdutil.Env) error {
	if err := c.Confirm("deleting a household"); err != nil {
		return err
	}
	return call(env, func(m *mealie.Client) (*http.Response, error) {
		return m.DeleteOneApiAdminHouseholdsItemIdDelete(env.Ctx, c.ID, nil)
	})
}

// UserCmd is "mealie admin user".
type UserCmd struct {
	List       UserListCmd       `cmd:"" help:"List users of every group."`
	Get        UserGetCmd        `cmd:"" help:"Get a user by id."`
	Create     UserCreateCmd     `cmd:"" help:"Create a user."`
	Update     UserUpdateCmd     `cmd:"" help:"Update a user (read, merge, write)."`
	Delete     UserDeleteCmd     `cmd:"" help:"Delete a user."`
	ResetToken UserResetTokenCmd `cmd:"" name:"reset-token" help:"Generate a password reset token for a user."`
	Unlock     UserUnlockCmd     `cmd:"" help:"Unlock users locked out by failed logins."`
}

// UserFields are the field flags shared by user create and update.
type UserFields struct {
	Username           *string `name:"username" help:"Login name."`
	FullName           *string `name:"full-name" help:"Display name."`
	Email              *string `name:"email" help:"Email address."`
	Admin              *bool   `name:"admin" help:"Server administrator."`
	Group              *string `name:"group" help:"Group name."`
	Household          *string `name:"household" help:"Household name."`
	Advanced           *bool   `name:"advanced" help:"Show advanced features."`
	CanInvite          *bool   `name:"can-invite" help:"May invite users."`
	CanManage          *bool   `name:"can-manage" help:"May manage the group."`
	CanManageHousehold *bool   `name:"can-manage-household" help:"May manage the household."`
	CanOrganize        *bool   `name:"can-organize" help:"May organize tags, categories and tools."`
}

func (u *UserFields) fields() cmdutil.Fields {
	return cmdutil.Fields{
		"username":           u.Username,
		"fullName":           u.FullName,
		"email":              u.Email,
		"admin":              u.Admin,
		"group":              u.Group,
		"household":          u.Household,
		"advanced":           u.Advanced,
		"canInvite":          u.CanInvite,
		"canManage":          u.CanManage,
		"canManageHousehold": u.CanManageHousehold,
		"canOrganize":        u.CanOrganize,
	}
}

// UserListCmd is "mealie admin user list".
type UserListCmd struct {
	cmdutil.PageFlags
}

func (c *UserListCmd) OperationIDs() []string { return []string{"get_all_api_admin_users_get"} }

func (c *UserListCmd) Columns() cmdutil.Columns {
	return cmdutil.Columns{"id", "username", "fullName", "email", "admin", "group", "household"}
}

func (c *UserListCmd) Run(env *cmdutil.Env) error {
	if err := env.RequireAuth(); err != nil {
		return err
	}
	var p mealie.GetAllApiAdminUsersGetParams
	if err := c.Fill(&p); err != nil {
		return err
	}
	return env.PrintPages(&c.PageFlags, func(edit mealie.RequestEditorFn) (*http.Response, error) {
		return env.Client().GetAllApiAdminUsersGet(env.Ctx, &p, edit)
	})
}

// UserGetCmd is "mealie admin user get <id>".
type UserGetCmd struct {
	ID string `arg:"" name:"id" help:"User id."`
}

func (c *UserGetCmd) OperationIDs() []string {
	return []string{"get_one_api_admin_users__item_id__get"}
}

func (c *UserGetCmd) Run(env *cmdutil.Env) error {
	return call(env, func(m *mealie.Client) (*http.Response, error) {
		return m.GetOneApiAdminUsersItemIdGet(env.Ctx, c.ID, nil)
	})
}

// UserCreateCmd is "mealie admin user create".
type UserCreateCmd struct {
	cmdutil.DataFlags
	UserFields
	PasswordStdin bool `name:"password-stdin" help:"Read the new user's password from stdin."`
}

func (c *UserCreateCmd) OperationIDs() []string { return []string{"create_one_api_admin_users_post"} }

func (c *UserCreateCmd) Run(env *cmdutil.Env) error {
	fields := c.fields()
	if c.PasswordStdin {
		pw, err := readSecretStdin(env, &c.DataFlags, "password-stdin")
		if err != nil {
			return err
		}
		fields["password"] = pw
	}
	return sendJSON(env, &c.DataFlags, fields, func(m *mealie.Client, body io.Reader) (*http.Response, error) {
		return m.CreateOneApiAdminUsersPostWithBody(env.Ctx, nil, cmdutil.JSON, body)
	})
}

// UserUpdateCmd is "mealie admin user update <id>".
type UserUpdateCmd struct {
	ID string `arg:"" name:"id" help:"User id."`
	cmdutil.UpdateFlags
	UserFields
}

func (c *UserUpdateCmd) OperationIDs() []string {
	return []string{"update_one_api_admin_users__item_id__put"}
}

func (c *UserUpdateCmd) Run(env *cmdutil.Env) error {
	return update(env, &c.UpdateFlags, c.fields(),
		func(m *mealie.Client) (*http.Response, error) {
			return m.GetOneApiAdminUsersItemIdGet(env.Ctx, c.ID, nil)
		},
		func(m *mealie.Client, body io.Reader) (*http.Response, error) {
			return m.UpdateOneApiAdminUsersItemIdPutWithBody(env.Ctx, c.ID, nil, cmdutil.JSON, body)
		})
}

// UserDeleteCmd is "mealie admin user delete <id> --yes".
type UserDeleteCmd struct {
	ID string `arg:"" name:"id" help:"User id."`
	cmdutil.YesFlag
}

func (c *UserDeleteCmd) OperationIDs() []string {
	return []string{"delete_one_api_admin_users__item_id__delete"}
}

func (c *UserDeleteCmd) Run(env *cmdutil.Env) error {
	if err := c.Confirm("deleting a user"); err != nil {
		return err
	}
	return call(env, func(m *mealie.Client) (*http.Response, error) {
		return m.DeleteOneApiAdminUsersItemIdDelete(env.Ctx, c.ID, nil)
	})
}

// UserResetTokenCmd is "mealie admin user reset-token --email EMAIL".
type UserResetTokenCmd struct {
	cmdutil.DataFlags
	Email *string `name:"email" help:"Email of the user."`
}

func (c *UserResetTokenCmd) OperationIDs() []string {
	return []string{"generate_token_api_admin_users_password_reset_token_post"}
}

func (c *UserResetTokenCmd) Run(env *cmdutil.Env) error {
	return sendJSON(env, &c.DataFlags, cmdutil.Fields{"email": c.Email}, func(m *mealie.Client, body io.Reader) (*http.Response, error) {
		return m.GenerateTokenApiAdminUsersPasswordResetTokenPostWithBody(env.Ctx, nil, cmdutil.JSON, body)
	})
}

// UserUnlockCmd is "mealie admin user unlock [--force]".
type UserUnlockCmd struct {
	Force bool `name:"force" help:"Unlock every user, not only those whose lockout has expired."`
}

func (c *UserUnlockCmd) OperationIDs() []string {
	return []string{"unlock_users_api_admin_users_unlock_post"}
}

func (c *UserUnlockCmd) Run(env *cmdutil.Env) error {
	var p mealie.UnlockUsersApiAdminUsersUnlockPostParams
	if c.Force {
		p.Force = &c.Force
	}
	return call(env, func(m *mealie.Client) (*http.Response, error) {
		return m.UnlockUsersApiAdminUsersUnlockPost(env.Ctx, &p)
	})
}
