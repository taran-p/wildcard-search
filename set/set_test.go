package set

import (
	"reflect"
	"sort"
	"testing"
)

func TestNewSet(t *testing.T) {
	s := NewSet[string]()
	if s == nil {
		t.Error("NewSet should return non-nil set")
	}
	if !s.IsEmpty() {
		t.Error("NewSet should return empty set")
	}
}

func TestCreateSet(t *testing.T) {
	tests := []struct {
		name     string
		input    []string
		expected []string
	}{
		{"empty", []string{}, []string{}},
		{"single", []string{"a"}, []string{"a"}},
		{"multiple", []string{"a", "b", "c"}, []string{"a", "b", "c"}},
		{"duplicates", []string{"a", "b", "a", "c", "b"}, []string{"a", "b", "c"}},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			s := CreateSet(tc.input...)
			result := s.ToSlice()
			sort.Strings(result)
			sort.Strings(tc.expected)
			if !reflect.DeepEqual(result, tc.expected) {
				t.Errorf("CreateSet(%v) = %v, want %v", tc.input, result, tc.expected)
			}
		})
	}
}

func TestSet_Add(t *testing.T) {
	s := NewSet[int]()

	s.Add(1)
	if !s.Contains(1) {
		t.Error("Set should contain 1 after adding")
	}

	s.Add(2, 3, 4)
	for _, v := range []int{2, 3, 4} {
		if !s.Contains(v) {
			t.Errorf("Set should contain %d after adding", v)
		}
	}

	// Test adding duplicate
	originalLen := len(s)
	s.Add(1)
	if len(s) != originalLen {
		t.Error("Adding duplicate should not increase set size")
	}
}

func TestSet_Remove(t *testing.T) {
	s := CreateSet("a", "b", "c", "d")

	s.Remove("b")
	if s.Contains("b") {
		t.Error("Set should not contain 'b' after removal")
	}

	s.Remove("c", "d")
	if s.Contains("c") || s.Contains("d") {
		t.Error("Set should not contain 'c' or 'd' after removal")
	}

	// Test removing non-existent element
	originalLen := len(s)
	s.Remove("z")
	if len(s) != originalLen {
		t.Error("Removing non-existent element should not change set size")
	}
}

func TestSet_Contains(t *testing.T) {
	s := CreateSet(1, 2, 3)

	tests := []struct {
		value    int
		expected bool
	}{
		{1, true},
		{2, true},
		{3, true},
		{4, false},
		{0, false},
	}

	for _, tc := range tests {
		if s.Contains(tc.value) != tc.expected {
			t.Errorf("Contains(%d) = %v, want %v", tc.value, s.Contains(tc.value), tc.expected)
		}
	}
}

func TestSet_ToSlice(t *testing.T) {
	s := CreateSet("c", "a", "b")
	slice := s.ToSlice()

	if len(slice) != 3 {
		t.Errorf("ToSlice should return slice with 3 elements, got %d", len(slice))
	}

	sort.Strings(slice)
	expected := []string{"a", "b", "c"}
	if !reflect.DeepEqual(slice, expected) {
		t.Errorf("ToSlice() = %v, want %v", slice, expected)
	}
}

func TestSet_IsEmpty(t *testing.T) {
	s := NewSet[string]()
	if !s.IsEmpty() {
		t.Error("New set should be empty")
	}

	s.Add("a")
	if s.IsEmpty() {
		t.Error("Set with elements should not be empty")
	}

	s.Remove("a")
	if !s.IsEmpty() {
		t.Error("Set should be empty after removing all elements")
	}
}

func TestSet_Equals(t *testing.T) {
	tests := []struct {
		name     string
		set1     []int
		set2     []int
		expected bool
	}{
		{"both empty", []int{}, []int{}, true},
		{"same elements", []int{1, 2, 3}, []int{1, 2, 3}, true},
		{"same elements different order", []int{3, 1, 2}, []int{1, 2, 3}, true},
		{"different size", []int{1, 2}, []int{1, 2, 3}, false},
		{"different elements", []int{1, 2, 3}, []int{1, 2, 4}, false},
		{"one empty", []int{1}, []int{}, false},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			s1 := CreateSet(tc.set1...)
			s2 := CreateSet(tc.set2...)
			if s1.Equals(s2) != tc.expected {
				t.Errorf("Equals() = %v, want %v", s1.Equals(s2), tc.expected)
			}
		})
	}
}

func TestSet_Difference(t *testing.T) {
	tests := []struct {
		name     string
		set1     []string
		set2     []string
		expected []string
	}{
		{"no common elements", []string{"a", "b"}, []string{"c", "d"}, []string{"a", "b"}},
		{"some common elements", []string{"a", "b", "c"}, []string{"b", "c", "d"}, []string{"a"}},
		{"all common elements", []string{"a", "b"}, []string{"a", "b"}, []string{}},
		{"empty second set", []string{"a", "b"}, []string{}, []string{"a", "b"}},
		{"empty first set", []string{}, []string{"a", "b"}, []string{}},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			s1 := CreateSet(tc.set1...)
			s2 := CreateSet(tc.set2...)
			diff := s1.Difference(s2)
			result := diff.ToSlice()
			sort.Strings(result)
			sort.Strings(tc.expected)
			if !reflect.DeepEqual(result, tc.expected) {
				t.Errorf("Difference() = %v, want %v", result, tc.expected)
			}
		})
	}
}

func TestIntersection(t *testing.T) {
	tests := []struct {
		name     string
		sets     [][]int
		expected []int
	}{
		{"two sets with common", [][]int{{1, 2, 3}, {2, 3, 4}}, []int{2, 3}},
		{"three sets", [][]int{{1, 2, 3, 4}, {2, 3, 4, 5}, {3, 4, 5, 6}}, []int{3, 4}},
		{"no common elements", [][]int{{1, 2}, {3, 4}, {5, 6}}, []int{}},
		{"all same elements", [][]int{{1, 2, 3}, {1, 2, 3}, {1, 2, 3}}, []int{1, 2, 3}},
		{"empty set included", [][]int{{1, 2, 3}, {}, {1, 2}}, []int{}},
		{"single set", [][]int{{1, 2, 3}}, []int{1, 2, 3}},
		{"no sets", [][]int{}, []int{}},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			sets := make([]Set[int], len(tc.sets))
			for i, s := range tc.sets {
				sets[i] = CreateSet(s...)
			}
			result := Intersection(sets...)
			resultSlice := result.ToSlice()
			sort.Ints(resultSlice)
			sort.Ints(tc.expected)
			if !reflect.DeepEqual(resultSlice, tc.expected) {
				t.Errorf("Intersection() = %v, want %v", resultSlice, tc.expected)
			}
		})
	}
}

func TestUnion(t *testing.T) {
	tests := []struct {
		name     string
		sets     [][]string
		expected []string
	}{
		{"two sets", [][]string{{"a", "b"}, {"b", "c"}}, []string{"a", "b", "c"}},
		{"three sets", [][]string{{"a"}, {"b"}, {"c"}}, []string{"a", "b", "c"}},
		{"overlapping sets", [][]string{{"a", "b", "c"}, {"b", "c", "d"}, {"c", "d", "e"}}, []string{"a", "b", "c", "d", "e"}},
		{"empty set included", [][]string{{"a", "b"}, {}, {"c", "d"}}, []string{"a", "b", "c", "d"}},
		{"single set", [][]string{{"a", "b", "c"}}, []string{"a", "b", "c"}},
		{"no sets", [][]string{}, []string{}},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			sets := make([]Set[string], len(tc.sets))
			for i, s := range tc.sets {
				sets[i] = CreateSet(s...)
			}
			result := Union(sets...)
			resultSlice := result.ToSlice()
			sort.Strings(resultSlice)
			sort.Strings(tc.expected)
			if !reflect.DeepEqual(resultSlice, tc.expected) {
				t.Errorf("Union() = %v, want %v", resultSlice, tc.expected)
			}
		})
	}
}

func TestSet_FuncMatch(t *testing.T) {
	s := CreateSet(1, 2, 3, 4, 5, 6)

	// Test matching even numbers
	evenMatch := func(elem, match int) bool {
		return elem%2 == match
	}

	evens := s.FuncMatch(evenMatch, 0)
	evenSlice := evens.ToSlice()
	sort.Ints(evenSlice)
	expectedEvens := []int{2, 4, 6}
	if !reflect.DeepEqual(evenSlice, expectedEvens) {
		t.Errorf("FuncMatch for evens = %v, want %v", evenSlice, expectedEvens)
	}

	// Test matching greater than
	greaterThan := func(elem, match int) bool {
		return elem > match
	}

	result := s.FuncMatch(greaterThan, 3)
	resultSlice := result.ToSlice()
	sort.Ints(resultSlice)
	expectedGreater := []int{4, 5, 6}
	if !reflect.DeepEqual(resultSlice, expectedGreater) {
		t.Errorf("FuncMatch for greater than 3 = %v, want %v", resultSlice, expectedGreater)
	}
}

func TestSet_ApplyFunc(t *testing.T) {
	s := CreateSet(1, 2, 3, 4, 5)

	// Test doubling function
	double := func(x int) int {
		return x * 2
	}

	doubled := s.ApplyFunc(double)
	doubledSlice := doubled.ToSlice()
	sort.Ints(doubledSlice)
	expectedDoubled := []int{2, 4, 6, 8, 10}
	if !reflect.DeepEqual(doubledSlice, expectedDoubled) {
		t.Errorf("ApplyFunc double = %v, want %v", doubledSlice, expectedDoubled)
	}

	// Test string transformation
	strSet := CreateSet("hello", "world", "test")
	upperFunc := func(s string) string {
		result := ""
		for _, r := range s {
			if r >= 'a' && r <= 'z' {
				result += string(r - 32)
			} else {
				result += string(r)
			}
		}
		return result
	}

	upperSet := strSet.ApplyFunc(upperFunc)
	upperSlice := upperSet.ToSlice()
	sort.Strings(upperSlice)
	expectedUpper := []string{"HELLO", "TEST", "WORLD"}
	if !reflect.DeepEqual(upperSlice, expectedUpper) {
		t.Errorf("ApplyFunc upper = %v, want %v", upperSlice, expectedUpper)
	}
}

func TestCopySet(t *testing.T) {
	original := CreateSet("a", "b", "c")
	other := CopySet(original)

	// Test that other has same elements
	if !other.Equals(original) {
		t.Error("Copy should be equal to original")
	}

	// Test that modifying other doesn't affect original
	other.Add("d")
	if original.Contains("d") {
		t.Error("Adding to other should not affect original")
	}

	// Test that modifying original doesn't affect other
	original.Add("e")
	if other.Contains("e") {
		t.Error("Adding to original should not affect other")
	}
}

func TestSet_GenericTypes(t *testing.T) {
	// Test with different types
	intSet := CreateSet(1, 2, 3)
	if intSet.Contains(2) != true {
		t.Error("Int set should work")
	}

	floatSet := CreateSet(1.5, 2.5, 3.5)
	if floatSet.Contains(2.5) != true {
		t.Error("Float set should work")
	}

	type customType struct {
		id   int
		name string
	}

	customSet := CreateSet(
		customType{1, "a"},
		customType{2, "b"},
	)
	if customSet.Contains(customType{1, "a"}) != true {
		t.Error("Custom type set should work")
	}
}

func TestSet_EdgeCases(t *testing.T) {
	// Test operations on empty set
	empty := NewSet[int]()

	slice := empty.ToSlice()
	if len(slice) != 0 {
		t.Error("Empty set ToSlice should return empty slice")
	}

	empty2 := NewSet[int]()
	if !empty.Equals(empty2) {
		t.Error("Two empty sets should be equal")
	}

	diff := empty.Difference(CreateSet(1, 2, 3))
	if !diff.IsEmpty() {
		t.Error("Difference of empty set should be empty")
	}

	// Test large set
	large := NewSet[int]()
	for i := 0; i < 10000; i++ {
		large.Add(i)
	}
	if len(large) != 10000 {
		t.Errorf("Large set should have 10000 elements, got %d", len(large))
	}
}
