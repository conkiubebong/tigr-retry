// Generates golden vectors for tigr_retry from patched copies of sony/gobreaker,
// cenkalti/backoff and jpillora/backoff (clock and random source made injectable).
// Run in this folder: go run .
package main

import (
	"fmt"
	"time"

	"retrygen/cenkalti"
	"retrygen/gobreaker"
	jp "retrygen/jpillora"
)

const P = 1000000007

type Lcg struct{ s uint64 }

func (r *Lcg) next() uint64 {
	r.s = (r.s*1103515245 + 12345) % 2147483648
	return r.s >> 8
}
func (r *Lcg) wide(m uint64) uint64 {
	a := r.next()
	b := r.next()
	return ((a << 23) | b) % m
}

// float53 is shared with the Tigr tests: 53 random bits scaled to (0,1).
func (r *Lcg) float53() float64 {
	a := r.next()
	b := r.next()
	c := r.next()
	m := (((a << 23) | b) << 7) | (c & 127)
	if m == 0 {
		m = 1
	}
	return float64(m) / 9007199254740992.0
}

func fold(h int64, v int64) int64 { return (h*31 + ((v+1)%P+P)%P) % P }

type fakeClock struct{ t time.Time }

func (c *fakeClock) Now() time.Time { return c.t }

var base = time.Unix(1700000000, 0)

func breakerCases() {
	type cs struct {
		maxReq             uint32
		interval, timeout  int64
		mode               int
		p1, p2             int
		steps              int
		seed               uint64
		maxgap             uint64
		psucc, maxpendings int
	}
	sec := int64(time.Second)
	cases := []cs{
		{1, 0, 5 * sec, 0, 5, 0, 20000, 1, uint64(sec), 60, 4},
		{3, 10 * sec, 20 * sec, 0, 2, 0, 20000, 2, uint64(2 * sec), 75, 8},
		{2, 0, 0, 1, 6, 50, 20000, 3, uint64(3 * sec), 45, 6},
		{5, 30 * sec, 7 * sec, 1, 10, 30, 30000, 4, uint64(sec / 2), 85, 12},
		{1, 3 * sec, 3 * sec, 0, 0, 0, 20000, 5, uint64(sec), 40, 2},
		{4, 0, 15 * sec, 1, 3, 90, 20000, 6, uint64(10 * sec), 8, 10},
	}
	for _, c := range cases {
		cur := base
		gobreaker.Now = func() time.Time { return cur }
		r := &Lcg{c.seed}
		var h int64
		var trans int64
		st := gobreaker.Settings{
			MaxRequests: c.maxReq,
			Interval:    time.Duration(c.interval),
			Timeout:     time.Duration(c.timeout),
			OnStateChange: func(name string, from, to gobreaker.State) {
				h = fold(h, int64(100+int(from)*3+int(to)))
				trans++
			},
		}
		if c.mode == 0 {
			p1 := uint32(c.p1)
			st.ReadyToTrip = func(k gobreaker.Counts) bool { return k.ConsecutiveFailures > p1 }
		} else {
			p1, p2 := uint32(c.p1), uint32(c.p2)
			st.ReadyToTrip = func(k gobreaker.Counts) bool {
				return k.Requests >= p1 && k.TotalFailures*100 >= p2*k.Requests
			}
		}
		cb := gobreaker.NewTwoStepCircuitBreaker(st)
		var pending []func(bool)
		var now uint64
		for i := 0; i < c.steps; i++ {
			a := r.next()
			if a%10 != 0 {
				now += r.wide(c.maxgap)
			}
			cur = base.Add(time.Duration(now))
			op := r.next() % 10
			switch {
			case op < 5:
				done, err := cb.Allow()
				switch err {
				case nil:
					h = fold(h, 0)
					if len(pending) < c.maxpendings {
						pending = append(pending, done)
					} else {
						done(r.next()%100 < uint64(c.psucc))
					}
				case gobreaker.ErrOpenState:
					h = fold(h, -1)
				case gobreaker.ErrTooManyRequests:
					h = fold(h, -2)
				}
			case op < 9:
				if len(pending) > 0 {
					idx := int(r.next() % uint64(len(pending)))
					d := pending[idx]
					pending = append(pending[:idx], pending[idx+1:]...)
					d(r.next()%100 < uint64(c.psucc))
				}
			default:
			}
			h = fold(h, int64(cb.State()))
			k := cb.Counts()
			h = fold(h, int64(k.Requests))
			h = fold(h, int64(k.TotalSuccesses))
			h = fold(h, int64(k.TotalFailures))
			h = fold(h, int64(k.ConsecutiveSuccesses))
			h = fold(h, int64(k.ConsecutiveFailures))
		}
		fmt.Printf("    [%d, %d, %d, %d, %d, %d, %d, %d, %d, %d, %d, %d, %d],\n", c.maxReq, c.interval, c.timeout, c.mode, c.p1, c.p2, c.steps, c.seed, c.maxgap, c.psucc, c.maxpendings, h, trans)
	}
}

func cenkaltiCases() {
	type cs struct {
		initial    int64
		factor     float64
		mult       float64
		maxInt     int64
		maxElapsed int64
		steps      int
		seed       uint64
		maxgap     uint64
	}
	ms := int64(time.Millisecond)
	sec := int64(time.Second)
	cases := []cs{
		{500 * ms, 0.5, 1.5, 60 * sec, 15 * 60 * sec, 20000, 1, uint64(20 * sec)},
		{100 * ms, 0.0, 2.0, 10 * sec, 0, 20000, 2, uint64(sec)},
		{250 * ms, 0.1, 1.1, 5 * sec, 30 * sec, 20000, 3, uint64(2 * sec)},
		{1, 0.9, 3.0, 1000000, 0, 20000, 4, uint64(100)},
		{2 * sec, 0.25, 1.7, 90 * sec, 600 * sec, 20000, 5, uint64(30 * sec)},
	}
	for _, c := range cases {
		clk := &fakeClock{base}
		r := &Lcg{c.seed}
		backoff.Rand = r.float53
		b := backoff.NewExponentialBackOff(
			backoff.WithInitialInterval(time.Duration(c.initial)),
			backoff.WithRandomizationFactor(c.factor),
			backoff.WithMultiplier(c.mult),
			backoff.WithMaxInterval(time.Duration(c.maxInt)),
			backoff.WithMaxElapsedTime(time.Duration(c.maxElapsed)),
			backoff.WithClockProvider(clk),
		)
		var h int64
		var now uint64
		for i := 0; i < c.steps; i++ {
			op := r.next() % 12
			now += r.wide(c.maxgap)
			clk.t = base.Add(time.Duration(now))
			if op == 0 {
				b.Reset()
				h = fold(h, 7)
				continue
			}
			v := b.NextBackOff()
			h = fold(h, int64(v))
		}
		fmt.Printf("    [%d, %v, %v, %d, %d, %d, %d, %d, %d],\n", c.initial, ff(c.factor), ff(c.mult), c.maxInt, c.maxElapsed, c.steps, c.seed, c.maxgap, h)
	}
}

func jpilloraCases() {
	type cs struct {
		min, max int64
		factor   float64
		jitter   bool
		steps    int
		seed     uint64
	}
	ms := int64(time.Millisecond)
	sec := int64(time.Second)
	cases := []cs{
		{100 * ms, 10 * sec, 2.0, false, 5000, 1},
		{100 * ms, 10 * sec, 2.0, true, 5000, 2},
		{0, 0, 0.0, true, 5000, 3},
		{10 * ms, 60 * sec, 1.5, false, 5000, 4},
		{10 * ms, 60 * sec, 3.0, true, 5000, 5},
		{sec, sec / 2, 2.0, false, 2000, 6},
		{1, 4000000000000000000, 10.0, false, 5000, 7},
		{5 * ms, 30 * sec, 1.3, true, 5000, 8},
	}
	for _, c := range cases {
		r := &Lcg{c.seed}
		jp.Rand = r.float53
		b := &jp.Backoff{Min: time.Duration(c.min), Max: time.Duration(c.max), Factor: c.factor, Jitter: c.jitter}
		var h int64
		for i := 0; i < c.steps; i++ {
			op := r.next() % 10
			switch {
			case op < 6:
				h = fold(h, int64(b.Duration()))
			case op == 6:
				b.Reset()
				h = fold(h, 7)
			default:
				h = fold(h, int64(b.ForAttempt(float64(r.next()%100))))
			}
		}
		fmt.Printf("    [%d, %d, %v, %d, %d, %d, %d],\n", c.min, c.max, ff(c.factor), b2i(c.jitter), c.steps, c.seed, h)
	}
}

func b2i(b bool) int {
	if b {
		return 1
	}
	return 0
}

func ff(f float64) string {
	s := fmt.Sprintf("%v", f)
	for _, ch := range s {
		if ch == '.' || ch == 'e' {
			return s
		}
	}
	return s + ".0"
}

func main() {
	fmt.Println("BREAKER")
	breakerCases()
	fmt.Println("CENKALTI")
	cenkaltiCases()
	fmt.Println("JPILLORA")
	jpilloraCases()
}
