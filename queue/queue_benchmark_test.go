package queue

import "testing"

var benchmarkPayloadSink Payload
var benchmarkQueueSink any
var ArrayQueueCapacity = 1024

func testPayload() Payload {
	return Payload{
		ID:        1,
		Message:   "hello",
		CreatedAt: "2026-06-22T12:00:00Z",
		Retries:   0,
	}
}

func BenchmarkArrayQueueEnqueueDequeue(b *testing.B) {
	q := NewArrQueue()
	payload := testPayload()

	b.ReportAllocs()
	b.ResetTimer()

	for i := 0; i < b.N; i++ {
		if !q.Enqueue(payload) {
			b.Fatal("enqueue failed")
		}

		result, ok := q.Dequeue()
		if !ok {
			b.Fatal("dequeue failed")
		}

		benchmarkPayloadSink = result
	}
}

func BenchmarkLinkedQueueEnqueueDequeue(b *testing.B) {
	q := NewLLQueue()
	payload := testPayload()

	b.ReportAllocs()
	b.ResetTimer()

	for i := 0; i < b.N; i++ {
		q.Enqueue(payload)

		result, ok := q.Dequeue()
		if !ok {
			b.Fatal("dequeue failed")
		}

		benchmarkPayloadSink = result
	}
}

func BenchmarkArrayQueueFillAndDrain(b *testing.B) {
	payload := testPayload()

	b.ReportAllocs()

	for i := 0; i < b.N; i++ {
		q := NewArrQueue()

		for j := 0; j < ArrayQueueCapacity; j++ {
			if !q.Enqueue(payload) {
				b.Fatal("enqueue failed")
			}
		}

		for j := 0; j < ArrayQueueCapacity; j++ {
			result, ok := q.Dequeue()
			if !ok {
				b.Fatal("dequeue failed")
			}

			benchmarkPayloadSink = result
		}
	}
}

func BenchmarkLinkedQueueFillAndDrain(b *testing.B) {
	payload := testPayload()

	b.ReportAllocs()

	for i := 0; i < b.N; i++ {
		q := NewLLQueue()

		for j := 0; j < ArrayQueueCapacity; j++ {
			q.Enqueue(payload)
		}

		for j := 0; j < ArrayQueueCapacity; j++ {
			result, ok := q.Dequeue()
			if !ok {
				b.Fatal("dequeue failed")
			}

			benchmarkPayloadSink = result
		}
	}
}
