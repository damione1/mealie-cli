package recipesocial

import (
	"io"
	"net/http"
	"path/filepath"
	"strings"

	"github.com/damione1/mealie-cli/internal/cmdutil"
	"github.com/damione1/mealie-cli/internal/mealie"
)

// TimelineListCmd is "mealie recipe timeline list".
type TimelineListCmd struct {
	cmdutil.PageFlags
}

func (c *TimelineListCmd) OperationIDs() []string {
	return []string{"get_all_api_recipes_timeline_events_get"}
}

func (c *TimelineListCmd) Columns() cmdutil.Columns {
	return cmdutil.Columns{"id", "recipeId", "eventType", "timestamp", "subject"}
}

func (c *TimelineListCmd) Run(env *cmdutil.Env) error {
	if err := env.RequireAuth(); err != nil {
		return err
	}
	p := &mealie.GetAllApiRecipesTimelineEventsGetParams{}
	if err := c.Fill(p); err != nil {
		return err
	}
	return env.PrintPages(&c.PageFlags, func(edit mealie.RequestEditorFn) (*http.Response, error) {
		return env.Client().GetAllApiRecipesTimelineEventsGet(env.Ctx, p, edit)
	})
}

// TimelineGetCmd is "mealie recipe timeline get".
type TimelineGetCmd struct {
	ID string `arg:"" name:"id" help:"Timeline event id."`
}

func (c *TimelineGetCmd) OperationIDs() []string {
	return []string{"get_one_api_recipes_timeline_events__item_id__get"}
}

func (c *TimelineGetCmd) Run(env *cmdutil.Env) error {
	if err := env.RequireAuth(); err != nil {
		return err
	}
	return env.Print(env.Client().GetOneApiRecipesTimelineEventsItemIdGet(env.Ctx, c.ID, nil))
}

// TimelineCreateCmd is "mealie recipe timeline create".
type TimelineCreateCmd struct {
	cmdutil.DataFlags
	RecipeID  *string `name:"recipe-id" placeholder:"ID" help:"Recipe id (recipeId)."`
	Subject   *string `name:"subject" help:"Event subject."`
	EventType *string `name:"event-type" placeholder:"system|info|comment" help:"Event type (eventType): system, info or comment."`
	Message   *string `name:"message" help:"Event message (eventMessage)."`
	Timestamp *string `name:"timestamp" placeholder:"RFC3339" help:"Event time, defaults to now on the server."`
	UserID    *string `name:"user-id" placeholder:"ID" help:"User the event belongs to (userId)."`
}

func (c *TimelineCreateCmd) OperationIDs() []string {
	return []string{"create_one_api_recipes_timeline_events_post"}
}

func (c *TimelineCreateCmd) Run(env *cmdutil.Env) error {
	if err := env.RequireAuth(); err != nil {
		return err
	}
	body, err := c.Body(env, cmdutil.Fields{
		"recipeId": c.RecipeID, "subject": c.Subject, "eventType": c.EventType,
		"eventMessage": c.Message, "timestamp": c.Timestamp, "userId": c.UserID,
	})
	if err != nil {
		return err
	}
	return env.Print(env.Client().CreateOneApiRecipesTimelineEventsPostWithBody(env.Ctx, nil, cmdutil.JSON, cmdutil.Reader(body)))
}

// TimelineUpdateCmd is "mealie recipe timeline update".
type TimelineUpdateCmd struct {
	ID string `arg:"" name:"id" help:"Timeline event id."`
	cmdutil.UpdateFlags
	Subject *string `name:"subject" help:"New subject."`
	Message *string `name:"message" help:"New message (eventMessage)."`
}

func (c *TimelineUpdateCmd) OperationIDs() []string {
	return []string{"update_one_api_recipes_timeline_events__item_id__put"}
}

func (c *TimelineUpdateCmd) Run(env *cmdutil.Env) error {
	if err := env.RequireAuth(); err != nil {
		return err
	}
	cl := env.Client()
	return env.Update(&c.UpdateFlags, cmdutil.Fields{"subject": c.Subject, "eventMessage": c.Message},
		func() (*http.Response, error) { return cl.GetOneApiRecipesTimelineEventsItemIdGet(env.Ctx, c.ID, nil) },
		func(body io.Reader) (*http.Response, error) {
			return cl.UpdateOneApiRecipesTimelineEventsItemIdPutWithBody(env.Ctx, c.ID, nil, cmdutil.JSON, body)
		})
}

// TimelineDeleteCmd is "mealie recipe timeline delete".
type TimelineDeleteCmd struct {
	ID string `arg:"" name:"id" help:"Timeline event id."`
}

func (c *TimelineDeleteCmd) OperationIDs() []string {
	return []string{"delete_one_api_recipes_timeline_events__item_id__delete"}
}

func (c *TimelineDeleteCmd) Run(env *cmdutil.Env) error {
	if err := env.RequireAuth(); err != nil {
		return err
	}
	return env.Print(env.Client().DeleteOneApiRecipesTimelineEventsItemIdDelete(env.Ctx, c.ID, nil))
}

// TimelineImageCmd is "mealie recipe timeline image".
type TimelineImageCmd struct {
	ID        string `arg:"" name:"id" help:"Timeline event id."`
	Path      string `arg:"" name:"file" type:"existingfile" help:"Image file to upload."`
	Extension string `name:"extension" placeholder:"EXT" help:"Image extension, defaults to the file extension."`
}

func (c *TimelineImageCmd) OperationIDs() []string {
	return []string{"update_event_image_api_recipes_timeline_events__item_id__image_put"}
}

func (c *TimelineImageCmd) Run(env *cmdutil.Env) error {
	if err := env.RequireAuth(); err != nil {
		return err
	}
	ext := c.Extension
	if ext == "" {
		ext = strings.TrimPrefix(filepath.Ext(c.Path), ".")
	}
	if ext == "" {
		return cmdutil.Usagef("cannot tell the image extension of %s, pass --extension", c.Path)
	}
	ct, body, err := cmdutil.Multipart(cmdutil.FilePart("image", c.Path), cmdutil.FieldPart("extension", ext))
	if err != nil {
		return err
	}
	return env.Print(env.Client().UpdateEventImageApiRecipesTimelineEventsItemIdImagePutWithBody(env.Ctx, c.ID, nil, ct, body))
}
