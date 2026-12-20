package catalog

import "github.com/damione1/mealie-cli/internal/cmdutil"

// FoodCmd is the "mealie food" command group.
type FoodCmd struct {
	List   ListCmd[food]   `cmd:"" help:"List foods."`
	Get    GetCmd[food]    `cmd:"" help:"Get a food by id."`
	Create CreateCmd[food] `cmd:"" help:"Create a food."`
	Update UpdateCmd[food] `cmd:"" help:"Update a food (read, merge, write; --replace sends the body as given)."`
	Delete DeleteCmd[food] `cmd:"" help:"Delete a food."`
	Empty  EmptyCmd[food]  `cmd:"" help:"List foods used by no recipe."`
	Merge  MergeCmd[food]  `cmd:"" help:"Merge a food into another (--from is removed)."`
	Seed   SeedCmd[food]   `cmd:"" help:"Add the built in foods of a locale."`
}

// UnitCmd is the "mealie unit" command group.
type UnitCmd struct {
	List   ListCmd[unit]   `cmd:"" help:"List units."`
	Get    GetCmd[unit]    `cmd:"" help:"Get a unit by id."`
	Create CreateCmd[unit] `cmd:"" help:"Create a unit."`
	Update UpdateCmd[unit] `cmd:"" help:"Update a unit (read, merge, write; --replace sends the body as given)."`
	Delete DeleteCmd[unit] `cmd:"" help:"Delete a unit."`
	Merge  MergeCmd[unit]  `cmd:"" help:"Merge a unit into another (--from is removed)."`
	Seed   SeedCmd[unit]   `cmd:"" help:"Add the built in units of a locale."`
}

// LabelCmd is the "mealie label" command group.
type LabelCmd struct {
	List   ListCmd[label]   `cmd:"" help:"List labels."`
	Get    GetCmd[label]    `cmd:"" help:"Get a label by id."`
	Create CreateCmd[label] `cmd:"" help:"Create a label."`
	Update UpdateCmd[label] `cmd:"" help:"Update a label (read, merge, write; --replace sends the body as given)."`
	Delete DeleteCmd[label] `cmd:"" help:"Delete a label."`
	Empty  EmptyCmd[label]  `cmd:"" help:"List labels used by no food."`
	Merge  MergeCmd[label]  `cmd:"" help:"Merge a label into another (--from is removed)."`
}

// TagCmd is the "mealie tag" command group.
type TagCmd struct {
	List      ListCmd[tag]      `cmd:"" help:"List tags."`
	Get       GetCmd[tag]       `cmd:"" help:"Get a tag by id."`
	GetBySlug GetBySlugCmd[tag] `cmd:"" name:"get-by-slug" help:"Get a tag by slug."`
	Create    CreateCmd[tag]    `cmd:"" help:"Create a tag."`
	Update    UpdateCmd[tag]    `cmd:"" help:"Update a tag (read, merge, write; --replace sends the body as given)."`
	Delete    DeleteCmd[tag]    `cmd:"" help:"Delete a tag."`
	Empty     EmptyCmd[tag]     `cmd:"" help:"List tags used by no recipe."`
	Merge     MergeCmd[tag]     `cmd:"" help:"Merge a tag into another (--from is removed)."`
}

// CategoryCmd is the "mealie category" command group.
type CategoryCmd struct {
	List      ListCmd[category]      `cmd:"" help:"List categories."`
	Get       GetCmd[category]       `cmd:"" help:"Get a category by id."`
	GetBySlug GetBySlugCmd[category] `cmd:"" name:"get-by-slug" help:"Get a category by slug."`
	Create    CreateCmd[category]    `cmd:"" help:"Create a category."`
	Update    UpdateCmd[category]    `cmd:"" help:"Update a category (read, merge, write; --replace sends the body as given)."`
	Delete    DeleteCmd[category]    `cmd:"" help:"Delete a category."`
	Empty     EmptyCmd[category]     `cmd:"" help:"List categories used by no recipe."`
	Merge     MergeCmd[category]     `cmd:"" help:"Merge a category into another (--from is removed)."`
}

// ToolCmd is the "mealie tool" command group.
type ToolCmd struct {
	List      ListCmd[tool]      `cmd:"" help:"List tools."`
	Get       GetCmd[tool]       `cmd:"" help:"Get a tool by id."`
	GetBySlug GetBySlugCmd[tool] `cmd:"" name:"get-by-slug" help:"Get a tool by slug."`
	Create    CreateCmd[tool]    `cmd:"" help:"Create a tool."`
	Update    UpdateCmd[tool]    `cmd:"" help:"Update a tool (read, merge, write; --replace sends the body as given)."`
	Delete    DeleteCmd[tool]    `cmd:"" help:"Delete a tool."`
	Empty     EmptyCmd[tool]     `cmd:"" help:"List tools used by no recipe."`
	Merge     MergeCmd[tool]     `cmd:"" help:"Merge a tool into another (--from is removed)."`
}

type food struct {
	Name        *string `name:"name" help:"Food name."`
	PluralName  *string `name:"plural-name" help:"Plural name."`
	Description *string `name:"description" help:"Description."`
	LabelID     *string `name:"label-id" placeholder:"ID" help:"Shopping list label id."`
}

func (food) res() *resource { return &foods }

func (f food) fields() cmdutil.Fields {
	return cmdutil.Fields{"name": f.Name, "pluralName": f.PluralName, "description": f.Description, "labelId": f.LabelID}
}

type unit struct {
	Name               *string `name:"name" help:"Unit name."`
	PluralName         *string `name:"plural-name" help:"Plural name."`
	Description        *string `name:"description" help:"Description."`
	Abbreviation       *string `name:"abbreviation" help:"Abbreviation."`
	PluralAbbreviation *string `name:"plural-abbreviation" help:"Plural abbreviation."`
	UseAbbreviation    *bool   `name:"use-abbreviation" negatable:"" help:"Show the abbreviation in recipes."`
	Fraction           *bool   `name:"fraction" negatable:"" help:"Display quantities as fractions."`
}

func (unit) res() *resource { return &units }

func (u unit) fields() cmdutil.Fields {
	return cmdutil.Fields{
		"name": u.Name, "pluralName": u.PluralName, "description": u.Description, "abbreviation": u.Abbreviation,
		"pluralAbbreviation": u.PluralAbbreviation, "useAbbreviation": u.UseAbbreviation, "fraction": u.Fraction,
	}
}

type label struct {
	Name  *string `name:"name" help:"Label name."`
	Color *string `name:"color" placeholder:"#RRGGBB" help:"Label color."`
}

func (label) res() *resource { return &labels }

func (l label) fields() cmdutil.Fields { return cmdutil.Fields{"name": l.Name, "color": l.Color} }

type tag struct {
	Name *string `name:"name" help:"Tag name."`
}

func (tag) res() *resource { return &tags }

func (t tag) fields() cmdutil.Fields { return cmdutil.Fields{"name": t.Name} }

type category struct {
	Name *string `name:"name" help:"Category name."`
}

func (category) res() *resource { return &categories }

func (c category) fields() cmdutil.Fields { return cmdutil.Fields{"name": c.Name} }

type tool struct {
	Name *string `name:"name" help:"Tool name."`
}

func (tool) res() *resource { return &tools }

func (t tool) fields() cmdutil.Fields { return cmdutil.Fields{"name": t.Name} }
