package wc_search

import (
	"fmt"
	"testing"
)

func BenchmarkSearcher_ExactMatch(b *testing.B) {
	sizes := []int{10, 100, 1000, 10000}

	for _, size := range sizes {
		b.Run(fmt.Sprintf("size_%d", size), func(b *testing.B) {
			data := make(map[string][]string)
			for i := 0; i < size; i++ {
				key := fmt.Sprintf("key_%d", i)
				data[key] = []string{fmt.Sprintf("value_%d", i)}
			}

			searcher, ok := NewSearcher(data, 3)
			if !ok {
				b.Fatal("Failed to create searcher")
			}

			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				_ = searcher.Search("key_50")
			}
		})
	}
}

func BenchmarkSearcher_SingleCharWildcard(b *testing.B) {
	sizes := []int{10, 100, 1000}

	for _, size := range sizes {
		b.Run(fmt.Sprintf("size_%d", size), func(b *testing.B) {
			data := make(map[string][]string)
			for i := 0; i < size; i++ {
				key := fmt.Sprintf("key?%d", i)
				data[key] = []string{fmt.Sprintf("value_%d", i)}
			}

			searcher, ok := NewSearcher(data, 3)
			if !ok {
				b.Fatal("Failed to create searcher")
			}

			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				_ = searcher.Search("keyA50")
			}
		})
	}
}

func BenchmarkSearcher_MultiCharWildcard(b *testing.B) {
	sizes := []int{10, 100, 1000}

	for _, size := range sizes {
		b.Run(fmt.Sprintf("size_%d", size), func(b *testing.B) {
			data := make(map[string][]string)
			for i := 0; i < size; i++ {
				key := fmt.Sprintf("prefix_%d_*", i)
				data[key] = []string{fmt.Sprintf("value_%d", i)}
			}

			searcher, ok := NewSearcher(data, 3)
			if !ok {
				b.Fatal("Failed to create searcher")
			}

			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				_ = searcher.Search("prefix_50_suffix")
			}
		})
	}
}

func BenchmarkSearcher_MixedWildcards(b *testing.B) {
	data := map[string][]string{
		"h?llo*":  {"match1"},
		"*world":  {"match2"},
		"foo*bar": {"match3"},
		"?test*":  {"match4"},
		"*end?":   {"match5"},
		"a?b*c":   {"match6"},
		"*":       {"match7"},
		"???":     {"match8"},
		"normal":  {"match9"},
		"another": {"match10"},
	}

	searcher, ok := NewSearcher(data, 3)
	if !ok {
		b.Fatal("Failed to create searcher")
	}

	testCases := []struct {
		name  string
		query string
	}{
		{"exact", "normal"},
		{"prefix_wildcard", "helloworld"},
		{"suffix_wildcard", "myworld"},
		{"mixed_wildcard", "fooXYZbar"},
		{"single_char", "abc"},
		{"multi_match", "hello"},
	}

	for _, tc := range testCases {
		b.Run(tc.name, func(b *testing.B) {
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				_ = searcher.Search(tc.query)
			}
		})
	}
}

func BenchmarkSearcher_Construction(b *testing.B) {
	sizes := []int{10, 100, 1000, 10000}

	for _, size := range sizes {
		b.Run(fmt.Sprintf("size_%d", size), func(b *testing.B) {
			data := make(map[string][]string)
			for i := 0; i < size; i++ {
				if i%4 == 0 {
					data[fmt.Sprintf("prefix_%d_*", i)] = []string{fmt.Sprintf("value_%d", i)}
				} else if i%4 == 1 {
					data[fmt.Sprintf("*_suffix_%d", i)] = []string{fmt.Sprintf("value_%d", i)}
				} else if i%4 == 2 {
					data[fmt.Sprintf("key?%d", i)] = []string{fmt.Sprintf("value_%d", i)}
				} else {
					data[fmt.Sprintf("key_%d", i)] = []string{fmt.Sprintf("value_%d", i)}
				}
			}

			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				_, _ = NewSearcher(data, 3)
			}
		})
	}
}

func BenchmarkSearcher_WorstCase(b *testing.B) {
	data := map[string][]string{
		"*":     {"match1"},
		"**":    {"match2"},
		"***":   {"match3"},
		"*a*":   {"match4"},
		"*b*":   {"match5"},
		"*c*":   {"match6"},
		"?*?":   {"match7"},
		"*?*":   {"match8"},
		"a*b*c": {"match9"},
		"*x*y*": {"match10"},
	}

	searcher, ok := NewSearcher(data, 3)
	if !ok {
		b.Fatal("Failed to create searcher")
	}

	queries := []string{
		"abcdefghijklmnop",
		"short",
		"x",
		"averagelengthstring",
		"verylongstringwithmanycharacters",
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = searcher.Search(queries[i%len(queries)])
	}
}

func BenchmarkSearcher_LargeDataset(b *testing.B) {
	data := make(map[string][]string)

	// Mix of different pattern types
	for i := 0; i < 1000; i++ {
		switch i % 10 {
		case 0:
			data[fmt.Sprintf("exact_%d", i)] = []string{fmt.Sprintf("value_%d", i)}
		case 1:
			data[fmt.Sprintf("prefix_%d_*", i)] = []string{fmt.Sprintf("value_%d", i)}
		case 2:
			data[fmt.Sprintf("*_suffix_%d", i)] = []string{fmt.Sprintf("value_%d", i)}
		case 3:
			data[fmt.Sprintf("middle_*_%d", i)] = []string{fmt.Sprintf("value_%d", i)}
		case 4:
			data[fmt.Sprintf("key?%d", i)] = []string{fmt.Sprintf("value_%d", i)}
		case 5:
			data[fmt.Sprintf("?key%d", i)] = []string{fmt.Sprintf("value_%d", i)}
		case 6:
			data[fmt.Sprintf("k?y%d", i)] = []string{fmt.Sprintf("value_%d", i)}
		case 7:
			data[fmt.Sprintf("a*b*%d", i)] = []string{fmt.Sprintf("value_%d", i)}
		case 8:
			data[fmt.Sprintf("?*%d", i)] = []string{fmt.Sprintf("value_%d", i)}
		case 9:
			data[fmt.Sprintf("*?%d", i)] = []string{fmt.Sprintf("value_%d", i)}
		}
	}

	searcher, ok := NewSearcher(data, 3)
	if !ok {
		b.Fatal("Failed to create searcher")
	}

	queries := []string{
		"exact_100",
		"prefix_200_something",
		"something_suffix_300",
		"middle_test_400",
		"keyA500",
		"Xkey600",
		"kXy700",
		"aXbY800",
		"Xtest900",
		"testX100",
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = searcher.Search(queries[i%len(queries)])
	}
}

func BenchmarkSearcher_NoMatches(b *testing.B) {
	data := map[string][]string{
		"specific":  {"value1"},
		"another":   {"value2"},
		"different": {"value3"},
	}

	searcher, ok := NewSearcher(data, 3)
	if !ok {
		b.Fatal("Failed to create searcher")
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = searcher.Search("nonexistent")
	}
}

func BenchmarkSearcher_ManyMatches(b *testing.B) {
	data := map[string][]string{
		"*":   {"match1", "match2"},
		"a*":  {"match3", "match4"},
		"*b":  {"match5", "match6"},
		"a*b": {"match7", "match8"},
		"?ab": {"match9", "match10"},
		"a?b": {"match11", "match12"},
		"ab?": {"match13", "match14"},
		"???": {"match15", "match16"},
	}

	searcher, ok := NewSearcher(data, 3)
	if !ok {
		b.Fatal("Failed to create searcher")
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = searcher.Search("aab")
	}
}
