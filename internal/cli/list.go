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
			$ ls -l 10 or ls --limit=10
		`), "  "),
		PreRunE: lsCli.setupConfig,
		RunE:    lsCli.run,
	}

	setupLsFlags(listCmd)

	if err := listCmd.RegisterFlagCompletionFunc(
		flagSortDirection,
		flagCompletionFunc(version.SortAsc, version.SortDesc),
	); err != nil {
		panic(err)
	}

	return listCmd
}

type lsConfig struct {
	sortDirection string
	limit         int
}

type lsCli struct{ lsConfig }

func (c *lsCli) setupConfig(cmd *cobra.Command, args []string) error {
	if err := viper.BindPFlags(cmd.Flags()); err != nil {
		return err
	}

	c.sortDirection = viper.GetString(flagSortDirection)
	c.limit = viper.GetInt(flagLimit)

	return nil
}

func setupLsFlags(cmd *cobra.Command) {
	cmd.Flags().StringP(flagSortDirection, "s", version.SortAsc,
		"Specify the sort direction of the output of `list`. "+
			"It sorts in ascending order by default.")
	cmd.Flags().IntP(flagLimit, "l", 0,
		"Limit the number of versions displayed. "+
			"By default, all versions are displayed.")
}

func (c *lsCli) run(cmd *cobra.Command, args []string) error {
	d, err := godlutil.GetDownloadDir()
	if err != nil {
		return err
	}

	ls := app.NewList(cmd.OutOrStdout())
	return ls.Run(d, c.sortDirection, c.limit)
}
