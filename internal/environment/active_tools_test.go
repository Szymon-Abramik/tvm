package environment

import (
	"reflect"
	"testing"

	"tvm/internal/spec"
)

func TestEncodeActiveToolsJoinsSpecs(t *testing.T) {
	got := EncodeActiveTools([]spec.ToolSpec{
		{Name: "java", Version: "21"},
		{Name: "node", Version: "20"},
	})
	want := "java@21;node@20"
	if got != want {
		t.Fatalf("EncodeActiveTools() = %q, want %q", got, want)
	}
}

func TestDecodeActiveToolsIgnoresInvalidEntries(t *testing.T) {
	got := DecodeActiveTools("java@21;invalid;node@20")
	want := map[string]string{"java": "21", "node": "20"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("DecodeActiveTools() = %#v, want %#v", got, want)
	}
}
