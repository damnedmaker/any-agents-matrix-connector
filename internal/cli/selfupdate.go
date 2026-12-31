package cli

import (
	"cmp"
	"context"
	"errors"
	"io"
	"os"
	"strconv"

	"github.com/spf13/cobra"

	"github.com/damnedmaker/any-agents-matrix-connector/internal/selfupdate"
	"github.com/damnedmaker/any-agents-matrix-connector/internal/version"
)

// updater is what the commands use of selfupdate.Updater.
type updater interface {
	Run(ctx context.Context, opts selfupdate.Options, w io.Writer) (selfupdate.Result, error)
	Notice(ctx context.Context, cacheDir string, enabled func() bool, w io.Writer)
}

func newUpdater() updater {
	return selfupdate.New(selfupdate.Tool{
		Name:          "any-agents-matrix-connector",
		Repo:          "damnedmaker/any-agents-matrix-connector",
		Package:       "github.com/damnedmaker/any-agents-matrix-connector/cmd/any-agents-matrix-connector",
		Version:       version.Version,
		Commit:        version.Commit,
		FirstSigned:   "0.8.0",
		DowngradeHint: "A release before 0.9.0 has no self-update to come back with",
	})
}

func newSelfUpdateCmd(u updater) *cobra.Command {
	var opts selfupdate.Options
	cmd := &cobra.Command{
		Use:   "self-update",
		Short: "Replace this program with the newest release, or the one of --version",
		Long: "Download a release from GitHub, check its signature and checksum, and replace this program with it, whatever installed it. " +
			"On a failure the program stays as it is. A running 'serve' keeps the old release until it is restarted.\n\n" +
			"It refuses in a container (update the image), for a 'go install' build (it prints the command to run) and for a development build. " +
			"--check works in all of them.",
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			_, err := u.Run(cmd.Context(), opts, cmd.OutOrStdout())
			if errors.Is(err, selfupdate.ErrUsage) {
				return &UsageError{Err: err}
			}
			return err
		},
	}
	f := cmd.Flags()
	f.StringVar(&opts.Version, "version", "", "release to install, X.Y.Z (default: the newest)")
	f.BoolVar(&opts.AllowDowngrade, "allow-downgrade", false, "install a release older than this one")
	f.BoolVar(&opts.SkipSignature, "skip-signature", false, "install an old release that has no signature, on its checksum alone; needs --version")
	f.BoolVar(&opts.Check, "check", false, "only print this version and the newest one")
	return cmd
}

// updateNotice tells about a newer release before a command runs.
func updateNotice(cmd *cobra.Command, u updater) {
	top := cmd
	for top.HasParent() && top.Parent().HasParent() {
		top = top.Parent()
	}
	switch top.Name() {
	case "self-update", "completion", cobra.ShellCompRequestCmd, cobra.ShellCompNoDescRequestCmd:
		return
	}
	dir, err := os.UserCacheDir()
	if err != nil {
		return
	}
	// Not from the settings: a bare binary has none of them and is told too.
	u.Notice(cmd.Context(), dir, func() bool {
		on, err := strconv.ParseBool(cmp.Or(os.Getenv("UPDATE_NOTICE"), "true"))
		return err == nil && on
	}, cmd.ErrOrStderr())
}
