package wc_search

import (
	"reflect"
	"sort"
	"testing"
)

func TestSearcher_RegularStrings(t *testing.T) {
	testData := map[string][]string{
		"hello":   {"value1", "value2"},
		"world":   {"value3"},
		"foo":     {"value4", "value5"},
		"bar":     {"value6"},
		"foobar":  {"value7"},
		"test123": {"value8"},
	}

	searcher, ok := NewSearcher(testData, 3)
	if !ok {
		t.Fatal("Failed to create searcher")
	}

	tests := []struct {
		name     string
		key      string
		expected []string
	}{
		{"exact match hello", "hello", []string{"value1", "value2"}},
		{"exact match world", "world", []string{"value3"}},
		{"exact match foo", "foo", []string{"value4", "value5"}},
		{"exact match bar", "bar", []string{"value6"}},
		{"exact match foobar", "foobar", []string{"value7"}},
		{"exact match test123", "test123", []string{"value8"}},
		{"no match", "notfound", nil},
		{"partial no match", "hel", nil},
		{"partial no match", "foob", nil},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			result := searcher.Search(tc.key)
			if !equalSlices(result, tc.expected) {
				t.Errorf("Search(%q) = %v, want %v", tc.key, result, tc.expected)
			}
		})
	}
}

func TestSearcher_SingleCharWildcard(t *testing.T) {
	testData := map[string][]string{
		"h?llo": {"match1"},
		"?orld": {"match2"},
		"fo?":   {"match3"},
		"?ar":   {"match4"},
		"te?t":  {"match5"},
		"???":   {"match6"},
		"a?c":   {"match7"},
		"?":     {"match8"},
		"hello": {"exact"},
	}

	searcher, ok := NewSearcher(testData, 3)
	if !ok {
		t.Fatal("Failed to create searcher")
	}

	tests := []struct {
		name     string
		key      string
		expected []string
	}{
		{"single char wildcard h?llo", "hello", []string{"match1", "exact"}},
		{"single char wildcard h?llo", "hallo", []string{"match1"}},
		{"single char wildcard ?orld", "world", []string{"match2"}},
		{"single char wildcard ?orld", "borld", []string{"match2"}},
		{"single char wildcard fo?", "foo", []string{"match3", "match6"}},
		{"single char wildcard fo?", "fox", []string{"match3", "match6"}},
		{"single char wildcard ?ar", "bar", []string{"match4", "match6"}},
		{"single char wildcard ?ar", "car", []string{"match4", "match6"}},
		{"single char wildcard te?t", "test", []string{"match5"}},
		{"single char wildcard te?t", "text", []string{"match5"}},
		{"three wildcards ???", "abc", []string{"match6", "match7"}},
		{"three wildcards ???", "xyz", []string{"match6"}},
		{"three wildcards ???", "123", []string{"match6"}},
		{"middle wildcard a?c", "abc", []string{"match6", "match7"}},
		{"middle wildcard a?c", "axc", []string{"match6", "match7"}},
		{"single wildcard ?", "a", []string{"match8"}},
		{"single wildcard ?", "z", []string{"match8"}},
		{"no match wrong length", "he", nil},
		{"no match wrong length", "toolong", nil},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			result := searcher.Search(tc.key)
			sortStrings(result)
			sortStrings(tc.expected)
			if !equalSlices(result, tc.expected) {
				t.Errorf("Search(%q) = %v, want %v", tc.key, result, tc.expected)
			}
		})
	}
}

func TestSearcher_MultiCharWildcard(t *testing.T) {
	testData := map[string][]string{
		"hello*":    {"prefix1"},
		"*world":    {"suffix1"},
		"foo*bar":   {"middle1"},
		"*":         {"any1"},
		"test*":     {"prefix2"},
		"*end":      {"suffix2"},
		"a*b*c":     {"double1"},
		"start*end": {"middle2"},
		"exact":     {"exact_match"},
	}

	searcher, ok := NewSearcher(testData, 3)
	if !ok {
		t.Fatal("Failed to create searcher")
	}

	tests := []struct {
		name     string
		key      string
		expected []string
	}{
		{"prefix wildcard hello*", "hello", []string{"any1", "prefix1"}},
		{"prefix wildcard hello*", "helloworld", []string{"any1", "prefix1", "suffix1"}},
		{"prefix wildcard hello*", "hello123", []string{"any1", "prefix1"}},
		{"suffix wildcard *world", "world", []string{"any1", "suffix1"}},
		{"suffix wildcard *world", "helloworld", []string{"any1", "prefix1", "suffix1"}},
		{"suffix wildcard *world", "myworld", []string{"any1", "suffix1"}},
		{"middle wildcard foo*bar", "foobar", []string{"any1", "middle1"}},
		{"middle wildcard foo*bar", "foo123bar", []string{"any1", "middle1"}},
		{"middle wildcard foo*bar", "fooxyzbar", []string{"any1", "middle1"}},
		{"any wildcard *", "anything", []string{"any1"}},
		{"any wildcard *", "x", []string{"any1"}},
		{"any wildcard *", "12345", []string{"any1"}},
		{"prefix wildcard test*", "test", []string{"any1", "prefix2"}},
		{"prefix wildcard test*", "testing", []string{"any1", "prefix2"}},
		{"suffix wildcard *end", "end", []string{"any1", "suffix2"}},
		{"suffix wildcard *end", "backend", []string{"any1", "suffix2"}},
		{"double wildcard a*b*c", "abc", []string{"any1", "double1"}},
		{"double wildcard a*b*c", "axbxc", []string{"any1", "double1"}},
		{"double wildcard a*b*c", "a123b456c", []string{"any1", "double1"}},
		{"middle wildcard start*end", "startend", []string{"any1", "middle2", "suffix2"}},
		{"middle wildcard start*end", "startmiddleend", []string{"any1", "middle2", "suffix2"}},
		{"exact match", "exact", []string{"any1", "exact_match"}},
		{"no match prefix", "hell", []string{"any1"}},
		{"no match suffix", "orld", []string{"any1"}},
		{"no match middle", "foocar", []string{"any1"}},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			result := searcher.Search(tc.key)
			sortStrings(result)
			sortStrings(tc.expected)
			if !equalSlices(result, tc.expected) {
				t.Errorf("Search(%q) = %v, want %v", tc.key, result, tc.expected)
			}
		})
	}
}

func TestSearcher_MixedWildcards(t *testing.T) {
	testData := map[string][]string{
		"h?ll*":     {"mixed1"},
		"*or?d":     {"mixed2"},
		"?oo*bar":   {"mixed3"},
		"a?c*":      {"mixed4"},
		"*?end":     {"mixed5"},
		"st?rt*end": {"mixed6"},
		"?*?":       {"mixed7"},
		"*?*":       {"mixed8"},
		"he??o":     {"exact_pattern"},
		"normal":    {"normal_match"},
	}

	searcher, ok := NewSearcher(testData, 3)
	if !ok {
		t.Fatal("Failed to create searcher")
	}

	tests := []struct {
		name     string
		key      string
		expected []string
	}{
		{"mixed h?ll*", "hello", []string{"exact_pattern", "mixed1", "mixed7", "mixed8"}},
		{"mixed h?ll*", "hallo", []string{"mixed1", "mixed7", "mixed8"}},
		{"mixed h?ll*", "helloworld", []string{"mixed1", "mixed2", "mixed7", "mixed8"}},
		{"mixed h?ll*", "hallotest", []string{"mixed1", "mixed7", "mixed8"}},
		{"mixed *or?d", "world", []string{"mixed2", "mixed7", "mixed8"}},
		{"mixed *or?d", "helloworld", []string{"mixed1", "mixed2", "mixed7", "mixed8"}},
		{"mixed *or?d", "wordd", []string{"mixed2", "mixed7", "mixed8"}},
		{"mixed *or?d", "xyzworxd", []string{"mixed2", "mixed7", "mixed8"}},
		{"mixed ?oo*bar", "foobar", []string{"mixed3", "mixed7", "mixed8"}},
		{"mixed ?oo*bar", "foo123bar", []string{"mixed3", "mixed7", "mixed8"}},
		{"mixed ?oo*bar", "boobar", []string{"mixed3", "mixed7", "mixed8"}},
		{"mixed ?oo*bar", "booxyzbar", []string{"mixed3", "mixed7", "mixed8"}},
		{"mixed a?c*", "abc", []string{"mixed4", "mixed7", "mixed8"}},
		{"mixed a?c*", "abcdef", []string{"mixed4", "mixed7", "mixed8"}},
		{"mixed a?c*", "axc123", []string{"mixed4", "mixed7", "mixed8"}},
		{"mixed *?end", "xend", []string{"mixed5", "mixed7", "mixed8"}},
		{"mixed *?end", "abcxend", []string{"mixed4", "mixed5", "mixed7", "mixed8"}},
		{"mixed *?end", "bend", []string{"mixed5", "mixed7", "mixed8"}},
		{"mixed st?rt*end", "startend", []string{"mixed5", "mixed6", "mixed7", "mixed8"}},
		{"mixed st?rt*end", "start123end", []string{"mixed5", "mixed6", "mixed7", "mixed8"}},
		{"mixed st?rt*end", "stortend", []string{"mixed5", "mixed6", "mixed7", "mixed8"}},
		{"mixed st?rt*end", "stortxyzend", []string{"mixed5", "mixed6", "mixed7", "mixed8"}},
		{"mixed ?*?", "ab", []string{"mixed7", "mixed8"}},
		{"mixed ?*?", "abc", []string{"mixed4", "mixed7", "mixed8"}},
		{"mixed ?*?", "a123b", []string{"mixed7", "mixed8"}},
		{"mixed *?*", "a", []string{"mixed8"}},
		{"mixed *?*", "abc", []string{"mixed4", "mixed7", "mixed8"}},
		{"mixed *?*", "x", []string{"mixed8"}},
		{"exact pattern he??o", "hello", []string{"exact_pattern", "mixed1", "mixed7", "mixed8"}},
		{"exact pattern he??o", "hexxo", []string{"exact_pattern", "mixed7", "mixed8"}},
		{"normal match", "normal", []string{"mixed7", "mixed8", "normal_match"}},
		{"no match", "nomatch", []string{"mixed7", "mixed8"}},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			result := searcher.Search(tc.key)
			sortStrings(result)
			sortStrings(tc.expected)
			if !equalSlices(result, tc.expected) {
				t.Errorf("Search(%q) = %v, want %v", tc.key, result, tc.expected)
			}
		})
	}
}

func TestSearcher_MaxWildcardLimit(t *testing.T) {
	testData := map[string][]string{
		"a*b*c":   {"two_wildcards"},
		"*x*y*":   {"three_wildcards"},
		"*a*b*c*": {"four_wildcards"}, // This should fail with maxWildcard=3
		"valid":   {"normal"},
	}

	// Test with maxWildcard=3
	_, ok := NewSearcher(testData, 3)
	if ok {
		t.Error("Expected searcher creation to fail with 4 wildcards when maxWildcard=3")
	}

	// Test with maxWildcard=4
	testData2 := map[string][]string{
		"a*b*c":   {"two_wildcards"},
		"*x*y*":   {"three_wildcards"},
		"*a*b*c*": {"four_wildcards"},
		"valid":   {"normal"},
	}

	searcher2, ok2 := NewSearcher(testData2, 4)
	if !ok2 {
		t.Fatal("Failed to create searcher with maxWildcard=4")
	}

	// Verify it works correctly
	result := searcher2.Search("xaybc")
	if !contains(result, "three_wildcards") || !contains(result, "four_wildcards") {
		t.Errorf("Expected to match patterns with wildcards, got %v", result)
	}

	// Test with maxWildcard=0 (should allow unlimited wildcards)
	testData3 := map[string][]string{
		"*****":       {"five_wildcards"},
		"*a*b*c*d*e*": {"many_wildcards"},
		"********":    {"eight_wildcards"},
		"normal":      {"normal_match"},
	}

	searcher3, ok3 := NewSearcher(testData3, 0)
	if !ok3 {
		t.Fatal("Failed to create searcher with maxWildcard=0 (unlimited)")
	}

	// Verify unlimited wildcards work
	result3 := searcher3.Search("abcde")
	if !contains(result3, "five_wildcards") {
		t.Errorf("Expected to match pattern with 5 wildcards when limit is 0, got %v", result3)
	}

	result4 := searcher3.Search("xaxbxcxdxex")
	if !contains(result4, "many_wildcards") || !contains(result4, "eight_wildcards") {
		t.Errorf("Expected to match patterns with many wildcards when limit is 0, got %v", result4)
	}
}

func TestSearcher_EmptyInput(t *testing.T) {
	emptyData := map[string][]string{}

	searcher, ok := NewSearcher(emptyData, 3)
	if !ok {
		t.Fatal("Failed to create searcher with empty data")
	}

	result := searcher.Search("anything")
	if len(result) != 0 {
		t.Errorf("Expected empty result for empty searcher, got %v", result)
	}
}

func TestSearcher_MultipleMatches(t *testing.T) {
	testData := map[string][]string{
		"hello": {"exact1", "exact2"},
		"hel*":  {"prefix1"},
		"*llo":  {"suffix1"},
		"h?llo": {"single1"},
		"*":     {"any1", "any2"},
	}

	searcher, ok := NewSearcher(testData, 3)
	if !ok {
		t.Fatal("Failed to create searcher")
	}

	result := searcher.Search("hello")
	expected := []string{"exact1", "exact2", "prefix1", "suffix1", "single1", "any1", "any2"}

	sortStrings(result)
	sortStrings(expected)

	if !equalSlices(result, expected) {
		t.Errorf("Search(\"hello\") = %v, want %v", result, expected)
	}
}

// Helper functions
func equalSlices(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	sortStrings(a)
	sortStrings(b)
	return reflect.DeepEqual(a, b)
}

func sortStrings(s []string) {
	sort.Strings(s)
}

func contains(slice []string, item string) bool {
	for _, v := range slice {
		if v == item {
			return true
		}
	}
	return false
}
