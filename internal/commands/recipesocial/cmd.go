// Package recipesocial implements recipe comments, timeline events and share tokens, mounted under "mealie recipe".
package recipesocial

// CommentCmd is the "mealie recipe comment" command group.
type CommentCmd struct {
	List   CommentListCmd   `cmd:"" help:"List comments, or the comments of one recipe with --recipe."`
	Get    CommentGetCmd    `cmd:"" help:"Show one comment."`
	Create CommentCreateCmd `cmd:"" help:"Add a comment to a recipe."`
	Update CommentUpdateCmd `cmd:"" help:"Edit a comment (read, merge, write)."`
	Delete CommentDeleteCmd `cmd:"" help:"Delete a comment."`
}

// TimelineCmd is the "mealie recipe timeline" command group.
type TimelineCmd struct {
	List   TimelineListCmd   `cmd:"" help:"List timeline events (filter with --query-filter, for example recipe_id=\"...\")."`
	Get    TimelineGetCmd    `cmd:"" help:"Show one timeline event."`
	Create TimelineCreateCmd `cmd:"" help:"Add a timeline event to a recipe."`
	Update TimelineUpdateCmd `cmd:"" help:"Edit a timeline event (read, merge, write)."`
	Delete TimelineDeleteCmd `cmd:"" help:"Delete a timeline event."`
	Image  TimelineImageCmd  `cmd:"" help:"Upload the image of a timeline event."`
}

// ShareCmd is the "mealie recipe share" command group.
type ShareCmd struct {
	List   ShareListCmd   `cmd:"" help:"List share tokens."`
	Get    ShareGetCmd    `cmd:"" help:"Show one share token."`
	Create ShareCreateCmd `cmd:"" help:"Create a share token for a recipe."`
	Delete ShareDeleteCmd `cmd:"" help:"Delete a share token."`
	View   ShareViewCmd   `cmd:"" help:"Show the recipe behind a share token (public)."`
	Zip    ShareZipCmd    `cmd:"" help:"Download the recipe behind a share token as a zip (public)."`
}
