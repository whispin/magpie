//go:build !windows

package update

func isDownloadFolder(string) bool { return false }
func exeVersion(string) uint64     { return 0 }
func hide(string)                  {}
