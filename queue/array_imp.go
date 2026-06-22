package queue

type Queue struct {
	items [1024]Payload
	head  int
	tail  int
	size  int
}

func NewArrQueue() *Queue {
	return &Queue{}
}

func (q *Queue) Enqueue(payload Payload) bool {
	if q.size == len(q.items) {
		return false
	}

	q.items[q.tail] = payload
	q.tail = (q.tail + 1) % len(q.items)
	q.size++
	return true
}

func (q *Queue) Dequeue() (Payload, bool) {
	if q.size == 0 {
		return Payload{}, false
	}

	payload := q.items[q.head]
	q.items[q.head] = Payload{}
	q.head = (q.head + 1) % len(q.items)
	q.size--

	return payload, true
}

func (q *Queue) Len() int {
	return q.size
}
