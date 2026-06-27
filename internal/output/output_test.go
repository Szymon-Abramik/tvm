package output

import (
	"bytes"
	"errors"
	"testing"
)

func TestErrorFormatsTVMPrefix(t *testing.T) {
	var buf bytes.Buffer
	Error(&buf, errors.New("failed"))
	if got, want := buf.String(), "tvm: failed\n"; got != want {
		t.Fatalf("Error() = %q, want %q", got, want)
	}
}

func TestUsageFormatsUsagePrefix(t *testing.T) {
	var buf bytes.Buffer
	Usage(&buf, "tvm install node@24")
	if got, want := buf.String(), "usage: tvm install node@24\n"; got != want {
		t.Fatalf("Usage() = %q, want %q", got, want)
	}
}

func TestWarningFormatsWarningPrefix(t *testing.T) {
	var buf bytes.Buffer
	Warningf(&buf, "%s is weak", "sha1")
	if got, want := buf.String(), "warning: sha1 is weak\n"; got != want {
		t.Fatalf("Warningf() = %q, want %q", got, want)
	}
}
