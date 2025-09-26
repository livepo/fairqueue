package scheduler

// Task 是入队任务的接口。Size 用于 DRR 算法的 deficit 比较。
type Task interface {
	ID() string
	Size() int
}

// Scheduler 是调度器核心接口。
type Scheduler interface {
	AddQueue(queueID string, weight int)
	RemoveQueue(queueID string)
	Enqueue(queueID string, t Task) error
	Dequeue() (Task, string, error)
	QueueStats() map[string]int
}
