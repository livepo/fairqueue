package main

import (
	"fmt"
	"time"

	"github.com/livepo/fairqueue/pkg/fairqueue"
)

func main() {
	opts := fairqueue.DefaultOptions()
	fq, err := fairqueue.New(opts)
	if err != nil {
		panic(err)
	}

	fq.AddQueue("queueA", 3)
	fq.AddQueue("queueB", 1)

	// 入队一些示例任务
	fq.Enqueue("queueA", "A1", 1)
	fq.Enqueue("queueA", "A2", 2)
	fq.Enqueue("queueB", "B1", 1)
	fq.Enqueue("queueB", "B2", 1)

	for i := 0; i < 6; i++ {
		t, qid, err := fq.Dequeue()
		if err != nil {
			fmt.Println("Dequeue error:", err)
			break
		}
		fmt.Printf("Dequeued task %s from %s (size=%d)\n", t.ID(), qid, t.Size())
		time.Sleep(200 * time.Millisecond)
	}

	fmt.Println("final stats:", fq.QueueStats())
}
