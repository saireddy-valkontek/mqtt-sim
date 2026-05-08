package metrics

import (
	"fmt"
	"sync/atomic"
	"time"
)

type Metrics struct {
	Published int64
	Failed int64

    IntentionalDisconnects int64
    UnexpectedDisconnects int64

    IntentionalReconnects int64
    UnexpectedReconnects int64

	Bursts int64
	LatencySpikes int64

	ActiveConnections int64
}

func (m *Metrics) IncPublished() {
	atomic.AddInt64(&m.Published, 1)
}

func (m *Metrics) IncFailed() {
	atomic.AddInt64(&m.Failed, 1)
}

func (m *Metrics) IncBurst() {
	atomic.AddInt64(&m.Bursts, 1)
}

func (m *Metrics) IncLatencySpike() {
	atomic.AddInt64(&m.LatencySpikes, 1)
}

func (m *Metrics) IncIntentionalDisconnect() {
	atomic.AddInt64(&m.IntentionalDisconnects, 1)
}

func (m *Metrics) IncUnexpectedDisconnect() {
	atomic.AddInt64(&m.UnexpectedDisconnects, 1)
}

func (m *Metrics) IncIntentionalReconnect() {
	atomic.AddInt64(&m.IntentionalReconnects, 1)
}

func (m *Metrics) IncUnexpectedReconnect() {
	atomic.AddInt64(&m.UnexpectedReconnects, 1)
}

func (m *Metrics) IncActiveConnections() {
	atomic.AddInt64(&m.ActiveConnections, 1)
}

func (m *Metrics) DecActiveConnections() {
	atomic.AddInt64(&m.ActiveConnections, -1)
}


func (m *Metrics) StartPrinter() {

	go func() {

		for {

			time.Sleep(1 * time.Second)

			fmt.Printf(
				"\npub=%d fail=%d intentionalDisc=%d realDisc=%d intentionalRec=%d realRec=%d burst=%d latency=%d active=%d\n",

				atomic.LoadInt64(&m.Published),
				atomic.LoadInt64(&m.Failed),

				atomic.LoadInt64(&m.IntentionalDisconnects),
				atomic.LoadInt64(&m.UnexpectedDisconnects),

				atomic.LoadInt64(&m.IntentionalReconnects),
				atomic.LoadInt64(&m.UnexpectedReconnects),

				atomic.LoadInt64(&m.Bursts),
				atomic.LoadInt64(&m.LatencySpikes),

				atomic.LoadInt64(&m.ActiveConnections),
			)

			atomic.StoreInt64(&m.Published, 0)
			atomic.StoreInt64(&m.Failed, 0)

			atomic.StoreInt64(&m.IntentionalDisconnects, 0)
			atomic.StoreInt64(&m.UnexpectedDisconnects, 0)

			atomic.StoreInt64(&m.IntentionalReconnects, 0)
			atomic.StoreInt64(&m.UnexpectedReconnects, 0)

			atomic.StoreInt64(&m.Bursts, 0)
			atomic.StoreInt64(&m.LatencySpikes, 0)
		}
	}()
}