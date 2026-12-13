package main

import (
	"crypto/md5"
	"encoding/binary"
	"fmt"
	"kostya2011/consistant-hashing-lb/internal/hash"
	"log"
)

const keysCount = 10000

func main() {
	// https://eli.thegreenplace.net/2025/consistent-hashing/
	hashFunc := func(key string) uint64 {
		digest := md5.Sum([]byte(key))
		leftPart := binary.BigEndian.Uint64(digest[:8])
		rightPart := binary.BigEndian.Uint64(digest[8:])

		// xor
		return leftPart ^ rightPart
	}

	experimentFunc := func(name string, hasher hash.Hasher) {
		fmt.Printf("%s Experiment\n", name)

		beforeRemoval := runDistributionExperiment(hasher)
		printDistribution(beforeRemoval)

		if err := hasher.RemoveNode("Node-C"); err != nil {
			log.Fatal(err)
		}

		afterRemoval := runDistributionExperiment(hasher)
		printDistribution(afterRemoval)
		printDifference(beforeRemoval, afterRemoval)

		fmt.Println("------------------------")
	}

	// basic func
	basicHasher := hash.NewBasicHasher(hashFunc)

	for _, id := range []string{"A", "B", "C", "D"} {
		basicHasher.AddNode(fmt.Sprintf("Node-%s", id))
	}

	experimentFunc("Basic Hash", basicHasher)

	// consistant has without virtual nodes
	consistantHasher := hash.NewBasicConsistantHasher(1024, hashFunc)

	for _, id := range []string{"A", "B", "C", "D"} {
		consistantHasher.AddNode(fmt.Sprintf("Node-%s", id))
	}

	experimentFunc("Consistant hash without virtual nodes", consistantHasher)

	// consistant has without virtual nodes through single array
	consistantHasherNodeImpl := hash.NewBasicConsistantNodeImplHasher(1024, hashFunc)

	for _, id := range []string{"A", "B", "C", "D"} {
		consistantHasherNodeImpl.AddNode(fmt.Sprintf("Node-%s", id))
	}

	experimentFunc("Consistant hash without virtual nodes, through nodes implementation", consistantHasherNodeImpl)
}

func runDistributionExperiment(hasher hash.Hasher) map[string]string {
	assigments := make(map[string]string)

	for i := range keysCount {
		key := fmt.Sprintf("user-%d", i)

		node, err := hasher.FindNodeFor(key)
		if err != nil {
			log.Fatal(err)
		}
		assigments[key] = node
	}

	return assigments
}

func printDistribution(keys map[string]string) {
	counts := make(map[string]int)
	for _, node := range keys {
		counts[node]++
	}

	fmt.Println("\n--- Key Distribution ---")

	for node, count := range counts {
		fmt.Printf("%-12s | %5d keys\n", node, count)
	}

	fmt.Println("------------------------")
}

func printDifference(before, after map[string]string) {
	moved := 0

	for key, oldNode := range before {
		if after[key] != oldNode {
			moved++
		}
	}

	percent := float64(moved) / float64(len(before)) * 100

	fmt.Printf("Remapped: %d / %d (%.2f%%)\n",
		moved, len(before), percent)
}
