package kv

import (
	"sync"
	"time"
)

/*
Uses a ordered list and a map to achieve ttl and fast access.
Tradeoffs worst case 2x storage.
Removing items can be dragged if too many needs to be cleared on the same ttl second, to mitigate this, a chunked sub goroutines method is implemented so given enough processing power a consistant removeal is guaranteed over infinite size.

Alternatives;
1. A timer per entry.
Pros; Much simpler, Insert and delete are instant, no scan item size cant break stale removal, more space efficient.
Cons; Less generic for a data structure, is not feasible on a system with thousands or millions of real keys, a process per key is expensive in different ways.

2. A timer for closest deletion, that always tracks the closest and renewed after that one hits.
Pros; Deletion is simpler no chunking 1 process deletes the closes one/s
Cons; insert and delete still has to mak e full scan to determine the closest every time


1 is not feasible, 2 has no significant benefit over the current.
*/

type validUtil struct {
	forever bool
	until   time.Time
}

type kvItem struct {
	data  string
	until validUtil
}

type sweep struct {
	ticker  *time.Ticker
	channel chan bool
}

type KV struct {
	items   map[string]kvItem
	ordered OrderedList
	mut     sync.Mutex
	swp     sweep
}

type Setter func() (string, uint)

func CrateKV() *KV {
	kv := &KV{
		items: make(map[string]kvItem),
	}
	kv.sweeper()
	return kv
}

func (kv *KV) Destroy() {
	kv.swp.ticker.Stop()
	kv.swp.channel <- true
	kv.items = nil
}

func (kv *KV) Get(key string) (string, bool) {
	item, ok := kv.items[key]
	if !ok {
		return "", false
	}
	return item.data, true
}

func (kv *KV) Set(key string, value string) {
	kv.mut.Lock()
	until := validUtil{forever: true, until: time.Now()}
	kv.items[key] = kvItem{data: value, until: until}
	kv.mut.Unlock()
}

// O(nlogn) + O(1) with ttl else O(1)
func (kv *KV) Setter(key string, setter Setter) {
	kv.mut.Lock()
	value, ttl := setter()

	deadline := time.Now().Add(time.Second * time.Duration(ttl))
	until := validUtil{forever: false, until: deadline}
	kv.items[key] = kvItem{data: value, until: until}

	kv.ordered.Add(ListItem{Key: key, Until: deadline})
	kv.mut.Unlock()
}

// O(n)+O(1) with ttl else O(1)
func (kv *KV) Del(key string) {
	kv.mut.Lock()
	defer kv.mut.Unlock()

	item, found := kv.items[key]
	if !found {
		return
	}

	delete(kv.items, key)

	if item.until.forever {
		return
	}
	idx := kv.ordered.Index(key)
	if !found {
		return
	}
	kv.ordered.Del(idx)
}

// O(1)+O(1) index is pre-scanned
func (kv *KV) del(key string, index int) {
	kv.mut.Lock()
	defer kv.mut.Unlock()

	_, found := kv.items[key]
	if !found {
		return
	}

	delete(kv.items, key)

	kv.ordered.Del(index)
}

func (kv *KV) sweeper() {
	ticker := time.NewTicker(time.Second)
	done := make(chan bool)
	kv.swp = sweep{ticker: ticker, channel: done}

	go func() {
		for {
			select {
			case <-kv.swp.channel:
				return
			case _ = <-ticker.C:
				scanStale(kv)
			}
		}
	}()
}

// O(m) scan, realistically m is small on each scan can be as large as n on worst case
func scanStale(kv *KV) {
	now := time.Now()

	chunkSize := 50
	chunkCount := kv.ordered.Len() / chunkSize
	chunkRemainder := kv.ordered.Len() % chunkSize

	for chunkIndex := 0; chunkIndex < chunkCount; chunkIndex = chunkIndex + chunkSize {
		go removeStale(
			chunkIndex,
			chunkIndex+chunkCount,
			now,
			kv.ordered.Get,
			kv.del,
		)
	}

	if chunkRemainder != 0 {
		lastChunk := chunkSize * chunkCount
		go removeStale(
			lastChunk,
			lastChunk+chunkRemainder,
			now,
			kv.ordered.Get,
			kv.del,
		)
	}

}

func removeStale(
	start int,
	end int,
	now time.Time,
	get func(index int) ListItem,
	del func(key string, index int),
) {
	lastWasStale := true
	for i := start; i < end; i++ {

		// If last was not stale we are don't, slice is ordered by ttl dates
		if !lastWasStale {
			break
		}

		item := get(i)
		if now.After(item.Until) {
			del(item.Key, i)
		} else {
			lastWasStale = false
		}
	}
}
