package cli

import (
	"fmt"
	"io"

	"github.com/spf13/cobra"
)

func Run(args []string, stdout, stderr io.Writer) int {
	root := &cobra.Command{
		Use:           "pbox",
		Short:         "Manage a local password vault",
		SilenceErrors: true,
		SilenceUsage:  true,
	}

	root.SetArgs(append([]string{}, args...))
	root.SetOut(stdout)
	root.SetErr(stderr)
	root.AddCommand(newVersionCommand())

	err := root.Execute()
	if err != nil {
		fmt.Fprintln(stderr, "Error:", err)
	}

	return exitCode(err)
}
