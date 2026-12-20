package recipe

import (
	"path/filepath"
	"strings"

	"github.com/damione1/mealie-cli/internal/cmdutil"
	"github.com/damione1/mealie-cli/internal/mealie"
)

// ImageCmd is "mealie recipe image".
type ImageCmd struct {
	Upload ImageUploadCmd `cmd:"" help:"Upload a local image file."`
	Scrape ImageScrapeCmd `cmd:"" help:"Download the image from a URL."`
	Delete ImageDeleteCmd `cmd:"" help:"Delete the recipe image."`
}

// ImageUploadCmd is "mealie recipe image upload <slug> <file>".
type ImageUploadCmd struct {
	Slug      string `arg:"" help:"Recipe slug."`
	Image     string `arg:"" name:"file" type:"existingfile" help:"Image file."`
	Extension string `name:"extension" placeholder:"EXT" help:"Image extension (default: from the file name)."`
}

func (c *ImageUploadCmd) OperationIDs() []string {
	return []string{"update_recipe_image_api_recipes__slug__image_put"}
}

func (c *ImageUploadCmd) Run(env *cmdutil.Env) error {
	if err := env.RequireAuth(); err != nil {
		return err
	}
	ext, err := extension(c.Extension, c.Image)
	if err != nil {
		return err
	}
	ct, body, err := cmdutil.Multipart(cmdutil.FilePart("image", c.Image), cmdutil.FieldPart("extension", ext))
	if err != nil {
		return err
	}
	return env.Print(env.Client().UpdateRecipeImageApiRecipesSlugImagePutWithBody(env.Ctx, c.Slug, nil, ct, body))
}

func extension(flag, path string) (string, error) {
	if flag != "" {
		return strings.TrimPrefix(flag, "."), nil
	}
	ext := strings.TrimPrefix(filepath.Ext(path), ".")
	if ext == "" {
		return "", cmdutil.Usagef("%s has no extension, pass --extension", path)
	}
	return strings.ToLower(ext), nil
}

// ImageScrapeCmd is "mealie recipe image scrape <slug> <url>".
type ImageScrapeCmd struct {
	Slug string `arg:"" help:"Recipe slug."`
	URL  string `arg:"" name:"url" help:"Image URL."`
}

func (c *ImageScrapeCmd) OperationIDs() []string {
	return []string{"scrape_image_url_api_recipes__slug__image_post"}
}

func (c *ImageScrapeCmd) Run(env *cmdutil.Env) error {
	if err := env.RequireAuth(); err != nil {
		return err
	}
	body := map[string]any{"url": c.URL}
	return env.Print(env.Client().ScrapeImageUrlApiRecipesSlugImagePostWithBody(env.Ctx, c.Slug, nil, cmdutil.JSON, cmdutil.Reader(body)))
}

// ImageDeleteCmd is "mealie recipe image delete <slug>".
type ImageDeleteCmd struct {
	Slug string `arg:"" help:"Recipe slug."`
}

func (c *ImageDeleteCmd) OperationIDs() []string {
	return []string{"delete_recipe_image_api_recipes__slug__image_delete"}
}

func (c *ImageDeleteCmd) Run(env *cmdutil.Env) error {
	if err := env.RequireAuth(); err != nil {
		return err
	}
	return env.Print(env.Client().DeleteRecipeImageApiRecipesSlugImageDelete(env.Ctx, c.Slug, nil))
}

// AssetCmd is "mealie recipe asset".
type AssetCmd struct {
	Upload AssetUploadCmd `cmd:"" help:"Upload a local file as an asset."`
	AddURL AssetAddURLCmd `cmd:"" name:"add-url" help:"Download a file from a URL as an asset."`
}

// AssetUploadCmd is "mealie recipe asset upload <slug> <file>".
type AssetUploadCmd struct {
	Slug      string `arg:"" help:"Recipe slug."`
	Path      string `arg:"" name:"file" type:"existingfile" help:"Asset file."`
	Name      string `name:"name" help:"Asset name (default: the file name without extension)."`
	Icon      string `name:"icon" default:"mdi-file" help:"Material Design icon name."`
	Extension string `name:"extension" placeholder:"EXT" help:"File extension (default: from the file name)."`
}

func (c *AssetUploadCmd) OperationIDs() []string {
	return []string{"upload_recipe_asset_api_recipes__slug__assets_post"}
}

func (c *AssetUploadCmd) Run(env *cmdutil.Env) error {
	if err := env.RequireAuth(); err != nil {
		return err
	}
	ext, err := extension(c.Extension, c.Path)
	if err != nil {
		return err
	}
	name := c.Name
	if name == "" {
		base := filepath.Base(c.Path)
		name = strings.TrimSuffix(base, filepath.Ext(base))
	}
	ct, body, err := cmdutil.Multipart(
		cmdutil.FieldPart("name", name),
		cmdutil.FieldPart("icon", c.Icon),
		cmdutil.FieldPart("extension", ext),
		cmdutil.FilePart("file", c.Path),
	)
	if err != nil {
		return err
	}
	return env.Print(env.Client().UploadRecipeAssetApiRecipesSlugAssetsPostWithBody(env.Ctx, c.Slug, nil, ct, body))
}

// AssetAddURLCmd is "mealie recipe asset add-url <slug> <url>".
type AssetAddURLCmd struct {
	Slug string `arg:"" help:"Recipe slug."`
	URL  string `arg:"" name:"url" help:"File URL."`
}

func (c *AssetAddURLCmd) OperationIDs() []string {
	return []string{"create_recipe_asset_from_url_api_recipes__slug__assets_url_post"}
}

func (c *AssetAddURLCmd) Run(env *cmdutil.Env) error {
	if err := env.RequireAuth(); err != nil {
		return err
	}
	body := map[string]any{"url": c.URL}
	return env.Print(env.Client().CreateRecipeAssetFromUrlApiRecipesSlugAssetsUrlPostWithBody(env.Ctx, c.Slug, nil, cmdutil.JSON, cmdutil.Reader(body)))
}

// ExportCmd is "mealie recipe export".
type ExportCmd struct {
	Formats ExportFormatsCmd `cmd:"" help:"List the export formats and templates."`
	Get     ExportGetCmd     `cmd:"" help:"Render a recipe with a template."`
	PDF     ExportPDFCmd     `cmd:"" name:"pdf" help:"Render a recipe as PDF."`
}

// ExportFormatsCmd is "mealie recipe export formats".
type ExportFormatsCmd struct{}

func (c *ExportFormatsCmd) OperationIDs() []string {
	return []string{"get_recipe_formats_and_templates_api_recipes_exports_get"}
}

func (c *ExportFormatsCmd) Run(env *cmdutil.Env) error {
	if err := env.RequireAuth(); err != nil {
		return err
	}
	return env.Print(env.Client().GetRecipeFormatsAndTemplatesApiRecipesExportsGet(env.Ctx, nil))
}

// ExportGetCmd is "mealie recipe export get <slug> --template NAME [--out FILE]".
type ExportGetCmd struct {
	Slug     string `arg:"" help:"Recipe slug."`
	Template string `name:"template" required:"" placeholder:"NAME" help:"Template name (see 'recipe export formats')."`
	cmdutil.OutFlags
}

func (c *ExportGetCmd) OperationIDs() []string {
	return []string{"get_recipe_as_format_api_recipes__slug__exports_get"}
}

func (c *ExportGetCmd) Run(env *cmdutil.Env) error {
	if err := env.RequireAuth(); err != nil {
		return err
	}
	params := &mealie.GetRecipeAsFormatApiRecipesSlugExportsGetParams{TemplateName: c.Template}
	return env.Print(env.Client().GetRecipeAsFormatApiRecipesSlugExportsGet(env.Ctx, c.Slug, params))
}

// ExportPDFCmd is "mealie recipe export pdf <slug> [--out FILE]".
type ExportPDFCmd struct {
	Slug          string `arg:"" help:"Recipe slug."`
	IncludeImages *bool  `name:"include-images" help:"Include the recipe images."`
	cmdutil.OutFlags
}

func (c *ExportPDFCmd) OperationIDs() []string {
	return []string{"get_recipe_as_pdf_api_recipes__slug__exports_pdf_get"}
}

func (c *ExportPDFCmd) Run(env *cmdutil.Env) error {
	if err := env.RequireAuth(); err != nil {
		return err
	}
	params := &mealie.GetRecipeAsPdfApiRecipesSlugExportsPdfGetParams{IncludeImages: c.IncludeImages}
	return env.Print(env.Client().GetRecipeAsPdfApiRecipesSlugExportsPdfGet(env.Ctx, c.Slug, params))
}
