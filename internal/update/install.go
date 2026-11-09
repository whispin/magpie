package update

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

// File helpers also used by explicit staging and companion maintenance.
var (
	downloadFolder = isDownloadFolder
	fileVersion    = exeVersion
)

