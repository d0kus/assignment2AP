package worker

import (
	"log"
	"time"
)

type Worker struct {
	interval    time.Duration
	getRequests func() int64
	getKeys     func() int
	stop        chan struct{}
	done        chan struct{}
}

func NewWorker(interval time.Duration, getRequests func() int64, getKeys func() int) *Worker {
	return &Worker{
		interval:    interval,
		getRequests: getRequests,
		getKeys:     getKeys,
		stop:        make(chan struct{}),
		done:        make(chan struct{}),
	}
}

func (w *Worker) Start() {
	go func() {
		defer close(w.done)
		ticker := time.NewTicker(w.interval)
		defer ticker.Stop()
		for {
			select {
			case <-ticker.C:
				log.Printf("stats request=%d keys=%d", w.getRequests(), w.getKeys())
			case <-w.stop:
				log.Println("worker stopped")
				return
			}
		}
	}()
}

func (w *Worker) Stop() {
	close(w.stop)
	<-w.done
}
