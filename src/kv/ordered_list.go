package kv

import (
	"slices"
	"time"
)

type ListItem struct {
	Key   string
	Until time.Time
}

type OrderedList struct {
	items []ListItem
}

func (ordered *OrderedList) Get(index int) ListItem {
	return ordered.items[index]
}

func (ordered *OrderedList) Index(key string) int {
	for i := 0; i < len(ordered.items); i++ {
		if ordered.items[i].Key == key {
			return i
		}
	}
	return -1
}

func (ordered *OrderedList) Len() int {
	return len(ordered.items)
}

func (ordered *OrderedList) Add(item ListItem) {
	ordered.items = append(ordered.items, item)

	slices.SortFunc(ordered.items, func(a, b ListItem) int {
		if a.Until.Before(a.Until) {
			return -1
		}
		return 1
	})
}

func (ordered *OrderedList) Del(index int) {
	if index < 0 {
		return
	}
	ordered.items = slices.Delete(ordered.items, index, index)
}
