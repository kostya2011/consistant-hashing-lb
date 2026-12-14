package hash

import (
	"cmp"
	"fmt"
	"slices"
)

// simple consitant hasing
type BasicConsistantHasher struct {
	// this is list of node ids
	nodes []string

	// nodes are placed on the ring
	slots []uint64

	// base for mod
	ringSize uint64

	hashFunc func(key string) uint64
}

func NewBasicConsistantHasher(ringSize uint64, hashFunc func(key string) uint64) *BasicConsistantHasher {
	nodes := make([]string, 0)
	return &BasicConsistantHasher{
		nodes:    nodes,
		ringSize: ringSize,
		hashFunc: hashFunc,
	}
}

func (b *BasicConsistantHasher) AddNode(node string) {
	position := b.hashFunc(node) % b.ringSize

	idx, found := slices.BinarySearch(b.slots, position)

	// for node is already there  do nothing
	if found {
		return
	}
	b.slots = slices.Insert(b.slots, idx, position)
	b.nodes = slices.Insert(b.nodes, idx, node)
}

func (b *BasicConsistantHasher) RemoveNode(node string) error {
	position := b.hashFunc(node) % b.ringSize

	idx, found := slices.BinarySearch(b.slots, position)

	if !found {
		return fmt.Errorf("no node on the circle")
	}

	if b.nodes[idx] != node {
		return fmt.Errorf("node found at position is not the one to delete")
	}

	b.nodes = append(b.nodes[:idx], b.nodes[idx+1:]...)
	b.slots = append(b.slots[:idx], b.slots[idx+1:]...)

	return nil
}

func (b *BasicConsistantHasher) FindNodeFor(key string) (string, error) {
	if len(b.nodes) == 0 {
		return "", fmt.Errorf("empty node list")
	}
	position := b.hashFunc(key) % b.ringSize

	// this is O(n)
	// for idx, slot := range b.slots {
	// 	if slot >= position {
	// 		return b.nodes[idx], nil
	// 	}
	// }
	// // if loop gone without finding - means that position for key is after last slot on the circle
	// return b.nodes[0], nil

	// // OR - O(log n)
	// idx := sort.Search(len(b.slots), func(i int) bool {
	// 	if b.slots[i] >= position {
	// 		return true
	// 	}
	// 	return false
	// })

	// if idx == len(b.slots) {
	// 	return b.nodes[0], nil
	// }
	// return b.nodes[idx], nil

	// OR - O(log n)
	idx, _ := slices.BinarySearch(b.slots, position)
	if idx == len(b.slots) {
		return b.nodes[0], nil
	}

	return b.nodes[idx], nil
}

// constistan hash through struct
type Node struct {
	position uint64
	name     string
}

type BasicConsistantNodeImplHasher struct {
	// map for position of nodes on the circle and their names
	nodes []Node
	// base for mod
	ringSize uint64

	hashFunc func(key string) uint64
}

func NewBasicConsistantNodeImplHasher(ringSize uint64, hashFunc func(key string) uint64) *BasicConsistantNodeImplHasher {
	nodes := make([]Node, 0)
	return &BasicConsistantNodeImplHasher{
		nodes:    nodes,
		ringSize: ringSize,
		hashFunc: hashFunc,
	}
}

func (b *BasicConsistantNodeImplHasher) AddNode(node string) {
	position := b.hashFunc(node) % b.ringSize
	newNode := Node{
		position: position,
		name:     node,
	}

	idx, found := slices.BinarySearchFunc(b.nodes, newNode, func(i, y Node) int {
		// we don't really need to substract, just to know which is bigger
		// using compare because position is uint
		return cmp.Compare(i.position, y.position)
	})
	if found {
		return
	}

	b.nodes = slices.Insert(b.nodes, idx, newNode)
}

func (b *BasicConsistantNodeImplHasher) RemoveNode(node string) error {
	position := b.hashFunc(node) % b.ringSize
	removeNode := Node{
		position: position,
		name:     node,
	}

	idx, found := slices.BinarySearchFunc(b.nodes, removeNode, func(i, y Node) int {
		// we don't really need to substract, just to know which is bigger
		// using compare because position is uint
		return cmp.Compare(i.position, y.position)
	})

	if !found {
		return fmt.Errorf("node not found, nothing to remove")
	}

	if b.nodes[idx].name != node {
		return fmt.Errorf("found node on postion is not desired one")
	}

	b.nodes = append(b.nodes[:idx], b.nodes[idx+1:]...)

	return nil
}

func (b *BasicConsistantNodeImplHasher) FindNodeFor(key string) (string, error) {
	if len(b.nodes) == 0 {
		return "", fmt.Errorf("no nodes on the ring")
	}
	position := b.hashFunc(key) % b.ringSize

	// the key for cache is not really a node, but still need to create a dummy one
	// just to loop through nodes slice
	dummyNode := Node{
		position: position,
	}

	idx, _ := slices.BinarySearchFunc(b.nodes, dummyNode, func(i, y Node) int {
		// we don't really need to substract, just to know which is bigger
		// using compare because position is uint
		return cmp.Compare(i.position, y.position)
	})

	if idx == len(b.nodes) {
		return b.nodes[0].name, nil
	}

	return b.nodes[idx].name, nil
}

// constistant has with virual nodesNode
type ConsistantVirtualNodesHasher struct {
	// map for position of nodes on the circle and their names
	nodes []Node
	// base for mod
	ringSize uint64

	// how much positions on the ring each server gets
	virtualNodesCount int

	hashFunc func(key string) uint64
}

func NewConsistantVirtualNodesHasher(ringSize uint64, virtualNodesCount int, hashFunc func(key string) uint64) *ConsistantVirtualNodesHasher {
	nodes := make([]Node, 0)
	return &ConsistantVirtualNodesHasher{
		nodes:             nodes,
		virtualNodesCount: virtualNodesCount,
		ringSize:          ringSize,
		hashFunc:          hashFunc,
	}
}

func (b *ConsistantVirtualNodesHasher) AddNode(node string) {
	for replicaIdx := range b.virtualNodesCount {
		// append number suffix to server name to get different hash
		position := b.hashFunc(fmt.Sprintf("%s#%d", node, replicaIdx)) % b.ringSize
		newNode := Node{
			position: position,
			name:     node,
		}

		insertIdx, found := slices.BinarySearchFunc(b.nodes, newNode, func(i, y Node) int {
			// we don't really need to substract, just to know which is bigger
			// using compare because position is uint
			return cmp.Compare(i.position, y.position)
		})

		// don't insert anything on collision
		if found {
			continue
		}

		b.nodes = slices.Insert(b.nodes, insertIdx, newNode)
	}
}

func (b *ConsistantVirtualNodesHasher) RemoveNode(node string) error {
	size := len(b.nodes)
	for replicaIdx := range b.virtualNodesCount {
		position := b.hashFunc(fmt.Sprintf("%s#%d", node, replicaIdx)) % b.ringSize

		idx, found := slices.BinarySearchFunc(b.nodes, position, func(i Node, y uint64) int {
			// we don't really need to substract, just to know which is bigger
			// using compare because position is uint
			return cmp.Compare(i.position, y)
		})

		if !found {
			continue
		}

		if b.nodes[idx].name != node {
			continue
		}

		b.nodes = append(b.nodes[:idx], b.nodes[idx+1:]...)
	}

	if size == len(b.nodes) {
		return fmt.Errorf("no node found with given id")
	}
	return nil
}

func (b *ConsistantVirtualNodesHasher) FindNodeFor(key string) (string, error) {
	if len(b.nodes) == 0 {
		return "", fmt.Errorf("no nodes on the ring")
	}
	position := b.hashFunc(key) % b.ringSize

	// binary search returns the index where the key's position would be inserted
	// this is an index of server that would server, since the slice is always sorted
	idx, _ := slices.BinarySearchFunc(b.nodes, position, func(i Node, y uint64) int {
		// We don't really need to subtract, just to know which position is bigger
		// or if they are equal. using cmp.Compare to avoid uint64 underflow.
		return cmp.Compare(i.position, y)
	})

	// in case binary search returned last idx -
	//  reached the end of the ring and need to start from the beginning
	if idx == len(b.nodes) {
		return b.nodes[0].name, nil
	}

	return b.nodes[idx].name, nil
}
