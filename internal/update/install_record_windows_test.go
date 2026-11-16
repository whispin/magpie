package update

import (
	"fmt"
	"testing"

	"golang.org/x/sys/windows/registry"
)

// Uninstall removes legacy install records without retaining their writers.
func TestDeclinedRecord(t *testing.T) {
	before := installKey
	installKey = fmt.Sprintf(`Software\magpie-test-%s`, t.Name())
	t.Cleanup(func() {
		registry.DeleteKey(registry.CURRENT_USER, installKey)
		installKey = before
	})
	for _, withLocation := range []bool{true, false} {
		k, _, err := registry.CreateKey(registry.CURRENT_USER, installKey, registry.SET_VALUE)
		if err != nil {
			t.Fatal(err)
		}
		if err := k.SetStringValue(declinedValue, `D:\Downloads\magpie.exe`); err != nil {
			k.Close()
			t.Fatal(err)
		}
		if withLocation {
			if err := k.SetStringValue("InstallLocation", `D:\Apps\magpie`); err != nil {
				k.Close()
				t.Fatal(err)
			}
		}
		k.Close()
		if err := ForgetInstallDir(); err != nil {
			t.Fatal(err)
		}
		if k, err := registry.OpenKey(registry.CURRENT_USER, installKey, registry.QUERY_VALUE); err == nil {
			k.Close()
			t.Fatal("legacy install records remain after uninstalling")
		} else if err != registry.ErrNotExist {
			t.Fatal(err)
		}
	}
}
