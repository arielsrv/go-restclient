package main

import (
	"cmp"
	"fmt"
	"iter"
	"os"
	"slices"
)

type List[T cmp.Ordered] struct {
	sorting Sorting[T]
	items   []T
}

func NewList[T cmp.Ordered](items []T) *List[T] {
	return &List[T]{
		items:   items,
		sorting: &QuickSort[T]{},
	}
}

func (r *List[T]) Sorting(sort Sorting[T]) {
	r.sorting = sort
}

func (r *List[T]) Sort() {
	r.sorting.Sort(r.items)
}

func (r *List[T]) All() iter.Seq[T] {
	return func(yield func(T) bool) {
		for i := range r.items {
			if !yield(r.items[i]) {
				return
			}
		}
	}
}

type Sorting[T cmp.Ordered] interface {
	Sort(items []T)
}

type QuickSort[T cmp.Ordered] struct{}

func (r QuickSort[T]) Sort(items []T) {
	slices.Sort(items)
}

type MergeSort[T cmp.Ordered] struct{}

func (r MergeSort[T]) Sort(items []T) {
	slices.Sort(items)
}

func main() {
	if err := run(); err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
}

func run() error {
	numbers := NewList[int]([]int{5, 2, 8, 1, 9, 3, 6, 4, 7})
	numbers.Sorting(&MergeSort[int]{})
	numbers.Sort()

	sorted := slices.Collect(numbers.All())
	for _, item := range sorted {
		fmt.Println(item) // Output: 1 2 3 4 5 6 7 8 9
	}

	if !slices.IsSorted(sorted) {
		return fmt.Errorf("list is not sorted: %v", sorted)
	}

	return nil
}
