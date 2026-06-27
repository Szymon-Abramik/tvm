package stringx

import (
	"reflect"
	"testing"
)

func TestSortedReturnsSortedCopy(t *testing.T) {
	input := []string{"node", "java", "maven"}
	got := Sorted(input)
	want := []string{"java", "maven", "node"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("Sorted() = %#v, want %#v", got, want)
	}
	if reflect.DeepEqual(input, want) {
		t.Fatal("Sorted() mutated input slice")
	}
}

func TestSortedMapKeys(t *testing.T) {
	got := SortedMapKeys(map[string]int{"node": 1, "java": 2, "maven": 3})
	want := []string{"java", "maven", "node"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("SortedMapKeys() = %#v, want %#v", got, want)
	}
}
