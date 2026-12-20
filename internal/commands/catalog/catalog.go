// Package catalog implements the food, unit, label, tag, category and tool command groups. The six resources
// share generic leaf commands parameterized by a kind type that holds the resource's field flags and points at
// its operations.
package catalog

import (
	"io"
	"net/http"

	"github.com/damione1/mealie-cli/internal/cmdutil"
)

// resource describes the operations of one catalog resource. Unused operations stay empty.
type resource struct {
	columns cmdutil.Columns

	listID, getID, createID, updateID, deleteID, emptyID, mergeID, slugID, seedID string

	// mergeFrom and mergeTo are the body keys of the merge request.
	mergeFrom, mergeTo string

	list   func(env *cmdutil.Env, search *string, p *cmdutil.PageFlags) (cmdutil.Fetch, error)
	get    func(env *cmdutil.Env, id string) (*http.Response, error)
	create func(env *cmdutil.Env, body io.Reader) (*http.Response, error)
	update func(env *cmdutil.Env, id string, body io.Reader) (*http.Response, error)
	delete func(env *cmdutil.Env, id string) (*http.Response, error)
	empty  func(env *cmdutil.Env) (*http.Response, error)
	merge  func(env *cmdutil.Env, body io.Reader) (*http.Response, error)
	slug   func(env *cmdutil.Env, slug string) (*http.Response, error)
	seed   func(env *cmdutil.Env, body io.Reader) (*http.Response, error)
}

// kind is implemented by the per resource field flag structs (food, unit, ...).
type kind interface {
	res() *resource
	fields() cmdutil.Fields
}

func spec[K kind]() *resource {
	var k K
	return k.res()
}

func ids(id string) []string { return []string{id} }

// ListCmd lists a resource page by page.
type ListCmd[K kind] struct {
	Search *string `name:"search" placeholder:"TEXT" help:"Search by name."`
	cmdutil.PageFlags
}

func (c *ListCmd[K]) OperationIDs() []string   { return ids(spec[K]().listID) }
func (c *ListCmd[K]) Columns() cmdutil.Columns { return spec[K]().columns }

func (c *ListCmd[K]) Run(env *cmdutil.Env) error {
	if err := env.RequireAuth(); err != nil {
		return err
	}
	fetch, err := spec[K]().list(env, c.Search, &c.PageFlags)
	if err != nil {
		return err
	}
	return env.PrintPages(&c.PageFlags, fetch)
}

// GetCmd gets one item by id.
type GetCmd[K kind] struct {
	ID string `arg:"" name:"id" help:"Item id."`
}

func (c *GetCmd[K]) OperationIDs() []string   { return ids(spec[K]().getID) }
func (c *GetCmd[K]) Columns() cmdutil.Columns { return spec[K]().columns }

func (c *GetCmd[K]) Run(env *cmdutil.Env) error {
	if err := env.RequireAuth(); err != nil {
		return err
	}
	return env.Print(spec[K]().get(env, c.ID))
}

// GetBySlugCmd gets one organizer by slug.
type GetBySlugCmd[K kind] struct {
	Slug string `arg:"" name:"slug" help:"Item slug."`
}

func (c *GetBySlugCmd[K]) OperationIDs() []string   { return ids(spec[K]().slugID) }
func (c *GetBySlugCmd[K]) Columns() cmdutil.Columns { return spec[K]().columns }

func (c *GetBySlugCmd[K]) Run(env *cmdutil.Env) error {
	if err := env.RequireAuth(); err != nil {
		return err
	}
	return env.Print(spec[K]().slug(env, c.Slug))
}

// CreateCmd creates an item from --data and the resource's field flags.
type CreateCmd[K kind] struct {
	Fields K `embed:""`
	cmdutil.DataFlags
}

func (c *CreateCmd[K]) OperationIDs() []string { return ids(spec[K]().createID) }

func (c *CreateCmd[K]) Run(env *cmdutil.Env) error {
	if err := env.RequireAuth(); err != nil {
		return err
	}
	body, err := c.Body(env, c.Fields.fields())
	if err != nil {
		return err
	}
	return env.Print(spec[K]().create(env, cmdutil.Reader(body)))
}

// UpdateCmd reads the item, merges --data and the field flags into it and writes it back.
type UpdateCmd[K kind] struct {
	ID     string `arg:"" name:"id" help:"Item id."`
	Fields K      `embed:""`
	cmdutil.UpdateFlags
}

func (c *UpdateCmd[K]) OperationIDs() []string { return ids(spec[K]().updateID) }

func (c *UpdateCmd[K]) Run(env *cmdutil.Env) error {
	if err := env.RequireAuth(); err != nil {
		return err
	}
	r := spec[K]()
	return env.Update(&c.UpdateFlags, c.Fields.fields(),
		func() (*http.Response, error) { return r.get(env, c.ID) },
		func(body io.Reader) (*http.Response, error) { return r.update(env, c.ID, body) })
}

// DeleteCmd deletes one item by id.
type DeleteCmd[K kind] struct {
	ID string `arg:"" name:"id" help:"Item id."`
}

func (c *DeleteCmd[K]) OperationIDs() []string { return ids(spec[K]().deleteID) }

func (c *DeleteCmd[K]) Run(env *cmdutil.Env) error {
	if err := env.RequireAuth(); err != nil {
		return err
	}
	return env.Print(spec[K]().delete(env, c.ID))
}

// EmptyCmd lists the items no recipe uses.
type EmptyCmd[K kind] struct{}

func (c *EmptyCmd[K]) OperationIDs() []string   { return ids(spec[K]().emptyID) }
func (c *EmptyCmd[K]) Columns() cmdutil.Columns { return spec[K]().columns }

func (c *EmptyCmd[K]) Run(env *cmdutil.Env) error {
	if err := env.RequireAuth(); err != nil {
		return err
	}
	return env.Print(spec[K]().empty(env))
}

// MergeCmd merges one item into another: references move to --to and --from is deleted.
type MergeCmd[K kind] struct {
	From *string `name:"from" placeholder:"ID" help:"Id of the item to merge and remove."`
	To   *string `name:"to" placeholder:"ID" help:"Id of the item to keep."`
	cmdutil.DataFlags
}

func (c *MergeCmd[K]) OperationIDs() []string { return ids(spec[K]().mergeID) }

func (c *MergeCmd[K]) Run(env *cmdutil.Env) error {
	if err := env.RequireAuth(); err != nil {
		return err
	}
	r := spec[K]()
	body, err := c.Body(env, cmdutil.Fields{r.mergeFrom: c.From, r.mergeTo: c.To})
	if err != nil {
		return err
	}
	return env.Print(r.merge(env, cmdutil.Reader(body)))
}

// SeedCmd adds the built in items for a locale to the group.
type SeedCmd[K kind] struct {
	Locale *string `name:"locale" placeholder:"LOCALE" help:"Locale of the seed data, for example en-US."`
	cmdutil.DataFlags
}

func (c *SeedCmd[K]) OperationIDs() []string { return ids(spec[K]().seedID) }

func (c *SeedCmd[K]) Run(env *cmdutil.Env) error {
	if err := env.RequireAuth(); err != nil {
		return err
	}
	body, err := c.Body(env, cmdutil.Fields{"locale": c.Locale})
	if err != nil {
		return err
	}
	return env.Print(spec[K]().seed(env, cmdutil.Reader(body)))
}
