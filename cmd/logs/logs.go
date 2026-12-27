package cmd

import (
	"fmt"
	"net/url"
	"os"
	"strings"
	"time"

	"github.com/c12s/cockpit/clients"
	"github.com/c12s/cockpit/constants"
	"github.com/c12s/cockpit/model"
	"github.com/c12s/cockpit/utils"
	"github.com/spf13/cobra"
)

// LogsCmd groups the commands that read container logs and lifecycle events
// back from the control plane. The cosmicdust agents on the nodes collect
// them; the commands go through the gateway's log routes, with the same token
// as the other commands.
var LogsCmd = &cobra.Command{
	Use:     "logs",
	Aliases: []string{"log"},
	Short:   "Read container logs and lifecycle events of nodes",
	Long: "List the nodes and the containers that sent logs, and read their log lines and lifecycle events " +
		"(start, exit, OOM, ...), oldest first.",
}

const (
	logsTimeout = 30 * time.Second
	// logsPageSize is the most the API returns in one answer.
	logsPageSize = 1000
	// logsTimeLayout prints times to the millisecond, in UTC.
	logsTimeLayout = "2006-01-02T15:04:05.000Z"
)

// logsPeriod holds the flags that bound a query in time; every command of the
// group has them.
type logsPeriod struct {
	since    time.Duration
	from, to string
}

func (p *logsPeriod) addFlags(cmd *cobra.Command) {
	cmd.Flags().DurationVar(&p.since, constants.SinceFlag, 0, constants.LogSinceDescription)
	cmd.Flags().StringVar(&p.from, constants.FromFlag, "", constants.LogFromDescription)
	cmd.Flags().StringVar(&p.to, constants.ToFlag, "", constants.LogToDescription)
}

// request turns the flags into the period of a request: nil when none is
// set, which asks for everything the index keeps.
func (p *logsPeriod) request(now time.Time) (*model.LogPeriod, error) {
	if p.since < 0 {
		return nil, fmt.Errorf("--%s must not be negative", constants.SinceFlag)
	}
	if p.since > 0 && p.from != "" {
		return nil, fmt.Errorf("--%s and --%s both set the start: use one", constants.SinceFlag, constants.FromFlag)
	}
	for flag, value := range map[string]string{constants.FromFlag: p.from, constants.ToFlag: p.to} {
		if value == "" {
			continue
		}
		if _, err := time.Parse(time.RFC3339, value); err != nil {
			return nil, fmt.Errorf("--%s: %q is not an RFC 3339 time such as 2026-01-31T10:00:00Z", flag, value)
		}
	}
	period := model.LogPeriod{From: p.from, To: p.to}
	if p.since > 0 {
		period.From = now.Add(-p.since).UTC().Format(time.RFC3339)
	}
	if period.From == "" && period.To == "" {
		return nil, nil
	}
	return &period, nil
}

// logsCall sends one request of the group. A route's {node} is filled from
// node; the other fields travel in the JSON body, also on GET, because the
// gateway reads nothing from the query string.
func logsCall(action, node string, body, response interface{}) error {
	token, err := utils.ReadTokenFromFile()
	if err != nil {
		return err
	}
	return utils.SendHTTPRequest(model.HTTPRequestConfig{
		URL:         strings.Replace(clients.BuildURL("core", "v1", action), "{node}", url.PathEscape(node), 1),
		Method:      "GET",
		Token:       token,
		RequestBody: body,
		Response:    response,
		Timeout:     logsTimeout,
	})
}

// logsNextPage is the size of the next page to ask for, given how many items
// are still wanted: limit 0 means all of them.
func logsNextPage(limit, have int) int {
	if limit <= 0 || limit-have > logsPageSize {
		return logsPageSize
	}
	return limit - have
}

// logsTime shortens an RFC 3339 time for a table; what does not parse is
// printed as it came.
func logsTime(value string) string {
	if value == "" {
		return "-"
	}
	t, err := time.Parse(time.RFC3339Nano, value)
	if err != nil {
		return value
	}
	return t.UTC().Format(logsTimeLayout)
}

// logsCount prints a 64-bit counter of an answer, which is a string and is
// left out when zero.
func logsCount(value string) string {
	if value == "" {
		return "0"
	}
	return value
}

func logsFail(what string, err error) {
	fmt.Printf("Error %s: %v\n", what, err)
	os.Exit(1)
}

func logsCheckOutput(output string) error {
	if output != "table" && output != "json" {
		return fmt.Errorf("--%s: %q is not table or json", constants.OutputFlag, output)
	}
	return nil
}
