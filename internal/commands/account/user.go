package account

import (
	"github.com/damione1/mealie-cli/internal/cmdutil"
)

// UserCmd is the "mealie user" command group.
type UserCmd struct {
	Update   UserUpdateCmd `cmd:"" help:"Update a user (sent as given, the API has no single user read for this)."`
	Image    UserImageCmd  `cmd:"" help:"Upload a profile image."`
	Favorite FavoriteCmd   `cmd:"" help:"Favorite recipes of a user."`
	Rating   UserRatingCmd `cmd:"" help:"Recipe ratings of a user."`
}

// UserUpdateCmd is "mealie user update <id>".
type UserUpdateCmd struct {
	ID string `arg:"" name:"id" help:"User id."`
	cmdutil.DataFlags
	Email              *string `name:"email" help:"Email address (required by the API)."`
	Username           *string `name:"username" help:"Username."`
	FullName           *string `name:"full-name" help:"Full name."`
	Group              *string `name:"group" help:"Group name."`
	Household          *string `name:"household" help:"Household name."`
	Admin              *bool   `name:"admin" help:"Administrator."`
	Advanced           *bool   `name:"advanced" help:"Advanced features."`
	CanInvite          *bool   `name:"can-invite" help:"May invite users."`
	CanManage          *bool   `name:"can-manage" help:"May manage the group."`
	CanManageHousehold *bool   `name:"can-manage-household" help:"May manage the household."`
	CanOrganize        *bool   `name:"can-organize" help:"May edit tags, categories and tools."`
}

func (c *UserUpdateCmd) OperationIDs() []string {
	return []string{"update_user_api_users__item_id__put"}
}

func (c *UserUpdateCmd) Run(env *cmdutil.Env) error {
	if err := env.RequireAuth(); err != nil {
		return err
	}
	body, err := c.Body(env, cmdutil.Fields{
		"email": c.Email, "username": c.Username, "fullName": c.FullName, "group": c.Group,
		"household": c.Household, "admin": c.Admin, "advanced": c.Advanced, "canInvite": c.CanInvite,
		"canManage": c.CanManage, "canManageHousehold": c.CanManageHousehold, "canOrganize": c.CanOrganize,
	})
	if err != nil {
		return err
	}
	return env.Print(env.Client().UpdateUserApiUsersItemIdPutWithBody(env.Ctx, c.ID, nil, cmdutil.JSON, cmdutil.Reader(body)))
}

// UserImageCmd is "mealie user image <id> <file>".
type UserImageCmd struct {
	ID   string `arg:"" name:"id" help:"User id."`
	File string `arg:"" name:"file" type:"existingfile" help:"Image file."`
}

func (c *UserImageCmd) OperationIDs() []string {
	return []string{"update_user_image_api_users__id__image_post"}
}

func (c *UserImageCmd) Run(env *cmdutil.Env) error {
	if err := env.RequireAuth(); err != nil {
		return err
	}
	ct, body, err := cmdutil.Multipart(cmdutil.FilePart("profile", c.File))
	if err != nil {
		return err
	}
	return env.Print(env.Client().UpdateUserImageApiUsersIdImagePostWithBody(env.Ctx, c.ID, nil, ct, body))
}

// FavoriteCmd is "mealie user favorite".
type FavoriteCmd struct {
	List   FavoriteListCmd   `cmd:"" help:"List the favorites of a user."`
	Add    FavoriteAddCmd    `cmd:"" help:"Mark a recipe as favorite."`
	Remove FavoriteRemoveCmd `cmd:"" help:"Remove a recipe from the favorites."`
}

// FavoriteListCmd is "mealie user favorite list <id>".
type FavoriteListCmd struct {
	ID string `arg:"" name:"id" help:"User id."`
}

func (c *FavoriteListCmd) OperationIDs() []string {
	return []string{"get_favorites_api_users__id__favorites_get"}
}

func (c *FavoriteListCmd) Run(env *cmdutil.Env) error {
	if err := env.RequireAuth(); err != nil {
		return err
	}
	return env.Print(env.Client().GetFavoritesApiUsersIdFavoritesGet(env.Ctx, c.ID, nil))
}

// FavoriteAddCmd is "mealie user favorite add <id> <slug>".
type FavoriteAddCmd struct {
	ID   string `arg:"" name:"id" help:"User id."`
	Slug string `arg:"" name:"slug" help:"Recipe slug."`
}

func (c *FavoriteAddCmd) OperationIDs() []string {
	return []string{"add_favorite_api_users__id__favorites__slug__post"}
}

func (c *FavoriteAddCmd) Run(env *cmdutil.Env) error {
	if err := env.RequireAuth(); err != nil {
		return err
	}
	return env.Print(env.Client().AddFavoriteApiUsersIdFavoritesSlugPost(env.Ctx, c.ID, c.Slug, nil))
}

// FavoriteRemoveCmd is "mealie user favorite remove <id> <slug>".
type FavoriteRemoveCmd struct {
	ID   string `arg:"" name:"id" help:"User id."`
	Slug string `arg:"" name:"slug" help:"Recipe slug."`
}

func (c *FavoriteRemoveCmd) OperationIDs() []string {
	return []string{"remove_favorite_api_users__id__favorites__slug__delete"}
}

func (c *FavoriteRemoveCmd) Run(env *cmdutil.Env) error {
	if err := env.RequireAuth(); err != nil {
		return err
	}
	return env.Print(env.Client().RemoveFavoriteApiUsersIdFavoritesSlugDelete(env.Ctx, c.ID, c.Slug, nil))
}

// UserRatingCmd is "mealie user rating".
type UserRatingCmd struct {
	List RatingListCmd `cmd:"" help:"List the ratings of a user."`
	Set  RatingSetCmd  `cmd:"" help:"Rate a recipe and or mark it as favorite."`
}

// RatingListCmd is "mealie user rating list <id>".
type RatingListCmd struct {
	ID string `arg:"" name:"id" help:"User id."`
}

func (c *RatingListCmd) OperationIDs() []string {
	return []string{"get_ratings_api_users__id__ratings_get"}
}

func (c *RatingListCmd) Run(env *cmdutil.Env) error {
	if err := env.RequireAuth(); err != nil {
		return err
	}
	return env.Print(env.Client().GetRatingsApiUsersIdRatingsGet(env.Ctx, c.ID, nil))
}

// RatingSetCmd is "mealie user rating set <id> <slug>".
type RatingSetCmd struct {
	ID   string `arg:"" name:"id" help:"User id."`
	Slug string `arg:"" name:"slug" help:"Recipe slug."`
	cmdutil.DataFlags
	Rating   *float64 `name:"rating" help:"Rating, usually 0 to 5."`
	Favorite *bool    `name:"favorite" negatable:"" help:"Mark (or with --no-favorite unmark) as favorite."`
}

func (c *RatingSetCmd) OperationIDs() []string {
	return []string{"set_rating_api_users__id__ratings__slug__post"}
}

func (c *RatingSetCmd) Run(env *cmdutil.Env) error {
	if err := env.RequireAuth(); err != nil {
		return err
	}
	body, err := c.Body(env, cmdutil.Fields{"rating": c.Rating, "isFavorite": c.Favorite})
	if err != nil {
		return err
	}
	return env.Print(env.Client().SetRatingApiUsersIdRatingsSlugPostWithBody(env.Ctx, c.ID, c.Slug, nil, cmdutil.JSON, cmdutil.Reader(body)))
}
