package scheduler

import (
	"errors"
	"sync"
)

// drrScheduler 是一个简单的 Deficit Round Robin 实现，满足 Scheduler 接口
type drrScheduler struct {
	mu      sync.Mutex
	queues  []*queueData
	qmap    map[string]*queueData
	current int
}

// NewDRRScheduler 创建一个 DRR 调度器实例
func NewDRRScheduler() Scheduler {
	return &drrScheduler{
		queues: make([]*queueData, 0),
		qmap:   make(map[string]*queueData),
	}
}

func (d *drrScheduler) AddQueue(queueID string, weight int) {
	if weight <= 0 {
		weight = 1
	}

	d.mu.Lock()
	defer d.mu.Unlock()
	if _, ok := d.qmap[queueID]; ok {
		return
	}
	q := newQueue(queueID, weight)
	d.queues = append(d.queues, q)
	d.qmap[queueID] = q
}

func (d *drrScheduler) RemoveQueue(queueID string) {
	d.mu.Lock()
	defer d.mu.Unlock()
	q, ok := d.qmap[queueID]
	if !ok {
		return
	}
	delete(d.qmap, queueID)
	for i, v := range d.queues {
		if v == q {
			d.queues = append(d.queues[:i], d.queues[i+1:]...)
			if d.current >= i && d.current > 0 {
				d.current--
			}
			break
		}
	}
}

func (d *drrScheduler) Enqueue(queueID string, t Task) error {
	d.mu.Lock()
	q, ok := d.qmap[queueID]
	d.mu.Unlock()
	if !ok {
		return errors.New("queue not found")
	}
	q.Push(t)
	return nil
}

func (d *drrScheduler) Dequeue() (Task, string, error) {
	d.mu.Lock()
	defer d.mu.Unlock()

	n := len(d.queues)
	if n == 0 {
		return nil, "", errors.New("no queues")
	}

	// 循环 n 次找到可返回的 task
	for i := 0; i < n; i++ {
		idx := (d.current) % n
		q := d.queues[idx]
		// advance current for next round
		d.current = (d.current + 1) % n

		if q.Len() == 0 {
			continue
		}

		q.deficit += q.weight
		for q.Len() > 0 {
			front := q.Front()
			if front == nil {
				break
			}
			if front.Size() <= q.deficit {
				// pop and return
				t := q.PopFront()
				q.deficit -= front.Size()
				return t, q.id, nil
			} else {
				// 当前队列第一个任务太大，等下轮再试
				break
			}
		}
	}

	return nil, "", errors.New("no tasks available")
}

func (d *drrScheduler) QueueStats() map[string]int {
	d.mu.Lock()
	defer d.mu.Unlock()
	m := make(map[string]int, len(d.queues))
	for _, q := range d.queues {
		m[q.id] = q.Len()
	}
	return m
}
