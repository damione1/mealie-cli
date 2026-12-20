package recipe

import (
	"io"
	"os"
	"strconv"
	"strings"

	"github.com/damione1/mealie-cli/internal/cmdutil"
)

// ImportCmd is "mealie recipe import".
type ImportCmd struct {
	URL     ImportURLCmd     `cmd:"" name:"url" help:"Scrape a recipe from a web page."`
	URLs    ImportURLsCmd    `cmd:"" name:"urls" help:"Scrape several web pages in the background."`
	HTML    ImportHTMLCmd    `cmd:"" name:"html" help:"Create a recipe from HTML or schema.org JSON."`
	Zip     ImportZipCmd     `cmd:"" name:"zip" help:"Create a recipe from a Mealie zip archive."`
	AI      ImportAICmd      `cmd:"" name:"ai" help:"Create a recipe with AI from text, a URL, images or documents."`
	TestURL ImportTestURLCmd `cmd:"" name:"test-url" help:"Test scraping a URL without creating a recipe."`
}

// OrganizerFlags select whether scraped tags and categories are kept.
type OrganizerFlags struct {
	IncludeTags       *bool `name:"include-tags" help:"Keep the tags found on the page."`
	IncludeCategories *bool `name:"include-categories" help:"Keep the categories found on the page."`
}

// StreamFlag selects the server sent events variant of an import.
type StreamFlag struct {
	Stream bool `name:"stream" help:"Stream progress events as NDJSON."`
}

// ImportURLCmd is "mealie recipe import url <url> [--stream]".
type ImportURLCmd struct {
	URL string `arg:"" name:"url" help:"Page URL."`
	cmdutil.DataFlags
	OrganizerFlags
	StreamFlag
}

const (
	opImportURL       = "parse_recipe_url_api_recipes_create_url_post"
	opImportURLStream = "parse_recipe_url_stream_api_recipes_create_url_stream_post"
)

func (c *ImportURLCmd) OperationIDs() []string { return []string{opImportURL, opImportURLStream} }

func (c *ImportURLCmd) Run(env *cmdutil.Env) error {
	if err := env.RequireAuth(); err != nil {
		return err
	}
	body, err := c.Body(env, cmdutil.Fields{
		"url": &c.URL, "includeTags": c.IncludeTags, "includeCategories": c.IncludeCategories,
	})
	if err != nil {
		return err
	}
	if c.Stream {
		env.SetOperation(opImportURLStream)
		return env.StreamSSE(env.Client().ParseRecipeUrlStreamApiRecipesCreateUrlStreamPostWithBody(env.Ctx, nil, cmdutil.JSON, cmdutil.Reader(body)))
	}
	env.SetOperation(opImportURL)
	return env.Print(env.Client().ParseRecipeUrlApiRecipesCreateUrlPostWithBody(env.Ctx, nil, cmdutil.JSON, cmdutil.Reader(body)))
}

// ImportURLsCmd is "mealie recipe import urls <url>...".
type ImportURLsCmd struct {
	URLs []string `arg:"" name:"url" optional:"" sep:"none" help:"Page URLs (or give {\"imports\": [...]} with --data)."`
	cmdutil.DataFlags
}

func (c *ImportURLsCmd) OperationIDs() []string {
	return []string{"parse_recipe_url_bulk_api_recipes_create_url_bulk_post"}
}

func (c *ImportURLsCmd) Run(env *cmdutil.Env) error {
	if err := env.RequireAuth(); err != nil {
		return err
	}
	if len(c.URLs) == 0 && !c.HasData() {
		return cmdutil.Usagef("give at least one URL, or --data with {\"imports\": [...]}")
	}
	var imports []any
	for _, u := range c.URLs {
		imports = append(imports, map[string]any{"url": u})
	}
	body, err := c.Body(env, cmdutil.Fields{"imports": imports})
	if err != nil {
		return err
	}
	return env.Print(env.Client().ParseRecipeUrlBulkApiRecipesCreateUrlBulkPostWithBody(env.Ctx, nil, cmdutil.JSON, cmdutil.Reader(body)))
}

// ImportHTMLCmd is "mealie recipe import html --html TEXT [--stream]".
type ImportHTMLCmd struct {
	HTML      *string `name:"html" placeholder:"TEXT" help:"HTML or schema.org JSON, @FILE to read a file, - to read stdin."`
	SourceURL *string `name:"source-url" placeholder:"URL" help:"Page the content came from."`
	cmdutil.DataFlags
	OrganizerFlags
	StreamFlag
}

const (
	opImportHTML       = "create_recipe_from_html_or_json_api_recipes_create_html_or_json_post"
	opImportHTMLStream = "create_recipe_from_html_or_json_stream_api_recipes_create_html_or_json_stream_post"
)

func (c *ImportHTMLCmd) OperationIDs() []string { return []string{opImportHTML, opImportHTMLStream} }

func (c *ImportHTMLCmd) Run(env *cmdutil.Env) error {
	if err := env.RequireAuth(); err != nil {
		return err
	}
	if c.HTML == nil && !c.HasData() {
		return cmdutil.Usagef("--html (or --data with a \"data\" field) is required")
	}
	var content *string
	if c.HTML != nil {
		s, err := readText(env, *c.HTML)
		if err != nil {
			return err
		}
		content = &s
	}
	body, err := c.Body(env, cmdutil.Fields{
		"data": content, "url": c.SourceURL,
		"includeTags": c.IncludeTags, "includeCategories": c.IncludeCategories,
	})
	if err != nil {
		return err
	}
	if c.Stream {
		env.SetOperation(opImportHTMLStream)
		return env.StreamSSE(env.Client().CreateRecipeFromHtmlOrJsonStreamApiRecipesCreateHtmlOrJsonStreamPostWithBody(env.Ctx, nil, cmdutil.JSON, cmdutil.Reader(body)))
	}
	env.SetOperation(opImportHTML)
	return env.Print(env.Client().CreateRecipeFromHtmlOrJsonApiRecipesCreateHtmlOrJsonPostWithBody(env.Ctx, nil, cmdutil.JSON, cmdutil.Reader(body)))
}

// readText resolves @FILE and - (stdin) the way --data does, for text flags.
func readText(env *cmdutil.Env, v string) (string, error) {
	switch {
	case v == "-":
		b, err := io.ReadAll(env.Stdin)
		if err != nil {
			return "", cmdutil.Internalf("reading stdin: %v", err)
		}
		return string(b), nil
	case strings.HasPrefix(v, "@"):
		b, err := os.ReadFile(v[1:])
		if err != nil {
			return "", cmdutil.Internalf("reading %s: %v", v[1:], err)
		}
		return string(b), nil
	}
	return v, nil
}

// ImportZipCmd is "mealie recipe import zip <file>".
type ImportZipCmd struct {
	Archive string `arg:"" name:"file" type:"existingfile" help:"Zip archive exported by Mealie."`
}

func (c *ImportZipCmd) OperationIDs() []string {
	return []string{"create_recipe_from_zip_api_recipes_create_zip_post"}
}

func (c *ImportZipCmd) Run(env *cmdutil.Env) error {
	if err := env.RequireAuth(); err != nil {
		return err
	}
	ct, body, err := cmdutil.Multipart(cmdutil.FilePart("archive", c.Archive))
	if err != nil {
		return err
	}
	return env.Print(env.Client().CreateRecipeFromZipApiRecipesCreateZipPostWithBody(env.Ctx, nil, ct, body))
}

// ImportAICmd is "mealie recipe import ai [--stream]".
type ImportAICmd struct {
	Content             *string  `name:"content" placeholder:"TEXT" help:"Recipe text, @FILE to read a file, - to read stdin."`
	SourceURL           *string  `name:"source-url" placeholder:"URL" help:"Page to read the recipe from."`
	TranslateLanguage   *string  `name:"translate-language" placeholder:"LANG" help:"Translate the recipe to this language."`
	CreateNewOrganizers *bool    `name:"create-new-organizers" help:"Create missing tags, categories and tools."`
	Image               []string `name:"image" sep:"none" type:"existingfile" placeholder:"PATH" help:"Image of the recipe (repeatable)."`
	Document            []string `name:"document" sep:"none" type:"existingfile" placeholder:"PATH" help:"Document with the recipe (repeatable)."`
	StreamFlag
}

const (
	opImportAI       = "create_recipe_with_ai_api_recipes_create_ai_post"
	opImportAIStream = "create_recipe_with_ai_stream_api_recipes_create_ai_stream_post"
)

func (c *ImportAICmd) OperationIDs() []string { return []string{opImportAI, opImportAIStream} }

func (c *ImportAICmd) Run(env *cmdutil.Env) error {
	if err := env.RequireAuth(); err != nil {
		return err
	}
	if c.Content == nil && c.SourceURL == nil && len(c.Image) == 0 && len(c.Document) == 0 {
		return cmdutil.Usagef("give --content, --source-url, --image or --document")
	}
	var parts []cmdutil.Part
	if c.Content != nil {
		s, err := readText(env, *c.Content)
		if err != nil {
			return err
		}
		parts = append(parts, cmdutil.FieldPart("content", s))
	}
	if c.SourceURL != nil {
		parts = append(parts, cmdutil.FieldPart("url", *c.SourceURL))
	}
	if c.TranslateLanguage != nil {
		parts = append(parts, cmdutil.FieldPart("translateLanguage", *c.TranslateLanguage))
	}
	if c.CreateNewOrganizers != nil {
		parts = append(parts, cmdutil.FieldPart("createNewOrganizers", strconv.FormatBool(*c.CreateNewOrganizers)))
	}
	for _, p := range c.Image {
		parts = append(parts, cmdutil.FilePart("images", p))
	}
	for _, p := range c.Document {
		parts = append(parts, cmdutil.FilePart("documents", p))
	}
	ct, body, err := cmdutil.Multipart(parts...)
	if err != nil {
		return err
	}
	if c.Stream {
		env.SetOperation(opImportAIStream)
		return env.StreamSSE(env.Client().CreateRecipeWithAiStreamApiRecipesCreateAiStreamPostWithBody(env.Ctx, nil, ct, body))
	}
	env.SetOperation(opImportAI)
	return env.Print(env.Client().CreateRecipeWithAiApiRecipesCreateAiPostWithBody(env.Ctx, nil, ct, body))
}

// ImportTestURLCmd is "mealie recipe import test-url <url>".
type ImportTestURLCmd struct {
	URL       string `arg:"" name:"url" help:"Page URL."`
	UseOpenAI *bool  `name:"use-openai" help:"Let the server use its AI provider to parse the page."`
	cmdutil.DataFlags
}

func (c *ImportTestURLCmd) OperationIDs() []string {
	return []string{"test_parse_recipe_url_api_recipes_test_scrape_url_post"}
}

func (c *ImportTestURLCmd) Run(env *cmdutil.Env) error {
	if err := env.RequireAuth(); err != nil {
		return err
	}
	body, err := c.Body(env, cmdutil.Fields{"url": &c.URL, "useOpenAI": c.UseOpenAI})
	if err != nil {
		return err
	}
	return env.Print(env.Client().TestParseRecipeUrlApiRecipesTestScrapeUrlPostWithBody(env.Ctx, nil, cmdutil.JSON, cmdutil.Reader(body)))
}
