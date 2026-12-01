package main

import (
	"bufio"
	"container/heap"
	"fmt"
	"log"
	"os"
	"strconv"
)

type Node struct {
	count int
	val   int
}

type NodeHeap []Node

func (h NodeHeap) Len() int {
	return len(h)
}

func (h NodeHeap) Less(i, j int) bool {
	// INFO: Use > for P1 and < for P2
	return h[i].count < h[j].count
}

func (h NodeHeap) Swap(i, j int) {
	h[i], h[j] = h[j], h[i]
}

func (h *NodeHeap) Push(x any) {
	// Push and Pop use pointer receivers because they modify the slice's length,
	// not just its contents.
	*h = append(*h, x.(Node))
}

func (h *NodeHeap) Pop() any {
	old := *h
	n := len(old)
	x := old[n-1]
	*h = old[0 : n-1]
	return x
}

func Parts(filename string) {
	f, err := os.Open(filename)
	if err != nil {
		log.Fatal("Failed to read file: ", filename)
	}
	defer f.Close()

	IDs := map[int]int{}

	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		id, err := strconv.Atoi(scanner.Text())
		if err != nil {
			log.Fatal(err)
		}
		count, ok := IDs[id]
		if ok {
			IDs[id] = count + 1
		} else {
			IDs[id] = 1
		}
	}
	err = scanner.Err()
	if err != nil {
		log.Fatal(err)
	}

	maxHeap := &NodeHeap{}
	heap.Init(maxHeap)

	for id, count := range IDs {
		heap.Push(maxHeap, Node{count, id})
	}
	first := heap.Pop(maxHeap).(Node)
	fmt.Println(first)

	second := heap.Pop(maxHeap).(Node)
	fmt.Println(second)

	third := heap.Pop(maxHeap).(Node)
	fmt.Println(third)

	fmt.Println(first.val * second.val * third.val)
}
