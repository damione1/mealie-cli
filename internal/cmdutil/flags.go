package cmdutil

// OutFlags adds --out to commands that may return a file. Embed it anonymously so Print finds it.
type OutFlags struct {
	Out string `name:"out" placeholder:"FILE" help:"Write the response body to FILE, or - for stdout."`
}

// OutPath returns the --out value.
func (o *OutFlags) OutPath() string { return o.Out }

// YesFlag adds --yes to destructive commands. Call Confirm before sending the request.
type YesFlag struct {
	Yes bool `name:"yes" help:"Confirm this destructive operation."`
}

// Confirm returns a usage error unless --yes was given.
func (y *YesFlag) Confirm(action string) error {
	if !y.Yes {
		return Usagef("%s is destructive, pass --yes to confirm", action)
	}
	return nil
}
