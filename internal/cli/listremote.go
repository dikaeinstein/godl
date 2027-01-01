package cli

import (
	"net/http"
	"time"

	"github.com/MakeNowJust/heredoc/v2"
	"github.com/spf13/cobra"
	"github.com/spf13/viper"

	"github.com/dikaeinstein/godl/internal/app"
	"github.com/dikaeinstein/godl/internal/version"
	"github.com/dikaeinstein/godl/pkg/text"
)

const (
	flagSortDirection string = "sortDirection"
	flagTimeout       string = "timeout"
	flagLimit         string = "limit"
)

// newListRemoteCmd returns the list-remote command
func newListRemoteCmd(client *http.Client) *cobra.Command {
	lsRemoteCli := &lsRemoteCli{httpClient: client}

	lsRemoteCmd := &cobra.Command{
		Use:     "list-remote",
		Aliases: []string{"ls-remote"},
		Short:   "List the available remote versions.",
		Example: text.Indent(heredoc.Doc(`
			$ ls-remote
			$ ls-remote -s asc or ls-remote -s=asc
			$ ls-remote -s desc or ls-remote -s=desc
			$ ls-remote -t 15s or ls-remote --timeout=15s
			$ ls-remote -l 10 or ls-remote --limit=10
		`), "  "),
		PreRunE: lsRemoteCli.setupConfig,
		RunE:    lsRemoteCli.run,
	}

	setupLsRemoteFlags(lsRemoteCmd)

	if err := lsRemoteCmd.RegisterFlagCompletionFunc(
		flagSortDirection,
		flagCompletionFunc(version.SortAsc, version.SortDesc),
	); err != nil {
		panic(err)
	}

	return lsRemoteCmd
}

type lsRemoteConfig struct {
	sortDirection string
	timeout       time.Duration
	limit         int
}

type lsRemoteCli struct {
	httpClient *http.Client
	lsRemoteConfig
}

func (c *lsRemoteCli) setupConfig(cmd *cobra.Command, args []string) error {
	if err := viper.BindPFlags(cmd.Flags()); err != nil {
		return err
	}

	c.timeout = viper.GetDuration(flagTimeout)
	c.sortDirection = viper.GetString(flagSortDirection)
	c.limit = viper.GetInt(flagLimit)

	return nil
}

func (c *lsRemoteCli) run(cmd *cobra.Command, args []string) error {
	lsRemote := app.NewListRemote(c.httpClient, c.timeout, cmd.OutOrStdout())

	return lsRemote.Run(cmd.Context(), c.sortDirection, c.limit)
}

func setupLsRemoteFlags(cmd *cobra.Command) {
	const defaultTimeout = 60 * time.Second
	cmd.Flags().DurationP(
		flagTimeout, "t", defaultTimeout, "Set the download timeout.")
	cmd.Flags().StringP(flagSortDirection, "s", version.SortAsc,
		"Specify the sort direction of the output of `list-remote`. "+
			"It sorts in ascending order by default.")
	cmd.Flags().IntP(flagLimit, "l", 0,
		"Limit the number of versions displayed. "+
			"By default, all versions are displayed.")
}
