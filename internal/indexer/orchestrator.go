package indexer

import (
	"context"
	"sync"
)

type Orchestrator struct {
	indexers []Indexer
}

func NewOrchestrator(indexers ...Indexer) *Orchestrator {
	return &Orchestrator{
		indexers: indexers,
	}
}

func (o *Orchestrator) Start(ctx context.Context) {
	var wg sync.WaitGroup
	for _, idx := range o.indexers {
		wg.Add(1)
		go func(i Indexer) {
			defer wg.Done()
			i.Start(ctx)
		}(idx)
	}
	wg.Wait()
}
