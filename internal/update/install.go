package update

import "errors"

// NoInstallEnv is retained for callers of the upstream installer. This
// build never installs or switches to another executable, regardless of it.
const NoInstallEnv = "MAGPIE_NO_INSTALL"

// Settle keeps the privacy executable selected by the user. An installed
// executable's numeric version does not establish its privacy provenance.
func Settle() (from, to string) { return "", "" }

// Forward refuses an implicit switch to another installation.
func Forward(from, to string) error { return ErrDisabled }

// Settled never cleans files named by an inherited installed-from marker.
func Settled() {}

// forwards is false: a companion must name this executable, not an
// installed copy whose privacy provenance is unknown.
func forwards(exe string) bool { return false }

// File helpers the companion maintenance and stage cleanup still call.
var (
	downloadFolder = isDownloadFolder
	fileVersion    = exeVersion
)

// downloadName and isDownload are kept for callers of the upstream
// installer: nothing here installs a download.
func isDownload(exe string, ask bool) bool { return false }

// AskFolder is never called: this build asks no folder to install in.
var AskFolder func(suggest string, check func(dir string) error) string

// InstalledApp is "" in this build: it never installs or switches to
// another executable, so it names no installed copy.
func InstalledApp() string { return "" }

// ErrNeedsAdmin and ErrDownloadFolder belong to the upstream installer's
// folder checks, retained so callers of them still build.
var (
	ErrNeedsAdmin     = errors.New("only an administrator can write to this folder")
	ErrDownloadFolder = errors.New("downloads land in this folder")
)
