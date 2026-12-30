package commands

import (
	"github.com/mad01/moon-kit/agentdoc/agentcli"
	suspenders "github.com/mad01/suspenders"
)

func init() {
	rootCmd.AddCommand(agentcli.DocsCommand(suspenders.OperatingDoc, suspenders.Facts()))
}
