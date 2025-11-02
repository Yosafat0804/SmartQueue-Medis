package main

import "sync"

// Queue menyimpan data antrian
type Queue struct {
	mu            sync.Mutex
	current, last int
	list          []int
}

func NewQueue() *Queue { return &Queue{} }

// Tambah nomor antrian baru
func (q *Queue) Add() int {
	q.mu.Lock()
	defer q.mu.Unlock()
	q.last++
	q.list = append(q.list, q.last)
	return q.last
}

// Ambil nomor berikutnya untuk dilayani
func (q *Queue) Next() int {
	q.mu.Lock()
	defer q.mu.Unlock()
	if len(q.list) == 0 {
		q.current = 0
		return 0
	}
	q.current = q.list[0]
	q.list = q.list[1:]
	return q.current
}

// Nomor yang sedang dilayani
func (q *Queue) NowServing() int {
	q.mu.Lock()
	defer q.mu.Unlock()
	return q.current
}

// Jumlah sisa antrian
func (q *Queue) Length() int {
	q.mu.Lock()
	defer q.mu.Unlock()
	return len(q.list)
}