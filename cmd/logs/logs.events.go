package cmd

import (
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/c12s/cockpit/constants"
	"github.com/c12s/cockpit/model"
	"github.com/c12s/cockpit/utils"
	"github.com/spf13/cobra"
)

var (
	logsEventsNode   string
	logsEventsReq    model.LogEventsRequest
	logsEventsPeriod logsPeriod
	logsEventsLimit  int
	logsEventsOutput string
)

// LogsEventsCmd reads the lifecycle events of a node's containers: what was
// created, started, exited (with the exit code), was killed for memory,
// restarted or removed, oldest first.
var LogsEventsCmd = &cobra.Command{
	Use:   "events",
	Short: "Read lifecycle events of a node's containers, oldest first",
	PreRunE: func(cmd *cobra.Command, args []string) error {
		if err := utils.ValidateRequiredFlags(cmd, []string{constants.NodeIdFlag}); err != nil {
			return err
		}
		return logsCheckOutput(logsEventsOutput)
	},
	Run: executeLogsEvents,
}

func executeLogsEvents(cmd *cobra.Command, args []string) {
	period, err := logsEventsPeriod.request(time.Now())
	if err != nil {
		logsFail("reading the period", err)
	}
	req := logsEventsReq
	req.Period = period

	var all []model.LogEvent
	for {
		req.PageSize = logsNextPage(logsEventsLimit, len(all))
		var resp model.LogEventsResponse
		if err := logsCall("GetEvents", logsEventsNode, req, &resp); err != nil {
			logsFail("reading events", err)
		}
		all = append(all, resp.Events...)
		if resp.NextPageToken == "" || len(resp.Events) == 0 || (logsEventsLimit > 0 && len(all) >= logsEventsLimit) {
			break
		}
		req.PageToken = resp.NextPageToken
	}
	if logsEventsOutput == "json" {
		out, _ := json.MarshalIndent(model.LogEventsResponse{Events: all}, "", "  ")
		fmt.Println(string(out))
		return
	}
	name := len("CONTAINER")
	for _, e := range all {
		name = max(name, len(e.Name))
	}
	fmt.Printf("%-24s  %-*s  %-8s  %-10s  %-4s  %s\n", "TIME", name, "CONTAINER", "KIND", "STATE", "EXIT", "NOTE")
	for _, e := range all {
		fmt.Printf("%-24s  %-*s  %-8s  %-10s  %-4s  %s\n", logsTime(e.Time), name, e.Name, e.Kind, e.State,
			logsExitCode(e), logsEventNote(e))
	}
}

func logsExitCode(e model.LogEvent) string {
	if e.ExitCode == nil {
		return "-"
	}
	return strconv.Itoa(*e.ExitCode)
}

// logsEventNote says what the columns do not: the runtime's own name of the
// event, a kill for memory, and that the agent concluded the event from a
// listing instead of seeing it happen.
func logsEventNote(e model.LogEvent) string {
	notes := []string{e.Runtime + " " + e.Action}
	if e.OomKilled {
		notes = append(notes, "killed for memory")
	}
	if e.Inferred {
		notes = append(notes, "inferred")
	}
	return strings.Join(notes, ", ")
}

func init() {
	LogsEventsCmd.Flags().StringVar(&logsEventsNode, constants.NodeIdFlag, "", constants.LogNodeDescription)
	LogsEventsCmd.MarkFlagRequired(constants.NodeIdFlag)
	LogsEventsCmd.Flags().StringVar(&logsEventsReq.Container, constants.ContainerFlag, "", constants.LogContainerDescription)
	LogsEventsCmd.Flags().StringVar(&logsEventsReq.Kind, constants.KindFlag, "", constants.LogKindDescription)
	logsEventsPeriod.addFlags(LogsEventsCmd)
	LogsEventsCmd.Flags().IntVar(&logsEventsLimit, constants.LimitFlag, 100, constants.LogLimitDescription)
	LogsEventsCmd.Flags().StringVarP(&logsEventsOutput, constants.OutputFlag, constants.OutputShorthandFlag, "table", "Output format: table or json")
	LogsCmd.AddCommand(LogsEventsCmd)
}
