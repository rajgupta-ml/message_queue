package queue

import "testing"

func TestArrayQueueFIFO(t *testing.T) {
	q := NewArrQueue()

	for i := int64(0); i < 10; i++ {
		ok := q.Enqueue(Payload{ID: i})

		if !ok {
			t.Fatalf("enqueue failed for ID %d", i)
		}
	}

	for expected := int64(0); expected < 10; expected++ {
		payload, ok := q.Dequeue()

		if !ok {
			t.Fatalf("Dequeue Failed for ID %d", expected)
		}

		if payload.ID != expected {
			t.Fatalf(
				"expected ID %d, got %d",
				expected,
				payload.ID,
			)
		}
	}
}

func TestLinkedQueueFIFO(t *testing.T) {
	q := NewLLQueue()

	for i := int64(0); i < 10; i++ {
		q.Enqueue(Payload{ID: i})
	}

	for expected := int64(0); expected < 10; expected++ {
		payload, ok := q.Dequeue()
		if !ok {
			t.Fatalf("dequeue failed for ID %d", expected)
		}

		if payload.ID != expected {
			t.Fatalf(
				"expected ID %d, got %d",
				expected,
				payload.ID,
			)
		}
	}
}
