// Package store implements a simple in-memory vector database for semantic search.
package store

import (
	"math"
	"sort"
)

type Document struct {
	ID      string
	Content string
	Vector  []float32
}

type VectorStore struct {
	docs []Document
}

func NewVectorStore() *VectorStore {
	return &VectorStore{docs: []Document{}}
}

func (s *VectorStore) Add(doc Document) {
	s.docs = append(s.docs, doc)
}

func (s *VectorStore) Search(queryVector []float32, k int) []Document {
	type result struct {
		doc   Document
		score float32
	}

	results := make([]result, len(s.docs))

	for i, doc := range s.docs {
		score := cosineSimilarity(queryVector, doc.Vector)
		results[i] = result{doc, score}
	}

	sort.Slice(results, func(i, j int) bool {
		return results[i].score > results[j].score
	})

	if k > len(results) {
		k = len(results)
	}

	finalDocs := make([]Document, k)
	for i := 0; i < k; i++ {
		finalDocs[i] = results[i].doc
	}

	return finalDocs
}

func cosineSimilarity(a, b []float32) float32 {
	if len(a) != len(b) {
		return 0
	}
	var dotProduct, normA, normB float32
	for i := range a {
		dotProduct += a[i] * b[i]
		normA += a[i] * a[i]
		normB += b[i] * b[i]
	}
	if normA == 0 || normB == 0 {
		return 0
	}
	return dotProduct / (float32(math.Sqrt(float64(normA))) * float32(math.Sqrt(float64(normB))))
}
