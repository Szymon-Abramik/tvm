package dependencies

import "os"

func ExecutableExists(path string, osName string) bool {
	st, err := os.Stat(path)
	if err != nil || st.IsDir() {
		return false
	}
	if osName != "windows" && st.Mode()&0o111 == 0 {
		return false
	}
	return true
}
