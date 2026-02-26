package pkgsearch

import (
	"testing"
)

func TestSearch(t *testing.T) {
	results, err := Search("uuid")
	if err != nil {
		t.Fatalf("Search failed: %v", err)
	}
	if len(results) == 0 {
		t.Fatal("Expected results for 'uuid' search")
	}
	// Check we got known packages
	found := false
	for _, r := range results {
		if r.ModulePath == "github.com/google/uuid" {
			found = true
			break
		}
	}
	if !found {
		t.Logf("Results: %v", results)
		t.Error("Expected to find github.com/google/uuid in results")
	}
}
