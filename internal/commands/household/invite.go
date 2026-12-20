package household

import "github.com/damione1/mealie-cli/internal/cmdutil"

// InviteCmd is "mealie household invite".
type InviteCmd struct {
	List   InviteListCmd   `cmd:"" help:"List invitation tokens."`
	Create InviteCreateCmd `cmd:"" help:"Create an invitation token."`
	Email  InviteEmailCmd  `cmd:"" help:"Email an invitation token."`
}

// InviteListCmd is "mealie household invite list".
type InviteListCmd struct{}

func (c *InviteListCmd) OperationIDs() []string {
	return []string{"get_invite_tokens_api_households_invitations_get"}
}

func (c *InviteListCmd) Columns() cmdutil.Columns {
	return cmdutil.Columns{"token", "usesLeft", "householdId"}
}

func (c *InviteListCmd) Run(env *cmdutil.Env) error {
	if err := env.RequireAuth(); err != nil {
		return err
	}
	return env.Print(env.Client().GetInviteTokensApiHouseholdsInvitationsGet(env.Ctx, nil))
}

// InviteCreateCmd is "mealie household invite create".
type InviteCreateCmd struct {
	cmdutil.DataFlags
	Uses        *int    `name:"uses" help:"Number of times the token can be used."`
	GroupID     *string `name:"group-id" placeholder:"UUID" help:"Group the invited user joins (defaults to yours)."`
	HouseholdID *string `name:"household-id" placeholder:"UUID" help:"Household the invited user joins (defaults to yours)."`
}

func (c *InviteCreateCmd) OperationIDs() []string {
	return []string{"create_invite_token_api_households_invitations_post"}
}

func (c *InviteCreateCmd) Run(env *cmdutil.Env) error {
	if err := env.RequireAuth(); err != nil {
		return err
	}
	body, err := c.Body(env, cmdutil.Fields{"uses": c.Uses, "groupId": c.GroupID, "householdId": c.HouseholdID})
	if err != nil {
		return err
	}
	return env.Print(env.Client().CreateInviteTokenApiHouseholdsInvitationsPostWithBody(env.Ctx, nil, cmdutil.JSON, cmdutil.Reader(body)))
}

// InviteEmailCmd is "mealie household invite email".
type InviteEmailCmd struct {
	cmdutil.DataFlags
	Email *string `name:"email" help:"Recipient address."`
	Token *string `name:"token" help:"Invitation token to send."`
}

func (c *InviteEmailCmd) OperationIDs() []string {
	return []string{"email_invitation_api_households_invitations_email_post"}
}

func (c *InviteEmailCmd) Run(env *cmdutil.Env) error {
	if err := env.RequireAuth(); err != nil {
		return err
	}
	body, err := c.Body(env, cmdutil.Fields{"email": c.Email, "token": c.Token})
	if err != nil {
		return err
	}
	return env.Print(env.Client().EmailInvitationApiHouseholdsInvitationsEmailPostWithBody(env.Ctx, nil, cmdutil.JSON, cmdutil.Reader(body)))
}
