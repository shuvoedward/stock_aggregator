package service

import (
	"fmt"
	"hash/fnv"
)

func fnvHash(s string) (uint32, error) {
	h := fnv.New32a()

	_, err := h.Write([]byte(s))
	if err != nil {
		return 0, err
	}

	// AAPL - 1489842955
	return h.Sum32(), nil
}

func hash(s string, numOfShards uint32) (uint32, error) {
	h, err := fnvHash(s)
	if err != nil {
		return 0, fmt.Errorf("Error hashing %v", err)
	}

	return h % uint32(numOfShards), nil
}
