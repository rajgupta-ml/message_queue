package queue

type Payload struct {
	ID        int64
	Message   string
	CreatedAt string
	Retries   int8
}
