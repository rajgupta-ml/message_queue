package queue

type Node struct {
	payload Payload
	next    *Node
}

type LinkedQueue struct {
	head *Node
	tail *Node
	size int
}

func NewLLQueue() *LinkedQueue {
	return &LinkedQueue{}
}

func (q *LinkedQueue) Enqueue(payload Payload) bool {
	node := &Node{
		payload: payload,
	}

	if q.tail == nil {
		q.head = node
		q.tail = node
		q.size = 1
		return true
	}

	q.tail.next = node
	q.tail = node
	q.size++
	return true

}
func (q *LinkedQueue) Dequeue() (Payload, bool) {
	if q.head == nil {
		return Payload{}, false
	}

	node := q.head
	q.head = node.next
	q.size--

	if q.head == nil {
		q.tail = nil
	}

	return node.payload, true
}

func (q *LinkedQueue) Len() int {
	return q.size
}
