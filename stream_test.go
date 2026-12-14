package main

import (
	"context"
	"testing"
)

func TestStreamCancellation(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	ch := Stream(ctx, []string{"第一段", "第二段", "第三段"})
	first, ok := <-ch
	if !ok || first != "第一段" {
		t.Fatalf("first=%q ok=%t", first, ok)
	}
	cancel()
	count := 0
	for range ch {
		count++
	}
	if count != 0 {
		t.Fatalf("received %d chunks after cancellation", count)
	}
}
func TestStreamCompletes(t *testing.T) {
	got := []string{}
	for part := range Stream(context.Background(), []string{"一", "二", "三"}) {
		got = append(got, part)
	}
	if len(got) != 3 || got[0] != "一" || got[2] != "三" {
		t.Fatal(got)
	}
}
