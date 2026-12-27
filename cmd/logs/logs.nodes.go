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
	logsNodesPeriod logsPeriod
	logsNodesOutput string
)

// LogsNodesCmd lists the nodes that sent logs or events: the names the other
// commands of the group take as --node-id.
var LogsNodesCmd = &cobra.Command{
	Use:   "nodes",
	Short: "List the nodes that sent logs or events",
	PreRunE: func(cmd *cobra.Command, args []string) error {
		return logsCheckOutput(logsNodesOutput)
	},
	Run: executeLogsNodes,
}

func executeLogsNodes(cmd *cobra.Command, args []string) {
	period, err := logsNodesPeriod.request(time.Now())
	if err != nil {
		logsFail("reading the period", err)
	}
	var resp model.LogNodesResponse
	if err := logsCall("ListNodes", "", model.LogNodesRequest{Period: period}, &resp); err != nil {
		logsFail("listing nodes", err)
	}
	if logsNodesOutput == "json" {
		out, _ := json.MarshalIndent(resp, "", "  ")
		fmt.Println(string(out))
		return
	}
	width := len("NODE")
	for _, n := range resp.Nodes {
		width = max(width, len(n.Node))
	}
	fmt.Printf("%-*s  %10s  %8s  %-24s  %s\n", width, "NODE", "LOG LINES", "EVENTS", "FIRST", "LAST")
	for _, n := range resp.Nodes {
		fmt.Printf("%-*s  %10s  %8s  %-24s  %s\n", width, n.Node, logsCount(n.LogLines), logsCount(n.Events),
			logsTime(n.First), logsTime(n.Last))
	}
}

func init() {
	logsNodesPeriod.addFlags(LogsNodesCmd)
	LogsNodesCmd.Flags().StringVarP(&logsNodesOutput, constants.OutputFlag, constants.OutputShorthandFlag, "table", "Output format: table or json")
	LogsCmd.AddCommand(LogsNodesCmd)
}

var (
	logsContainersNode   string
	logsContainersPeriod logsPeriod
	logsContainersOutput string
)

// LogsContainersCmd lists the containers seen on a node, the most recently
// active first, with the application each belongs to.
var LogsContainersCmd = &cobra.Command{
	Use:     "containers",
	Aliases: []string{"ps"},
	Short:   "List the containers seen on a node",
	PreRunE: func(cmd *cobra.Command, args []string) error {
		if err := utils.ValidateRequiredFlags(cmd, []string{constants.NodeIdFlag}); err != nil {
			return err
		}
		return logsCheckOutput(logsContainersOutput)
	},
	Run: executeLogsContainers,
}

func executeLogsContainers(cmd *cobra.Command, args []string) {
	period, err := logsContainersPeriod.request(time.Now())
	if err != nil {
		logsFail("reading the period", err)
	}
	var resp model.LogContainersResponse
	if err := logsCall("ListContainers", logsContainersNode, model.LogContainersRequest{Period: period}, &resp); err != nil {
		logsFail("listing containers", err)
	}
	if logsContainersOutput == "json" {
		out, _ := json.MarshalIndent(resp, "", "  ")
		fmt.Println(string(out))
		return
	}
	name, app := len("NAME"), len("APP")
	for _, c := range resp.Containers {
		name, app = max(name, len(c.Name)), max(app, len(c.App))
	}
	fmt.Printf("%-*s  %-*s  %10s  %8s  %-24s  %s\n", name, "NAME", app, "APP", "LOG LINES", "EVENTS", "LAST", "CONTAINER ID")
	for _, c := range resp.Containers {
		fmt.Printf("%-*s  %-*s  %10s  %8s  %-24s  %s\n", name, c.Name, app, c.App, logsCount(c.LogLines),
			logsCount(c.Events), logsTime(c.Last), logsShortID(c.ContainerID))
	}
}

// logsShortID cuts a container ID to the length Docker prints.
func logsShortID(id string) string {
	if len(id) > 12 {
		return id[:12]
	}
	return id
}

func init() {
	LogsContainersCmd.Flags().StringVar(&logsContainersNode, constants.NodeIdFlag, "", constants.LogNodeDescription)
	LogsContainersCmd.MarkFlagRequired(constants.NodeIdFlag)
	logsContainersPeriod.addFlags(LogsContainersCmd)
	LogsContainersCmd.Flags().StringVarP(&logsContainersOutput, constants.OutputFlag, constants.OutputShorthandFlag, "table", "Output format: table or json")
	LogsCmd.AddCommand(LogsContainersCmd)
}
