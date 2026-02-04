package models

import "sync"

type ctxKey struct{}

var AggregatorKey = ctxKey{}

type Shard struct {
	data map[string]Stock
	sync.RWMutex
}

func (sh *Shard) Set(stock Stock) {
	sh.RWMutex.Lock()
	sh.data[stock.Symbol] = stock
	sh.RWMutex.Unlock()
}

func (sh *Shard) Get(symbol string) Stock {
	sh.RWMutex.RLock()
	defer sh.RWMutex.RUnlock()
	return sh.data[symbol]
}

type Aggregator struct {
	shards []*Shard
}

func (agg *Aggregator) Insert(index uint32, stock *Stock) {
	s := agg.shards[index]
	s.Set(*stock)
}

func (agg *Aggregator) Get(index uint32, symbol string) Stock {
	return agg.shards[index].Get(symbol)
}

func NewAggregator(size uint32) *Aggregator {
	agg := &Aggregator{make([]*Shard, size)}
	for i := range size {
		agg.shards[i] = &Shard{
			data: make(map[string]Stock),
		}
	}
	return agg
}
