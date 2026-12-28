package commands

import (
	suspenders "github.com/mad01/suspenders"
	"github.com/mad01/thismoon/kit/agentdoc/agentcli"
)

func init() {
	rootCmd.AddCommand(agentcli.DocsCommand(suspenders.OperatingDoc, suspenders.Facts()))
}
