package fairqueue

import (
	"errors"

	"github.com/livepo/fairqueue/internal/scheduler"
)

// wrapperTask 只是一个简单的 Task 实现，方便示例使用（可选）
type wrapperTask struct {
	id   string
	size int
}

func (w *wrapperTask) ID() string { return w.id }
func (w *wrapperTask) Size() int  { return w.size }

// FairQueue 对外暴露的结构体
type FairQueue struct {
	sched scheduler.Scheduler
}

// New 创建一个 FairQueue 实例
func New(opts Options) (*FairQueue, error) {
	s := opts.Strategy
	if s == "" {
		s = "drr"
	}

	switch s {
	case "drr":
		sched := scheduler.NewDRRScheduler()
		return &FairQueue{sched: sched}, nil
	default:
		return nil, errors.New("unsupported strategy")
	}
}

// AddQueue 增加逻辑队列
func (f *FairQueue) AddQueue(queueID string, weight int) {
	f.sched.AddQueue(queueID, weight)
}

// RemoveQueue 删除逻辑队列
func (f *FairQueue) RemoveQueue(queueID string) {
	f.sched.RemoveQueue(queueID)
}

// Enqueue 入队
func (f *FairQueue) Enqueue(queueID string, id string, size int) error {
	t := &wrapperTask{id: id, size: size}
	return f.sched.Enqueue(queueID, t)
}

// EnqueueTask 允许用户传入自定义 Task
func (f *FairQueue) EnqueueTask(queueID string, t scheduler.Task) error {
	return f.sched.Enqueue(queueID, t)
}

// Dequeue 出队
func (f *FairQueue) Dequeue() (scheduler.Task, string, error) {
	return f.sched.Dequeue()
}

// QueueStats 返回队列长度信息
func (f *FairQueue) QueueStats() map[string]int {
	return f.sched.QueueStats()
}
