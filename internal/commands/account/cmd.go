package account

import (
	"io"

	"github.com/damione1/mealie-cli/internal/cmdutil"
)

// AccountCmd is the "mealie account" command group.
type AccountCmd struct {
	Show      ShowCmd      `cmd:"" help:"The authenticated user."`
	Favorites FavoritesCmd `cmd:"" help:"Your favorite recipes."`
	Ratings   RatingsCmd   `cmd:"" help:"Your recipe ratings."`
	Rating    RatingCmd    `cmd:"" help:"Your rating of one recipe."`
	Register  RegisterCmd  `cmd:"" help:"Register a new user (public, needs a group token unless signup is open)."`
	Password  PasswordCmd  `cmd:"" help:"Change, forget or reset a password."`
	Token     TokenCmd     `cmd:"" help:"Long lived API tokens."`
}

// ShowCmd is "mealie account show".
type ShowCmd struct{}

func (c *ShowCmd) OperationIDs() []string { return []string{"get_logged_in_user_api_users_self_get"} }

func (c *ShowCmd) Columns() cmdutil.Columns {
	return cmdutil.Columns{"id", "username", "fullName", "email", "admin"}
}

func (c *ShowCmd) Run(env *cmdutil.Env) error {
	if err := env.RequireAuth(); err != nil {
		return err
	}
	return env.Print(env.Client().GetLoggedInUserApiUsersSelfGet(env.Ctx, nil))
}

// FavoritesCmd is "mealie account favorites".
type FavoritesCmd struct{}

func (c *FavoritesCmd) OperationIDs() []string {
	return []string{"get_logged_in_user_favorites_api_users_self_favorites_get"}
}

func (c *FavoritesCmd) Run(env *cmdutil.Env) error {
	if err := env.RequireAuth(); err != nil {
		return err
	}
	return env.Print(env.Client().GetLoggedInUserFavoritesApiUsersSelfFavoritesGet(env.Ctx, nil))
}

// RatingsCmd is "mealie account ratings".
type RatingsCmd struct{}

func (c *RatingsCmd) OperationIDs() []string {
	return []string{"get_logged_in_user_ratings_api_users_self_ratings_get"}
}

func (c *RatingsCmd) Run(env *cmdutil.Env) error {
	if err := env.RequireAuth(); err != nil {
		return err
	}
	return env.Print(env.Client().GetLoggedInUserRatingsApiUsersSelfRatingsGet(env.Ctx, nil))
}

// RatingCmd is "mealie account rating <recipe-id>".
type RatingCmd struct {
	RecipeID string `arg:"" name:"recipe-id" help:"Recipe id."`
}

func (c *RatingCmd) OperationIDs() []string {
	return []string{"get_logged_in_user_rating_for_recipe_api_users_self_ratings__recipe_id__get"}
}

func (c *RatingCmd) Run(env *cmdutil.Env) error {
	if err := env.RequireAuth(); err != nil {
		return err
	}
	return env.Print(env.Client().GetLoggedInUserRatingForRecipeApiUsersSelfRatingsRecipeIdGet(env.Ctx, c.RecipeID, nil))
}

// RegisterCmd is "mealie account register".
type RegisterCmd struct {
	cmdutil.DataFlags
	Email         *string `name:"email" help:"Email address."`
	Username      *string `name:"username" help:"Username."`
	FullName      *string `name:"full-name" help:"Full name."`
	GroupToken    *string `name:"group-token" help:"Invitation token of an existing group."`
	Group         *string `name:"group" help:"Name of a new group to create."`
	Household     *string `name:"household" help:"Household name."`
	Locale        *string `name:"locale" help:"Locale, for example en-US."`
	Advanced      *bool   `name:"advanced" help:"Enable advanced features."`
	Private       *bool   `name:"private" help:"Make the new group private."`
	SeedData      *bool   `name:"seed-data" help:"Seed the new group with foods, units and labels."`
	PasswordStdin bool    `name:"password-stdin" help:"Read the password from stdin (sets password and passwordConfirm)."`
}

func (c *RegisterCmd) OperationIDs() []string {
	return []string{"register_new_user_api_users_register_post"}
}

func (c *RegisterCmd) Run(env *cmdutil.Env) error {
	fields := cmdutil.Fields{
		"email": c.Email, "username": c.Username, "fullName": c.FullName, "groupToken": c.GroupToken,
		"group": c.Group, "household": c.Household, "locale": c.Locale, "advanced": c.Advanced,
		"private": c.Private, "seedData": c.SeedData,
	}
	if err := withPassword(env, &c.DataFlags, fields, c.PasswordStdin, "password", "passwordConfirm"); err != nil {
		return err
	}
	body, err := c.Body(env, fields)
	if err != nil {
		return err
	}
	return env.Print(env.Client().RegisterNewUserApiUsersRegisterPostWithBody(env.Ctx, nil, cmdutil.JSON, cmdutil.Reader(body)))
}

// withPassword adds the password to fields under each key when --password-stdin is given, or when stdin is a
// terminal and --data was not given. Otherwise the password must come from --data.
func withPassword(env *cmdutil.Env, d *cmdutil.DataFlags, fields cmdutil.Fields, fromStdin bool, keys ...string) error {
	if fromStdin && d.Data == "-" {
		return cmdutil.Usagef("--password-stdin and --data - both read stdin, use --data @FILE")
	}
	if !fromStdin && (d.HasData() || !env.StdinIsTerminal) {
		return nil
	}
	pw, err := secret(env, fromStdin, "--password-stdin", "Password: ")
	if err != nil {
		return err
	}
	for _, k := range keys {
		fields[k] = &pw
	}
	return nil
}

// PasswordCmd is "mealie account password".
type PasswordCmd struct {
	Update PasswordUpdateCmd `cmd:"" help:"Change your password."`
	Forgot PasswordForgotCmd `cmd:"" help:"Send a password reset email."`
	Reset  PasswordResetCmd  `cmd:"" help:"Reset a password with the token from the reset email."`
}

// PasswordUpdateCmd is "mealie account password update".
type PasswordUpdateCmd struct {
	cmdutil.DataFlags
	PasswordStdin bool `name:"password-stdin" help:"Read the current password then the new password from stdin, one per line."`
}

func (c *PasswordUpdateCmd) OperationIDs() []string {
	return []string{"update_password_api_users_password_put"}
}

func (c *PasswordUpdateCmd) Run(env *cmdutil.Env) error {
	if err := env.RequireAuth(); err != nil {
		return err
	}
	if c.PasswordStdin && c.Data == "-" {
		return cmdutil.Usagef("--password-stdin and --data - both read stdin, use --data @FILE")
	}
	fields := cmdutil.Fields{}
	if c.PasswordStdin || (!c.HasData() && env.StdinIsTerminal) {
		pw, err := secretLines(env, c.PasswordStdin, "--password-stdin", "Current password: ", "New password: ")
		if err != nil {
			return err
		}
		fields["currentPassword"], fields["newPassword"] = &pw[0], &pw[1]
	} else if !c.HasData() {
		return cmdutil.Usagef("missing passwords: pass --password-stdin or --data")
	}
	body, err := c.Body(env, fields)
	if err != nil {
		return err
	}
	return env.Print(env.Client().UpdatePasswordApiUsersPasswordPutWithBody(env.Ctx, nil, cmdutil.JSON, cmdutil.Reader(body)))
}

// PasswordForgotCmd is "mealie account password forgot --email EMAIL".
type PasswordForgotCmd struct {
	cmdutil.DataFlags
	Email *string `name:"email" help:"Email address of the account."`
}

func (c *PasswordForgotCmd) OperationIDs() []string {
	return []string{"forgot_password_api_users_forgot_password_post"}
}

func (c *PasswordForgotCmd) Run(env *cmdutil.Env) error {
	body, err := c.Body(env, cmdutil.Fields{"email": c.Email})
	if err != nil {
		return err
	}
	return env.Print(env.Client().ForgotPasswordApiUsersForgotPasswordPostWithBody(env.Ctx, nil, cmdutil.JSON, cmdutil.Reader(body)))
}

// PasswordResetCmd is "mealie account password reset".
type PasswordResetCmd struct {
	cmdutil.DataFlags
	Token         *string `name:"token" help:"Reset token from the email."`
	Email         *string `name:"email" help:"Email address of the account."`
	PasswordStdin bool    `name:"password-stdin" help:"Read the new password from stdin (sets password and passwordConfirm)."`
}

func (c *PasswordResetCmd) OperationIDs() []string {
	return []string{"reset_password_api_users_reset_password_post"}
}

func (c *PasswordResetCmd) Run(env *cmdutil.Env) error {
	fields := cmdutil.Fields{"token": c.Token, "email": c.Email}
	if err := withPassword(env, &c.DataFlags, fields, c.PasswordStdin, "password", "passwordConfirm"); err != nil {
		return err
	}
	body, err := c.Body(env, fields)
	if err != nil {
		return err
	}
	return env.Print(env.Client().ResetPasswordApiUsersResetPasswordPostWithBody(env.Ctx, cmdutil.JSON, cmdutil.Reader(body)))
}

// TokenCmd is "mealie account token".
type TokenCmd struct {
	Create TokenCreateCmd `cmd:"" help:"Create an API token (shown once)."`
	Delete TokenDeleteCmd `cmd:"" help:"Delete an API token."`
}

// TokenCreateCmd is "mealie account token create <name>".
type TokenCreateCmd struct {
	Name          string  `arg:"" name:"name" help:"Token name."`
	IntegrationID *string `name:"integration-id" help:"Integration id (default generic)."`
}

func (c *TokenCreateCmd) OperationIDs() []string {
	return []string{"create_api_token_api_users_api_tokens_post"}
}

func (c *TokenCreateCmd) Run(env *cmdutil.Env) error {
	if err := env.RequireAuth(); err != nil {
		return err
	}
	body := map[string]any{"name": c.Name}
	if c.IntegrationID != nil {
		body["integrationId"] = *c.IntegrationID
	}
	err := env.Print(env.Client().CreateApiTokenApiUsersApiTokensPostWithBody(env.Ctx, nil, cmdutil.JSON, cmdutil.Reader(body)))
	if err == nil {
		io.WriteString(env.Stderr, tokenHint)
	}
	return err
}

const tokenHint = "The token is shown only once. To use it: printf '%s' TOKEN | mealie setup --api-key-stdin\n"

// TokenDeleteCmd is "mealie account token delete <token-id>".
type TokenDeleteCmd struct {
	TokenID int `arg:"" name:"token-id" help:"Token id (integer)."`
}

func (c *TokenDeleteCmd) OperationIDs() []string {
	return []string{"delete_api_token_api_users_api_tokens__token_id__delete"}
}

func (c *TokenDeleteCmd) Run(env *cmdutil.Env) error {
	if err := env.RequireAuth(); err != nil {
		return err
	}
	return env.Print(env.Client().DeleteApiTokenApiUsersApiTokensTokenIdDelete(env.Ctx, c.TokenID, nil))
}
