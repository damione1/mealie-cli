// Package cli declares the full command tree and the program entry point.
package cli

import (
	"context"
	"fmt"
	"os"
	"os/signal"

	"golang.org/x/term"

	"github.com/damione1/mealie-cli/internal/cmdutil"
	"github.com/damione1/mealie-cli/internal/commands/account"
	"github.com/damione1/mealie-cli/internal/commands/admin"
	"github.com/damione1/mealie-cli/internal/commands/app"
	"github.com/damione1/mealie-cli/internal/commands/catalog"
	"github.com/damione1/mealie-cli/internal/commands/explore"
	"github.com/damione1/mealie-cli/internal/commands/group"
	"github.com/damione1/mealie-cli/internal/commands/groupai"
	"github.com/damione1/mealie-cli/internal/commands/household"
	"github.com/damione1/mealie-cli/internal/commands/media"
	"github.com/damione1/mealie-cli/internal/commands/planning"
	"github.com/damione1/mealie-cli/internal/commands/recipe"
	"github.com/damione1/mealie-cli/internal/commands/recipesocial"
	"github.com/damione1/mealie-cli/internal/commands/setup"
)

// CLI is the whole command tree. Group packages own the types; this file is frozen after the foundation.
type CLI struct {
	cmdutil.Globals

	Setup  setup.SetupCmd  `cmd:"" help:"Store server URL and API key in the config file."`
	Config setup.ConfigCmd `cmd:"" help:"Inspect the local configuration."`

	App     app.Cmd            `cmd:"" help:"Public server information."`
	Auth    account.AuthCmd    `cmd:"" help:"Login, logout, token refresh and OAuth endpoints."`
	Account account.AccountCmd `cmd:"" help:"The authenticated user: profile, password, API tokens."`
	User    account.UserCmd    `cmd:"" help:"Other users: favorites, ratings, profile image."`
	Recipe  struct {
		recipe.Cmd `embed:""`
		Comment    recipesocial.CommentCmd  `cmd:"" help:"Recipe comments."`
		Timeline   recipesocial.TimelineCmd `cmd:"" help:"Recipe timeline events."`
		Share      recipesocial.ShareCmd    `cmd:"" help:"Recipe share tokens and shared recipes."`
	} `cmd:"" help:"Recipes."`
	Media     media.Cmd            `cmd:"" help:"Download images, assets and files."`
	Explore   explore.Cmd          `cmd:"" help:"Public, read only browsing of a group."`
	Food      catalog.FoodCmd      `cmd:"" help:"Foods."`
	Unit      catalog.UnitCmd      `cmd:"" help:"Units."`
	Label     catalog.LabelCmd     `cmd:"" help:"Multi purpose labels."`
	Tag       catalog.TagCmd       `cmd:"" help:"Recipe tags."`
	Category  catalog.CategoryCmd  `cmd:"" help:"Recipe categories."`
	Tool      catalog.ToolCmd      `cmd:"" help:"Recipe tools."`
	Mealplan  planning.MealplanCmd `cmd:"" help:"Meal plans, rules and iCal feed."`
	List      planning.ListCmd     `cmd:"" aliases:"shopping" help:"Shopping lists and their items."`
	Cookbook  planning.CookbookCmd `cmd:"" help:"Cookbooks."`
	Household household.Cmd        `cmd:"" help:"Current household, members, invites, webhooks, notifiers, actions."`
	Group     struct {
		group.Cmd `embed:""`
		AI        groupai.Cmd `cmd:"" name:"ai" help:"Group AI providers, prompts and settings."`
	} `cmd:"" help:"Current group, members, preferences, reports, migrations."`
	Admin admin.Cmd `cmd:"" help:"Server administration (admin token required)."`
}

// Main runs the CLI with the process environment and returns the exit code.
func Main(args []string) int {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()
	stdinFd := int(os.Stdin.Fd())
	io := cmdutil.DefaultIO(ctx,
		term.IsTerminal(stdinFd),
		term.IsTerminal(int(os.Stdout.Fd())),
		func(prompt string) (string, error) {
			fmt.Fprint(os.Stderr, prompt)
			b, err := term.ReadPassword(stdinFd)
			fmt.Fprintln(os.Stderr)
			return string(b), err
		})
	return cmdutil.Execute(&CLI{}, args, io)
}
