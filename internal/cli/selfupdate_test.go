package cli

import (
	"context"
	"fmt"
	"io"
	"strings"
	"testing"

	"github.com/damnedmaker/any-agents-matrix-connector/internal/selfupdate"
)

type fakeUpdater struct {
	err    error
	notice bool // whether Notice was called with the notice enabled
}

func (f *fakeUpdater) Run(context.Context, selfupdate.Options, io.Writer) (selfupdate.Result, error) {
	return selfupdate.Result{}, f.err
}

func (f *fakeUpdater) Notice(_ context.Context, _ string, enabled func() bool, _ io.Writer) {
	f.notice = enabled()
}

// runWith runs the command line with home as the home directory.
func runWith(t *testing.T, u updater, args ...string) error {
	t.Helper()
	home := t.TempDir()
	for _, name := range []string{"HOME", "XDG_CACHE_HOME"} {
		t.Setenv(name, home)
	}
	cmd := newRootCmd(u)
	cmd.SetOut(io.Discard)
	cmd.SetErr(io.Discard)
	cmd.SetArgs(args)
	return cmd.ExecuteContext(t.Context())
}

func TestSelfUpdateWrongFlagsAreUsageErrors(t *testing.T) {
	err := runWith(t, &fakeUpdater{err: fmt.Errorf("%w: x", selfupdate.ErrUsage)}, "self-update")
	if ExitCode(err) != exitUsage {
		t.Errorf("error %v", err)
	}
}

// A bare release binary, with none of the settings of the service, is told too.
func TestUpdateNotice(t *testing.T) {
	t.Setenv("UPDATE_NOTICE", "")
	for args, want := range map[string]bool{
		"version": true, "self-update": false, "completion bash": false, "__complete ver": false,
	} {
		u := &fakeUpdater{}
		if err := runWith(t, u, strings.Fields(args)...); err != nil || u.notice != want {
			t.Errorf("%s: notice %v (error %v), want %v", args, u.notice, err, want)
		}
	}
	t.Setenv("UPDATE_NOTICE", "false")
	u := &fakeUpdater{}
	if err := runWith(t, u, "version"); err != nil || u.notice {
		t.Errorf("turned off: notice %v (error %v)", u.notice, err)
	}
}
