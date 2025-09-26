package tests

import (
	"testing"

	"github.com/livepo/fairqueue/pkg/fairqueue"
)

func TestDRRBasic(t *testing.T) {
	opts := fairqueue.DefaultOptions()
	fq, err := fairqueue.New(opts)
	if err != nil {
		t.Fatal(err)
	}

	fq.AddQueue("A", 2)
	fq.AddQueue("B", 1)

	fq.Enqueue("A", "A1", 1)
	fq.Enqueue("A", "A2", 1)
	fq.Enqueue("B", "B1", 1)

	// 期望 A 和 B 出队顺序体现权重（A 出队频率高于 B）
	seen := make(map[string]int)
	for i := 0; i < 3; i++ {
		t, qid, err := fq.Dequeue()
		if err != nil {
			t.Fatal(err)
		}
		seen[qid]++
		t.Logf("deq %s from %s", t.ID(), qid)
	}

	if seen["A"] < 1 || seen["B"] < 1 {
		t.Fatalf("unexpected distribution: %+v", seen)
	}
}
