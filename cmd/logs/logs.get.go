package cmd

import (
	"encoding/json"
	"fmt"
	"time"

	"github.com/c12s/cockpit/constants"
	"github.com/c12s/cockpit/model"
	"github.com/c12s/cockpit/utils"
	"github.com/spf13/cobra"
)

var (
	logsGetNode   string
	logsGetReq    model.LogLinesRequest
	logsGetPeriod logsPeriod
	logsGetLimit  int
	logsGetOutput string
)

// LogsGetCmd reads log lines of a node, oldest first. It follows the answers'
// page tokens until --limit lines are printed or there are no more.
var LogsGetCmd = &cobra.Command{
	Use:   "get",
	Short: "Read log lines of a node, oldest first",
	Long: "Read the log lines the containers of a node wrote, oldest first. Filter by application, container, " +
		"stream and words; bound the period with --since or --from/--to. Without a period the listing starts at " +
		"the oldest line the index keeps.",
	PreRunE: func(cmd *cobra.Command, args []string) error {
		if err := utils.ValidateRequiredFlags(cmd, []string{constants.NodeIdFlag}); err != nil {
			return err
		}
		if s := logsGetReq.Stream; s != "" && s != "stdout" && s != "stderr" {
			return fmt.Errorf("--%s: %q is not stdout or stderr", constants.StreamFlag, s)
		}
		return logsCheckOutput(logsGetOutput)
	},
	Run: executeLogsGet,
}

func executeLogsGet(cmd *cobra.Command, args []string) {
	period, err := logsGetPeriod.request(time.Now())
	if err != nil {
		logsFail("reading the period", err)
	}
	req := logsGetReq
	req.Period = period

	var all []model.LogLine
	printed := 0
	for {
		req.PageSize = logsNextPage(logsGetLimit, printed)
		var resp model.LogLinesResponse
		if err := logsCall("GetLogs", logsGetNode, req, &resp); err != nil {
			logsFail("reading logs", err)
		}
		if logsGetOutput == "json" {
			all = append(all, resp.Lines...)
		} else {
			for _, l := range resp.Lines {
				fmt.Println(logsLine(l))
			}
		}
		printed += len(resp.Lines)
		if resp.NextPageToken == "" || len(resp.Lines) == 0 || (logsGetLimit > 0 && printed >= logsGetLimit) {
			break
		}
		req.PageToken = resp.NextPageToken
	}
	if logsGetOutput == "json" {
		out, _ := json.MarshalIndent(model.LogLinesResponse{Lines: all}, "", "  ")
		fmt.Println(string(out))
	}
}

// logsLine is a log line as the table prints it: time, container, stream and
// the text as it was written.
func logsLine(l model.LogLine) string {
	text := l.Line
	if l.Truncated {
		text += " [truncated]"
	}
	return fmt.Sprintf("%s  %s  %s  %s", logsTime(l.Time), l.Name, l.Stream, text)
}

func init() {
	LogsGetCmd.Flags().StringVar(&logsGetNode, constants.NodeIdFlag, "", constants.LogNodeDescription)
	LogsGetCmd.MarkFlagRequired(constants.NodeIdFlag)
	LogsGetCmd.Flags().StringVar(&logsGetReq.App, constants.AppFlag, "", constants.LogAppDescription)
	LogsGetCmd.Flags().StringVar(&logsGetReq.Container, constants.ContainerFlag, "", constants.LogContainerDescription)
	LogsGetCmd.Flags().StringVar(&logsGetReq.Stream, constants.StreamFlag, "", constants.LogStreamDescription)
	LogsGetCmd.Flags().StringVar(&logsGetReq.Contains, constants.ContainsFlag, "", constants.LogContainsDescription)
	logsGetPeriod.addFlags(LogsGetCmd)
	LogsGetCmd.Flags().IntVar(&logsGetLimit, constants.LimitFlag, 100, constants.LogLimitDescription)
	LogsGetCmd.Flags().StringVarP(&logsGetOutput, constants.OutputFlag, constants.OutputShorthandFlag, "table", "Output format: table or json")
	LogsCmd.AddCommand(LogsGetCmd)
}
