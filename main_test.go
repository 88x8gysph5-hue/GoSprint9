package main

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestMaximum(t *testing.T) {
	got := maximum([]int{})
	want := 0
	require.Equal(t, got, want)
	data := []int{1, 5, 3, 9, 2}
	got = maximum(data)
	want = 9
	assert.Equal(t, got, want)
}

func TestMaxChunks(t *testing.T) {
	got := maxChunks([]int{})
	want := 0
	require.Equal(t, got, want)
	data := []int{10, 7, 25, 3, 99, 14, 8, 44}
	got = maxChunks(data)
	want = 99
	assert.Equal(t, got, want)
}

func TestGenerateRandomElements(t *testing.T) {
	size := 0
	data := generateRandomElements(size)
	require.Equal(t, []int(nil), data)
	size = 100
	data = generateRandomElements(size)
	assert.Len(t, data, size)
}
