package cli

import (
	"github.com/MakeNowJust/heredoc/v2"
	"github.com/spf13/cobra"
	"github.com/spf13/viper"

	"github.com/dikaeinstein/godl/internal/app"
	"github.com/dikaeinstein/godl/internal/godlutil"
	"github.com/dikaeinstein/godl/internal/version"
	"github.com/dikaeinstein/godl/pkg/text"
)

// newListCmd returns a new instance of the list command
func newListCmd() *cobra.Command {
	lsCli := &lsCli{}

	listCmd := &cobra.Command{
		Use:     "list",
		Aliases: []string{"ls"},
		Short:   "List the downloaded versions.",
		Example: text.Indent(heredoc.Doc(`
			$ ls -s asc or ls -s=asc
			$ ls -s desc or ls -s=desc
		`), "  "),
		PreRunE: lsCli.setupConfig,
		RunE:    lsCli.run,
	}

	listCmd.Flags().StringP(flagSortDirection, "s", version.SortAsc,
		"Specify the sort direction of the output of `list`. "+
			"It sorts in ascending order by default.")

	if err := listCmd.RegisterFlagCompletionFunc(
		flagSortDirection,
		flagCompletionFunc(version.SortAsc, version.SortDesc),
	); err != nil {
		panic(err)
	}

	return listCmd
}

type lsConfig struct{ sortDirection string }

type lsCli struct{ lsConfig }

func (c *lsCli) setupConfig(cmd *cobra.Command, args []string) error {
	if err := viper.BindPFlags(cmd.Flags()); err != nil {
		return err
	}

	c.sortDirection = viper.GetString(flagSortDirection)

	return nil
}

func (c *lsCli) run(cmd *cobra.Command, args []string) error {
	d, err := godlutil.GetDownloadDir()
	if err != nil {
		return err
	}

	ls := app.List{}
	return ls.Run(d, c.sortDirection)
}
