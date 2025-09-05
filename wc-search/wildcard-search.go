package wc_search

import (
	"main/set"
	"strings"
)

const (
	wc        = '*'
	swc       = '?'
	wcString  = "*"
	swcString = "?"
)

type wildcardSearch[T any] struct {
	nonWildcard map[string][]T
	root        *node[T]
	maxWildcard int
}

func newWildcardSearch[T any](input map[string][]T, maxWildcard int) (wildcardSearch[T], bool) {
	ws := wildcardSearch[T]{
		nonWildcard: make(map[string][]T),
		root:        newNode[T](false),
		maxWildcard: maxWildcard,
	}
	for k, v := range input {
		if !ws.Insert(k, v...) {
			return wildcardSearch[T]{}, false
		}
	}
	return ws, true
}

type node[T any] struct {
	isWildcard bool
	values     []T
	children   map[rune]*node[T]
}

func newNode[T any](isWildcard bool) *node[T] {
	return &node[T]{
		isWildcard: isWildcard,
		children:   make(map[rune]*node[T]),
	}
}

func (ws wildcardSearch[T]) Insert(key string, values ...T) (inserted bool) {
	numWildcards := strings.Count(key, wcString)
	if ws.maxWildcard > 0 && numWildcards > ws.maxWildcard {
		return false
	}

	hasWildcards := (numWildcards + strings.Count(key, swcString)) > 0
	if !hasWildcards {
		ws.nonWildcard[key] = values
		return true
	}

	current := ws.root
	for _, char := range key {
		child := current.children[char]
		if child == nil {
			newChild := newNode[T](char == wc)
			current.children[char] = newChild
			child = newChild
		}
		current = child
	}
	current.values = append(current.values, values...)
	return true
}

func (ws wildcardSearch[T]) Search(key string) (values []T) {
	if noWcVals, ok := ws.nonWildcard[key]; ok {
		values = noWcVals
	}
	keyRunes := []rune(key)

	matchingNodes := set.NewSet[*node[T]]()
	jobStack := searchJobStack[T]{}
	jobStack.Push(ws.root, 0)
	for pos, currNode := range jobStack.Exhaust() {
		if pos == len(keyRunes) {
			matchingNodes.Add(currNode)
			if next := currNode.children[wc]; next != nil {
				matchingNodes.Add(next)
			}
			continue
		}
		if currNode.isWildcard {
			matchingNodes.Add(currNode)
			if len(currNode.children) > 0 {
				jobStack.Push(currNode, pos+1)
			}
		}
		if nextCharNode := currNode.children[keyRunes[pos]]; nextCharNode != nil {
			jobStack.Push(nextCharNode, pos+1)
		}
		if nextSWCNode := currNode.children[swc]; nextSWCNode != nil {
			jobStack.Push(nextSWCNode, pos+1)
		}
		if nextWCNode := currNode.children[wc]; nextWCNode != nil {
			jobStack.Push(nextWCNode, pos)
		}
	}

	for n := range matchingNodes {
		values = append(values, n.values...)
	}
	return values
}
