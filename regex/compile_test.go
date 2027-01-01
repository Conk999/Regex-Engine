package regex

import (
	"context"
	"errors"
	"reflect"
	"strings"
	"sync"
	"testing"
	"time"
)

func TestCompileCompatibility(t *testing.T) {
	ctx := context.Background()
	for _, pat := range []string{"", "(a|b)*abb", "α.?", "()*", "a**", "\xff"} {
		want, wantErr := Compile(pat)
		for _, compile := range []func(context.Context, string) (*Regexp, error){CompileContext, CompileOptions{}.Compile, CompileOptions{MaxWork: ^uint64(0)}.Compile} {
			got, err := compile(ctx, pat)
			if !reflect.DeepEqual(got, want) || !reflect.DeepEqual(err, wantErr) {
				t.Fatalf("incompatible result for %q: %v %v", pat, got, err)
			}
		}
	}
}

func TestCompileWorkLimit(t *testing.T) {
	ctx := context.Background()
	// Find the first successful budget independently of the accounting formula.
	const pat = "(a|b)*abb"
	fits := func(n uint64) bool {
		re, err := (CompileOptions{MaxWork: n}).Compile(ctx, pat)
		if err == nil {
			if re == nil || !re.Match("aabb") || re.Match("abab") {
				t.Fatal("wrong match")
			}
			return true
		}
		if re != nil || !errors.Is(err, ErrWorkLimit) {
			t.Fatalf("budget %d: %v %v", n, re, err)
		}
		return false
	}
	lo, hi := uint64(1), uint64(100000)
	for lo < hi {
		mid := lo + (hi-lo)/2
		if fits(mid) {
			hi = mid
		} else {
			lo = mid + 1
		}
	}
	for range 5 {
		if lo <= 1 || !fits(lo) || fits(lo-1) {
			t.Fatalf("unstable work boundary %d", lo)
		}
	}
	re, err := (CompileOptions{MaxWork: 100}).Compile(ctx, strings.Repeat(".?", 40)+"(a|b|c|d)")
	if re != nil || !errors.Is(err, ErrWorkLimit) {
		t.Fatalf("large subsets: %v %v", re, err)
	}
}

// Trigger real cancellation at a deterministic checkpoint without sleeps.
type cancelAt struct {
	context.Context
	cancel context.CancelFunc
	left   int
}

func (c *cancelAt) Err() error {
	c.left--
	if c.left == 0 {
		c.cancel()
	}
	return c.Context.Err()
}

func TestCompileCancellation(t *testing.T) {
	if re, err := CompileContext(nil, "a"); re != nil || err == nil {
		t.Fatal("nil context must fail")
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if re, err := CompileContext(ctx, "("); re != nil || !errors.Is(err, context.Canceled) {
		t.Fatalf("pre-canceled: %v %v", re, err)
	}
	expired, stop := context.WithDeadline(context.Background(), time.Unix(1, 0))
	defer stop()
	if re, err := CompileContext(expired, "a"); re != nil || !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("expired: %v %v", re, err)
	}
	active, stopActive := context.WithCancel(context.Background())
	defer stopActive()
	during := &cancelAt{active, stopActive, 12}
	if re, err := CompileContext(during, strings.Repeat("a", 100)); re != nil || !errors.Is(err, context.Canceled) {
		t.Fatalf("mid-compile: %v %v", re, err)
	}
}

func TestConcurrentCompileOptions(t *testing.T) {
	opts := CompileOptions{MaxWork: 1000}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	var wg sync.WaitGroup
	for range 16 {
		wg.Go(func() {
			for range 10 {
				re, err := opts.Compile(ctx, "(a|b)*abb")
				if err != nil || !re.Match("aabb") || re.Match("abab") {
					t.Errorf("concurrent compilation failed: %v", err)
					return
				}
			}
		})
	}
	wg.Wait()
	re, err := opts.Compile(ctx, "a")
	cancel()
	if err != nil || !re.Match("a") {
		t.Fatalf("canceling after compilation affected Match: %v", err)
	}
}

func TestMooreControls(t *testing.T) {
	d, err := BuildDFA(BuildNFA(Literal{R: 'a'}))
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	during := &cancelAt{ctx, cancel, 8}
	if m, err := minimizeDFA(d, &compileControl{ctx: during}); m != nil || !errors.Is(err, context.Canceled) {
		t.Fatalf("Moore cancellation: %v %v", m, err)
	}
	if m, err := minimizeDFA(d, &compileControl{remaining: 1, limited: true}); m != nil || !errors.Is(err, ErrWorkLimit) {
		t.Fatalf("Moore limit: %v %v", m, err)
	}
}
