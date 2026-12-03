package pokecache

import (
	"bytes"
	"testing"
	"time"
)

func TestCacheAddAndGet(t *testing.T) {
	cache := NewCache(5 * time.Second)

	cache.Add("first", []byte("first value"))
	cache.Add("second", []byte("second value"))

	tests := []struct {
		key  string
		want []byte
	}{
		{key: "first", want: []byte("first value")},
		{key: "second", want: []byte("second value")},
	}

	for _, test := range tests {
		got, ok := cache.Get(test.key)

		if !ok {
			t.Errorf("expected key %q to exist", test.key)
			continue
		}

		if !bytes.Equal(got, test.want) {
			t.Errorf("Get(%q) = %q, want %q", test.key, got, test.want)
		}
	}
}

func TestCacheGetMissingKey(t *testing.T) {
	cache := NewCache(5 * time.Second)

	got, ok := cache.Get("missing")

	if ok {
		t.Errorf("expected missing key to return false, got true")
	}

	if got != nil {
		t.Errorf("expected missing key to return nil, got %q", got)
	}
}

func TestCacheRepalceValue(t *testing.T) {
	cache := NewCache(5 * time.Second)

	cache.Add("test", []byte("value"))
	cache.Add("test", []byte("replaced"))

	got, ok := cache.Get("test")

	if !ok {
		t.Fatal("expected key test to exist")
	}

	want := []byte("replaced")
	if !bytes.Equal(got, want) {
		t.Errorf("Get(test) = %q, want %q", got, want)
	}
}

func TestCacheFreshEntry(t *testing.T) {
	cache := NewCache(5 * time.Second)

	cache.Add("test", []byte("value"))

	got, ok := cache.Get("test")

	if !ok {
		t.Fatal("expected key test to exist")
	}

	want := []byte("value")
	if !bytes.Equal(got, want) {
		t.Errorf("Get(test) = %q, want %q", got, want)
	}
}

func TestCacheReapOldEntries(t *testing.T) {
	cache := NewCache(100 * time.Millisecond)

	cache.Add("old", []byte("old value"))

	time.Sleep(250 * time.Millisecond)

	_, ok := cache.Get("old")

	if ok {
		t.Fatal("expected key old to be absent after expiration")
	}

}
