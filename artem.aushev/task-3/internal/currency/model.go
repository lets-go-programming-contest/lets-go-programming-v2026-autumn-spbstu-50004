package currency

import (
	"cmp"
	"slices"

	"task-3/internal/xmlreader"
)

func SortByValueDesc(items []xmlreader.RateItem) {
	slices.SortFunc(items, func(first, second xmlreader.RateItem) int {
		return cmp.Compare(second.Value, first.Value)
	})
}
