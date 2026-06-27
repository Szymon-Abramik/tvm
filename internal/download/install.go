package download

import "os"

func Installed(installDir string) bool {
	st, err := os.Stat(installDir)
	return err == nil && st.IsDir()
}
