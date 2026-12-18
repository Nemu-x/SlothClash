//go:build windows

package main

import "golang.org/x/sys/windows/registry"

// installerLookupsChoice reads the "exit IP and flags" choice the installer
// stored (packaging/windows/project.nsi). HKLM: the elevated installer may run
// as a different account than the app.
func installerLookupsChoice() (choice bool, known bool) {
	k, err := registry.OpenKey(registry.LOCAL_MACHINE, `Software\Nemu-x\SlothClash`, registry.QUERY_VALUE|registry.WOW64_64KEY)
	if err != nil {
		return false, false
	}
	defer k.Close()
	v, _, err := k.GetIntegerValue("OnlineLookups")
	if err != nil {
		return false, false
	}
	return v != 0, true
}
