package isaacus

import (
	"context"
	"errors"
	"io"
	"net/http/httptrace"
	"sync"
	"time"
)

// Timeout sets a limit for each phase of a request. Each limit is on how long that
// phase may go without progress, not on the request as a whole, so a response that
// keeps arriving is never cut off. A limit of 0 is no limit. To limit the whole
// call, retries included, give it a context with a deadline.
type Timeout struct {
	// Connect limits making a connection: the DNS lookup and TCP connect together,
	// then the TLS handshake.
	Connect time.Duration
	// Read limits each wait for data of the response.
	Read time.Duration
	// Write limits each wait to send data of the request.
	Write time.Duration
	// Pool limits the wait for a free connection.
	Pool time.Duration
}

// NewTimeout returns a Timeout with every limit set to d.
func NewTimeout(d time.Duration) Timeout { return Timeout{Connect: d, Read: d, Write: d, Pool: d} }

var errPhaseTimeout = errors.New("no progress within the time limit")

type phase uint8

const (
	phaseIdle phase = iota
	phasePool
	phaseConnect
	phaseWrite
	phaseRead
)

// phaseTimer cancels a request when its current phase goes over the limit.
type phaseTimer struct {
	limits Timeout
	cancel context.CancelCauseFunc

	mu    sync.Mutex
	phase phase
	gen   uint64
	timer *time.Timer
}

func (p *phaseTimer) enter(next phase) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.enterLocked(next)
}

// advance enters next only from one of the given phases. The transport may report
// a connection attempt after the request was given another connection.
func (p *phaseTimer) advance(next phase, from ...phase) {
	p.mu.Lock()
	defer p.mu.Unlock()
	for _, f := range from {
		if p.phase == f {
			p.enterLocked(next)
			return
		}
	}
}

func (p *phaseTimer) enterLocked(next phase) {
	p.phase = next
	p.gen++
	if p.timer != nil {
		p.timer.Stop()
		p.timer = nil
	}
	var limit time.Duration
	switch next {
	case phasePool:
		limit = p.limits.Pool
	case phaseConnect:
		limit = p.limits.Connect
	case phaseWrite:
		limit = p.limits.Write
	case phaseRead:
		limit = p.limits.Read
	}
	if limit <= 0 {
		return
	}
	gen := p.gen
	p.timer = time.AfterFunc(limit, func() {
		p.mu.Lock()
		expired := p.gen == gen
		p.mu.Unlock()
		if expired {
			p.cancel(errPhaseTimeout)
		}
	})
}

func (p *phaseTimer) trace() *httptrace.ClientTrace {
	return &httptrace.ClientTrace{
		GetConn:              func(string) { p.enter(phasePool) },
		DNSStart:             func(httptrace.DNSStartInfo) { p.advance(phaseConnect, phasePool) },
		ConnectStart:         func(string, string) { p.advance(phaseConnect, phasePool) },
		TLSHandshakeStart:    func() { p.advance(phaseConnect, phasePool, phaseConnect) },
		GotConn:              func(httptrace.GotConnInfo) { p.enter(phaseWrite) },
		WroteRequest:         func(httptrace.WroteRequestInfo) { p.advance(phaseRead, phaseWrite) },
		GotFirstResponseByte: func() { p.advance(phaseRead, phaseWrite, phaseRead) },
	}
}

// requestBody restarts the write limit each time the transport takes more data.
type requestBody struct {
	io.Reader
	timer *phaseTimer
}

func (b *requestBody) Read(p []byte) (int, error) {
	b.timer.advance(phaseWrite, phaseWrite)
	return b.Reader.Read(p)
}

func (b *requestBody) Close() error { return nil }
