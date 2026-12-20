package recipesocial

import (
	"io"
	"net/http"

	"github.com/damione1/mealie-cli/internal/cmdutil"
	"github.com/damione1/mealie-cli/internal/mealie"
)

const (
	opCommentList       = "get_all_api_comments_get"
	opRecipeCommentList = "get_recipe_comments_api_recipes__slug__comments_get"
)

// CommentListCmd is "mealie recipe comment list [--recipe SLUG]".
type CommentListCmd struct {
	cmdutil.PageFlags
	Recipe string `name:"recipe" placeholder:"SLUG" help:"Only the comments of this recipe (not paginated)."`
}

func (c *CommentListCmd) OperationIDs() []string { return []string{opCommentList, opRecipeCommentList} }

func (c *CommentListCmd) Columns() cmdutil.Columns {
	return cmdutil.Columns{"id", "recipeId", "user.username", "text"}
}

func (c *CommentListCmd) Run(env *cmdutil.Env) error {
	if err := env.RequireAuth(); err != nil {
		return err
	}
	if c.Recipe != "" {
		env.SetOperation(opRecipeCommentList)
		if c.All {
			return cmdutil.Usagef("--all cannot be combined with --recipe")
		}
		p := &mealie.GetRecipeCommentsApiRecipesSlugCommentsGetParams{}
		if err := c.Fill(p); err != nil {
			return err
		}
		return env.Print(env.Client().GetRecipeCommentsApiRecipesSlugCommentsGet(env.Ctx, c.Recipe, p))
	}
	env.SetOperation(opCommentList)
	p := &mealie.GetAllApiCommentsGetParams{}
	if err := c.Fill(p); err != nil {
		return err
	}
	return env.PrintPages(&c.PageFlags, func(edit mealie.RequestEditorFn) (*http.Response, error) {
		return env.Client().GetAllApiCommentsGet(env.Ctx, p, edit)
	})
}

// CommentGetCmd is "mealie recipe comment get".
type CommentGetCmd struct {
	ID string `arg:"" name:"id" help:"Comment id."`
}

func (c *CommentGetCmd) OperationIDs() []string {
	return []string{"get_one_api_comments__item_id__get"}
}

func (c *CommentGetCmd) Run(env *cmdutil.Env) error {
	if err := env.RequireAuth(); err != nil {
		return err
	}
	return env.Print(env.Client().GetOneApiCommentsItemIdGet(env.Ctx, c.ID, nil))
}

// CommentCreateCmd is "mealie recipe comment create".
type CommentCreateCmd struct {
	cmdutil.DataFlags
	RecipeID *string `name:"recipe-id" placeholder:"ID" help:"Recipe id (recipeId)."`
	Text     *string `name:"text" help:"Comment text."`
}

func (c *CommentCreateCmd) OperationIDs() []string { return []string{"create_one_api_comments_post"} }

func (c *CommentCreateCmd) Run(env *cmdutil.Env) error {
	if err := env.RequireAuth(); err != nil {
		return err
	}
	body, err := c.Body(env, cmdutil.Fields{"recipeId": c.RecipeID, "text": c.Text})
	if err != nil {
		return err
	}
	return env.Print(env.Client().CreateOneApiCommentsPostWithBody(env.Ctx, nil, cmdutil.JSON, cmdutil.Reader(body)))
}

// CommentUpdateCmd is "mealie recipe comment update".
type CommentUpdateCmd struct {
	ID string `arg:"" name:"id" help:"Comment id."`
	cmdutil.UpdateFlags
	Text *string `name:"text" help:"New comment text."`
}

func (c *CommentUpdateCmd) OperationIDs() []string {
	return []string{"update_one_api_comments__item_id__put"}
}

func (c *CommentUpdateCmd) Run(env *cmdutil.Env) error {
	if err := env.RequireAuth(); err != nil {
		return err
	}
	cl := env.Client()
	return env.Update(&c.UpdateFlags, cmdutil.Fields{"id": &c.ID, "text": c.Text},
		func() (*http.Response, error) { return cl.GetOneApiCommentsItemIdGet(env.Ctx, c.ID, nil) },
		func(body io.Reader) (*http.Response, error) {
			return cl.UpdateOneApiCommentsItemIdPutWithBody(env.Ctx, c.ID, nil, cmdutil.JSON, body)
		})
}

// CommentDeleteCmd is "mealie recipe comment delete".
type CommentDeleteCmd struct {
	ID string `arg:"" name:"id" help:"Comment id."`
}

func (c *CommentDeleteCmd) OperationIDs() []string {
	return []string{"delete_one_api_comments__item_id__delete"}
}

func (c *CommentDeleteCmd) Run(env *cmdutil.Env) error {
	if err := env.RequireAuth(); err != nil {
		return err
	}
	return env.Print(env.Client().DeleteOneApiCommentsItemIdDelete(env.Ctx, c.ID, nil))
}
