// Package media implements "mealie media": downloads of recipe images and assets, timeline images, user images
// and files referenced by a download token.
package media

import (
	"github.com/damione1/mealie-cli/internal/cmdutil"
	"github.com/damione1/mealie-cli/internal/mealie"
)

// Cmd is the "mealie media" command group.
type Cmd struct {
	Download      DownloadCmd      `cmd:"" help:"Download a file with a token (backups, bulk exports)."`
	RecipeImage   RecipeImageCmd   `cmd:"" name:"recipe-image" help:"Download a recipe image."`
	RecipeAsset   RecipeAssetCmd   `cmd:"" name:"recipe-asset" help:"Download a recipe asset."`
	TimelineImage TimelineImageCmd `cmd:"" name:"timeline-image" help:"Download a recipe timeline event image."`
	UserImage     UserImageCmd     `cmd:"" name:"user-image" help:"Download a user profile image."`
	Validate      ValidateCmd      `cmd:"" help:"Fetch the Docker validation text file."`
}

// DownloadCmd is "mealie media download".
type DownloadCmd struct {
	cmdutil.OutFlags
	Token string `name:"token" required:"" placeholder:"TOKEN" help:"File token from 'admin backup get' or 'recipe bulk export-download'."`
}

func (c *DownloadCmd) OperationIDs() []string {
	return []string{"download_file_api_utils_download_get"}
}

func (c *DownloadCmd) Run(env *cmdutil.Env) error {
	return env.Print(env.Client().DownloadFileApiUtilsDownloadGet(env.Ctx, &mealie.DownloadFileApiUtilsDownloadGetParams{Token: &c.Token}))
}

// RecipeImageCmd is "mealie media recipe-image".
type RecipeImageCmd struct {
	cmdutil.OutFlags
	RecipeID string `arg:"" name:"recipe-id" help:"Recipe id."`
	FileName string `arg:"" name:"file-name" enum:"original.webp,min-original.webp,tiny-original.webp" help:"Image size: original.webp, min-original.webp or tiny-original.webp."`
}

func (c *RecipeImageCmd) OperationIDs() []string {
	return []string{"get_recipe_img_api_media_recipes__recipe_id__images__file_name__get"}
}

func (c *RecipeImageCmd) Run(env *cmdutil.Env) error {
	return env.Print(env.Client().GetRecipeImgApiMediaRecipesRecipeIdImagesFileNameGet(env.Ctx, c.RecipeID, mealie.ImageType(c.FileName)))
}

// RecipeAssetCmd is "mealie media recipe-asset".
type RecipeAssetCmd struct {
	cmdutil.OutFlags
	RecipeID string `arg:"" name:"recipe-id" help:"Recipe id."`
	FileName string `arg:"" name:"file-name" help:"Asset file name."`
}

func (c *RecipeAssetCmd) OperationIDs() []string {
	return []string{"get_recipe_asset_api_media_recipes__recipe_id__assets__file_name__get"}
}

func (c *RecipeAssetCmd) Run(env *cmdutil.Env) error {
	return env.Print(env.Client().GetRecipeAssetApiMediaRecipesRecipeIdAssetsFileNameGet(env.Ctx, c.RecipeID, c.FileName))
}

// TimelineImageCmd is "mealie media timeline-image".
type TimelineImageCmd struct {
	cmdutil.OutFlags
	RecipeID string `arg:"" name:"recipe-id" help:"Recipe id."`
	EventID  string `arg:"" name:"event-id" help:"Timeline event id."`
	FileName string `arg:"" name:"file-name" enum:"original.webp,min-original.webp,tiny-original.webp" help:"Image size: original.webp, min-original.webp or tiny-original.webp."`
}

func (c *TimelineImageCmd) OperationIDs() []string {
	return []string{"get_recipe_timeline_event_img_api_media_recipes__recipe_id__images_timeline__timeline_event_id___file_name__get"}
}

func (c *TimelineImageCmd) Run(env *cmdutil.Env) error {
	return env.Print(env.Client().GetRecipeTimelineEventImgApiMediaRecipesRecipeIdImagesTimelineTimelineEventIdFileNameGet(
		env.Ctx, c.RecipeID, c.EventID, mealie.ImageType(c.FileName)))
}

// UserImageCmd is "mealie media user-image".
type UserImageCmd struct {
	cmdutil.OutFlags
	UserID   string `arg:"" name:"user-id" help:"User id."`
	FileName string `arg:"" name:"file-name" help:"Image file name, for example profile.webp."`
}

func (c *UserImageCmd) OperationIDs() []string {
	return []string{"get_user_image_api_media_users__user_id___file_name__get"}
}

func (c *UserImageCmd) Run(env *cmdutil.Env) error {
	return env.Print(env.Client().GetUserImageApiMediaUsersUserIdFileNameGet(env.Ctx, c.UserID, c.FileName))
}

// ValidateCmd is "mealie media validate".
type ValidateCmd struct {
	cmdutil.OutFlags
}

func (c *ValidateCmd) OperationIDs() []string {
	return []string{"get_validation_text_api_media_docker_validate_txt_get"}
}

func (c *ValidateCmd) Run(env *cmdutil.Env) error {
	return env.Print(env.Client().GetValidationTextApiMediaDockerValidateTxtGet(env.Ctx))
}
