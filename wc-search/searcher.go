package wc_search

type Searcher[T any] interface {
	Search(key string) []T
}

func NewSearcher[T any](input map[string][]T, maxWildcard int) (Searcher[T], bool) {
	return newWildcardSearch(input, maxWildcard)
}
