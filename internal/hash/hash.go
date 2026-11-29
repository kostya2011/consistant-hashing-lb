package hash

import (
	"fmt"
)

type Hasher interface {
	AddNode(node string)
	RemoveNode(node string) error
	FindNodeFor(key string) (string, error)
}

type BasicHasher struct {
	nodes    []string
	hashFunc func(key string) uint64
}

func NewBasicHasher(hashFunc func(key string) uint64) *BasicHasher {
	nodes := make([]string, 0)
	return &BasicHasher{
		nodes:    nodes,
		hashFunc: hashFunc,
	}
}

func (b *BasicHasher) AddNode(node string) {
	b.nodes = append(b.nodes, node)
}

func (b *BasicHasher) RemoveNode(node string) error {
	for idx, nn := range b.nodes {
		if node == nn {
			b.nodes = append(b.nodes[:idx], b.nodes[idx+1:]...)
			return nil
		}
	}
	return fmt.Errorf("no node found with name %s", node)
}

func (b *BasicHasher) FindNodeFor(key string) (string, error) {
	if len(b.nodes) == 0 {
		return "", fmt.Errorf("empty node list")
	}
	return b.nodes[b.hashFunc(key)%uint64(len(b.nodes))], nil
}
