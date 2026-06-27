package spec

import (
	"reflect"
	"testing"
)

func TestParseValidSpec(t *testing.T) {
	got, err := Parse("Java@21")
	if err != nil {
		t.Fatalf("Parse() returned error: %v", err)
	}
	want := ToolSpec{Name: "java", Version: "21"}
	if got != want {
		t.Fatalf("Parse() = %#v, want %#v", got, want)
	}
}

func TestParseRejectsInvalidSpecs(t *testing.T) {
	for _, raw := range []string{"", "java", "@21", "java@", "bad/name@1", "a@b@c"} {
		t.Run(raw, func(t *testing.T) {
			if _, err := Parse(raw); err == nil {
				t.Fatalf("Parse(%q) succeeded, want error", raw)
			}
		})
	}
}

func TestValidToolNameAcceptsValidNames(t *testing.T) {
	for _, name := range []string{"node", "java", "maven", "gradle", "my-tool", "my_tool", "a123"} {
		if !ValidToolName(name) {
			t.Fatalf("ValidToolName(%q) = false, want true", name)
		}
	}
}

func TestValidToolNameRejectsInvalidNames(t *testing.T) {
	for _, name := range []string{"", "bad tool", "tool@name", "tool/name", "ätool"} {
		if ValidToolName(name) {
			t.Fatalf("ValidToolName(%q) = true, want false", name)
		}
	}
}

func TestSpecsToMapConvertsSliceToMap(t *testing.T) {
	specs := []ToolSpec{
		{Name: "java", Version: "21"},
		{Name: "node", Version: "20"},
	}
	got := SpecsToMap(specs)
	if len(got) != 2 || got["java"] != "21" || got["node"] != "20" {
		t.Fatalf("SpecsToMap() = %#v, want java@21, node@20", got)
	}
}

func TestFromToolsMapSortsAndSkipsEmptyVersions(t *testing.T) {
	got := FromToolsMap(map[string]string{"node": "20", "java": "21", "maven": ""})
	want := []ToolSpec{{Name: "java", Version: "21"}, {Name: "node", Version: "20"}}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("FromToolsMap() = %#v, want %#v", got, want)
	}
}


