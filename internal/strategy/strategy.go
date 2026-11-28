package strategy

import (
	"fmt"
	"proxez/m/internal/backend"
	"sync"
)

type Strategy interface {
	Next(backends []*backend.Backend) (*backend.Backend, error)
}

type RoundRobin struct {
	mu sync.Mutex
	next int
}

type SmoothWeighted struct {
	mu sync.Mutex
	currentWeight map[*backend.Backend]int
}

//New turns a saved name into a fresh instance of the right algorithm
func New(name string) (Strategy, error) {
	switch name {
	case "round_robin":
		return &RoundRobin{}, nil
	case "smooth_weighted_round_robin":
		return &SmoothWeighted{currentWeight: make(map[*backend.Backend]int)}, nil
	}
	return nil, fmt.Errorf("unknown strategy %q", name)
}

func NewStrategy() *Strategy {
	return &Strategy{
		currentWeight: make(map[*backend.Backend]int),
	}
}

func (r *RoundRobin) Next(backends []*backend.Backend) (*backend.Backend, error) {
	r.mu.Lock()
	defer r.mu.Unlock()

	if len(backends) == 0 {
		return nil, fmt.Errorf("no backends configured")
	}

	for range len(backends) {
		index := r.next
		r.next = (r.next + 1) % len(backends)

		if backends[index].Health() {
			return backends[index], nil
		}
	}

	return nil, fmt.Errorf("no healthy backends available")
}

func (w *SmoothWeighted) Next(backends []*backend.Backend) (*backend.Backend, error) {
	w.mu.Lock()
	defer w.mu.Unlock()

	var totalWeight int

	// Add each healthy backend's weight.
	for _, backend := range backends {
		if !backend.Health() || backend.Weight <= 0 {
			continue
		}

		w.currentWeight[backend] += backend.Weight
		totalWeight += backend.Weight
	}

	if totalWeight == 0 {
		return nil, fmt.Errorf("no healthy backends available")
	}

	var selected *backend.Backend
	// Select the backend with the highest current weight.
	for _, backend := range backends {
		if !backend.Health() || backend.Weight <= 0 {
			continue
		}

		if selected == nil || w.currentWeight[backend] > w.currentWeight[selected] {
			selected = backend
		}
	}

	if selected == nil {
		return nil, fmt.Errorf("no healthy backends available")
	}

	// subtract one complete scheduling cycle
	w.currentWeight[selected] -= totalWeight

	// Forward the request to the selected backend.
	return selected, nil
}
