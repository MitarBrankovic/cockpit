package cmd

import (
	"encoding/json"
	"testing"
	"time"

	"github.com/c12s/cockpit/model"
)

func TestLogsPeriod(t *testing.T) {
	now := time.Date(2026, 1, 31, 10, 0, 0, 0, time.UTC)

	if p, err := (&logsPeriod{}).request(now); err != nil || p != nil {
		t.Errorf("no flags: %+v, %v; want no period", p, err)
	}
	p, err := (&logsPeriod{since: 15 * time.Minute}).request(now)
	if err != nil || p == nil || p.From != "2026-01-31T09:45:00Z" || p.To != "" {
		t.Errorf("--since 15m: %+v, %v", p, err)
	}
	p, err = (&logsPeriod{from: "2026-01-31T08:00:00+01:00", to: "2026-01-31T09:00:00Z"}).request(now)
	if err != nil || p == nil || p.From != "2026-01-31T08:00:00+01:00" || p.To != "2026-01-31T09:00:00Z" {
		t.Errorf("--from and --to: %+v, %v", p, err)
	}
	p, err = (&logsPeriod{since: time.Hour, to: "2026-01-31T09:30:00Z"}).request(now)
	if err != nil || p == nil || p.From != "2026-01-31T09:00:00Z" || p.To != "2026-01-31T09:30:00Z" {
		t.Errorf("--since with --to: %+v, %v", p, err)
	}
	for name, bad := range map[string]logsPeriod{
		"--since with --from": {since: time.Hour, from: "2026-01-31T08:00:00Z"},
		"a date without time": {from: "2026-01-31"},
		"a word":              {to: "yesterday"},
		"a negative --since":  {since: -time.Minute},
	} {
		if _, err := bad.request(now); err == nil {
			t.Errorf("%s must be refused", name)
		}
	}
}

func TestLogsNextPage(t *testing.T) {
	for _, c := range []struct{ limit, have, want int }{
		{0, 0, logsPageSize},    // everything: full pages
		{0, 5000, logsPageSize}, // still everything
		{100, 0, 100},
		{2500, 0, logsPageSize},
		{2500, 2000, 500},
		{2500, 2499, 1},
	} {
		if got := logsNextPage(c.limit, c.have); got != c.want {
			t.Errorf("logsNextPage(%d, %d) = %d, want %d", c.limit, c.have, got, c.want)
		}
	}
}

// The gateway's parser takes the proto field names, and an empty filter must
// not be sent as one.
func TestLogsRequestBody(t *testing.T) {
	body, err := json.Marshal(model.LogLinesRequest{
		Period:    &model.LogPeriod{From: "2026-01-31T09:45:00Z"},
		Container: "star_1",
		PageSize:  100,
		PageToken: "abc",
	})
	if err != nil {
		t.Fatal(err)
	}
	want := `{"period":{"from":"2026-01-31T09:45:00Z"},"container":"star_1","page_size":100,"page_token":"abc"}`
	if string(body) != want {
		t.Errorf("request body\n got %s\nwant %s", body, want)
	}
	if body, _ := json.Marshal(model.LogNodesRequest{}); string(body) != "{}" {
		t.Errorf("an empty request is %s, want {}", body)
	}
}

func TestLogsAnswer(t *testing.T) {
	// As the gateway returns it: camelCase, counters as strings, exitCode
	// only when the event carries one.
	var events model.LogEventsResponse
	answer := `{"events":[{"time":"2026-01-31T09:45:00.123456789Z","name":"star_1","runtime":"docker","action":"die",` +
		`"kind":"exit","state":"exited","exitCode":137,"oomKilled":true},{"time":"2026-01-31T09:45:01Z","name":"star_1",` +
		`"runtime":"docker","action":"reconcile/start","kind":"start","state":"running","inferred":true}],"nextPageToken":"t"}`
	if err := json.Unmarshal([]byte(answer), &events); err != nil {
		t.Fatal(err)
	}
	if len(events.Events) != 2 || events.NextPageToken != "t" {
		t.Fatalf("decoded %+v", events)
	}
	if got := logsExitCode(events.Events[0]); got != "137" {
		t.Errorf("exit code %q, want 137", got)
	}
	if got := logsExitCode(events.Events[1]); got != "-" {
		t.Errorf("an event without an exit code prints %q, want -", got)
	}
	if got := logsEventNote(events.Events[0]); got != "docker die, killed for memory" {
		t.Errorf("note %q", got)
	}
	if got := logsEventNote(events.Events[1]); got != "docker reconcile/start, inferred" {
		t.Errorf("note %q", got)
	}
	if got := logsTime(events.Events[0].Time); got != "2026-01-31T09:45:00.123Z" {
		t.Errorf("time %q", got)
	}
	if got := logsLine(model.LogLine{Time: "2026-01-31T09:45:00Z", Name: "star_1", Stream: "stderr", Line: "x", Truncated: true}); got != "2026-01-31T09:45:00.000Z  star_1  stderr  x [truncated]" {
		t.Errorf("line %q", got)
	}
}
