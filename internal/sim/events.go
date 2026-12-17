package sim

import "container/heap"

type eventKind int

const (
	evArrival eventKind = iota
	evServiceEnd
)

type event struct {
	at      float64 // minuto en que ocurre
	seq     uint64  // desempate: a igual tiempo, primero el que se agendó antes
	kind    eventKind
	patient int
}

// eventQueue es un min-heap por tiempo. El seq hace que la simulación sea
// determinista aunque dos eventos caigan en el mismo instante.
type eventQueue []event

func (q eventQueue) Len() int { return len(q) }
func (q eventQueue) Less(i, j int) bool {
	if q[i].at != q[j].at {
		return q[i].at < q[j].at
	}
	return q[i].seq < q[j].seq
}
func (q eventQueue) Swap(i, j int) { q[i], q[j] = q[j], q[i] }
func (q *eventQueue) Push(x any)   { *q = append(*q, x.(event)) }
func (q *eventQueue) Pop() any {
	old := *q
	n := len(old)
	e := old[n-1]
	*q = old[:n-1]
	return e
}

type scheduler struct {
	q   eventQueue
	seq uint64
}

func (s *scheduler) schedule(at float64, kind eventKind, patient int) {
	s.seq++
	heap.Push(&s.q, event{at: at, seq: s.seq, kind: kind, patient: patient})
}

func (s *scheduler) next() (event, bool) {
	if len(s.q) == 0 {
		return event{}, false
	}
	return heap.Pop(&s.q).(event), true
}
