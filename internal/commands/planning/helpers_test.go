package planning_test

import (
	"testing"

	"github.com/damione1/mealie-cli/internal/testutil"
)

// call describes one command run against one expected request.
type call struct {
	name   string
	args   []string
	method string
	path   string
	query  map[string][]string
	body   any
	reply  any
}

func runCalls(t *testing.T, cmd func() any, calls []call) {
	t.Helper()
	for _, c := range calls {
		t.Run(c.name, func(t *testing.T) {
			srv := testutil.Server(t)
			e := srv.Expect(c.method, c.path).ExactQuery()
			for k, v := range c.query {
				e.Query(k, v...)
			}
			if c.body != nil {
				e.JSONBody(c.body)
			}
			reply := c.reply
			if reply == nil {
				reply = `{"ok":1}`
			}
			e.Reply(200, reply)
			out, errOut, code := testutil.Run(t, cmd(), srv, c.args...)
			if code != 0 {
				t.Fatalf("exit %d: %s", code, errOut)
			}
			testutil.AssertJSON(t, out, reply)
		})
	}
}
