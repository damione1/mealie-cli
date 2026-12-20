package cmdutil

// Operation is implemented by every API backed leaf command. Variant commands return several ids and call
// Env.SetOperation with the one they run.
type Operation interface {
	OperationIDs() []string
}

// Local is implemented by leaf commands that do not call the API (setup, config).
type Local interface {
	Local()
}

// Tabular is implemented by commands that support --output table.
type Tabular interface {
	Columns() Columns
}

// Columns lists the fields shown by --output table. Dotted paths reach into nested objects.
type Columns []string

// outputter is implemented by commands that embed OutFlags.
type outputter interface {
	OutPath() string
}
