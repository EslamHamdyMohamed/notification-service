package worker

import "sync"

type Pool struct {
	wg sync.WaitGroup
}

func NewPool(workerCount int, job func()) *Pool {
	p := &Pool{}

	for i := 0; i < workerCount; i++ {
		p.wg.Add(1)
		go func() {
			defer p.wg.Done()
			job()
		}()
	}

	return p
}

func (p *Pool) Wait() {
	p.wg.Wait()
}
