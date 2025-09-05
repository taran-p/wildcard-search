package wc_search

import "iter"

type searchJob[T any] struct {
	node *node[T]
	pos  int
}

type searchJobStack[T any] struct {
	sl []searchJob[T]
}

func (s *searchJobStack[T]) Push(node *node[T], pos int) {
	s.sl = append(s.sl, searchJob[T]{node, pos})
}

func (s *searchJobStack[T]) Pop() (*node[T], int) {
	l := len(s.sl)
	if l == 0 {
		return nil, 0
	}
	job := s.sl[l-1]
	s.sl = s.sl[:l-1]
	return job.node, job.pos
}

func (s *searchJobStack[T]) Len() int {
	return len(s.sl)
}

func (s *searchJobStack[T]) Exhaust() iter.Seq2[int, *node[T]] {
	return func(yield func(int, *node[T]) bool) {
		for s.Len() > 0 {
			n, pos := s.Pop()
			if !yield(pos, n) {
				return
			}
		}
	}
}
