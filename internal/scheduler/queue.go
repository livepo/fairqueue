package scheduler

import (
	"container/list"
	"sync"
)

// queueData 表示单个逻辑队列
type queueData struct {
	id      string
	weight  int
	deficit int
	tasks   *list.List
	mu      sync.Mutex // 每个队列的并发保护
}

func newQueue(id string, weight int) *queueData {
	return &queueData{
		id:     id,
		weight: weight,
		tasks:  list.New(),
	}
}

func (q *queueData) Len() int {
	q.mu.Lock()
	defer q.mu.Unlock()
	return q.tasks.Len()
}

func (q *queueData) Push(task Task) {
	q.mu.Lock()
	defer q.mu.Unlock()
	q.tasks.PushBack(task)
}

func (q *queueData) Front() Task {
	q.mu.Lock()
	defer q.mu.Unlock()
	if e := q.tasks.Front(); e != nil {
		return e.Value.(Task)
	}
	return nil
}

func (q *queueData) PopFront() Task {
	q.mu.Lock()
	defer q.mu.Unlock()
	if e := q.tasks.Front(); e != nil {
		t := e.Value.(Task)
		q.tasks.Remove(e)
		return t
	}
	return nil
}
