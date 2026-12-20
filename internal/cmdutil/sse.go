package cmdutil

import (
	"bufio"
	"encoding/json"
	"io"
	"net/http"
	"strings"
)

// SSEEvent is one printed line of StreamSSE.
type SSEEvent struct {
	Event string `json:"event"`
	Data  any    `json:"data"`
}

// StreamSSE prints a text/event-stream response as NDJSON, one {"event", "data"} object per event, data parsed as
// JSON when possible. An event named "error" makes the command fail with a server error after it is printed.
func (e *Env) StreamSSE(resp *http.Response, err error) error {
	if err != nil {
		return AsError(err)
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		body, _ := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
		return HTTPError(resp.StatusCode, body)
	}
	enc := json.NewEncoder(e.Stdout)
	var failed *Error
	var event string
	var data []string
	flush := func() error {
		if event == "" && len(data) == 0 {
			return nil
		}
		ev := SSEEvent{Event: event}
		if ev.Event == "" {
			ev.Event = "message"
		}
		joined := strings.Join(data, "\n")
		var parsed any
		if json.Unmarshal([]byte(joined), &parsed) == nil {
			ev.Data = parsed
		} else {
			ev.Data = joined
		}
		if ev.Event == "error" && failed == nil {
			failed = &Error{Kind: KindServer, Message: "the server reported an error event", Detail: ev.Data}
		}
		event, data = "", nil
		return enc.Encode(ev)
	}
	sc := bufio.NewScanner(resp.Body)
	sc.Buffer(make([]byte, 64*1024), 16*1024*1024)
	for sc.Scan() {
		line := strings.TrimSuffix(sc.Text(), "\r")
		switch {
		case line == "":
			if err := flush(); err != nil {
				return err
			}
		case strings.HasPrefix(line, ":"):
		case strings.HasPrefix(line, "event:"):
			event = strings.TrimSpace(strings.TrimPrefix(line, "event:"))
		case strings.HasPrefix(line, "data:"):
			data = append(data, strings.TrimPrefix(strings.TrimPrefix(line, "data:"), " "))
		}
	}
	if err := sc.Err(); err != nil {
		return &Error{Kind: KindNetwork, Message: "reading event stream: " + err.Error()}
	}
	if err := flush(); err != nil {
		return err
	}
	if failed != nil {
		return failed
	}
	return nil
}
