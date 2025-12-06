package platform

import (
	"github.com/Print-and-Panic/panic-cli/internal/git"
	"github.com/Print-and-Panic/panic-cli/internal/kde"
)

type LinuxKDE struct {
	git.DefaultGitProvider
	kde.DefaultLookAndFeel
}

var _ System = &LinuxKDE{}
