package pokecache

import (
	"testing"
	"time"
)

func TestCacheAddGetAndExpiry(t *testing.T) {
	cache := NewCache(50 * time.Millisecond)

	cache.Add("test-key", []byte("hello"))
	value, ok := cache.Get("test-key")
	if !ok {
		t.Fatal("expected chache entry")
	}
	if string(value) != "hello" {
		t.Fatalf("expected 'hello', got '%s'", value)
	}

	time.Sleep(80 * time.Millisecond)

	_, ok = cache.Get("test-key")

	if ok {
		t.Fatal("expected cache entry to be expired")
	}
}
