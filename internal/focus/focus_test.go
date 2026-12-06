package focus

import (
	"bytes"
	"errors"
	"strings"
	"sync"
	"testing"
	"time"
)

// fakePort returns the configured chunks one per Read and then behaves like a
// serial port whose read timeout expired: Read returns 0, nil.
type fakePort struct {
	mu       sync.Mutex
	chunks   [][]byte
	written  bytes.Buffer
	closed   bool
	readErr  error
	writeErr error
	poll     time.Duration
}

func (p *fakePort) Read(b []byte) (int, error) {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.readErr != nil {
		return 0, p.readErr
	}
	if len(p.chunks) == 0 {
		time.Sleep(p.poll)
		return 0, nil
	}
	n := copy(b, p.chunks[0])
	if n < len(p.chunks[0]) {
		p.chunks[0] = p.chunks[0][n:]
	} else {
		p.chunks = p.chunks[1:]
	}
	return n, nil
}

func (p *fakePort) Write(b []byte) (int, error) {
	if p.writeErr != nil {
		return 0, p.writeErr
	}
	return p.written.Write(b)
}

func (p *fakePort) Close() error                         { p.closed = true; return nil }
func (p *fakePort) SetReadTimeout(d time.Duration) error { p.poll = d; return nil }

func testClient(open Opener) *Client {
	c := NewClient(open)
	c.readTimeout = 100 * time.Millisecond
	c.pollPeriod = 5 * time.Millisecond
	c.retryTimeout = 50 * time.Millisecond
	c.retryDelay = 5 * time.Millisecond
	return c
}

func openFake(p *fakePort) Opener {
	return func(string) (Port, error) { return p, nil }
}

func TestCommandReturnsReply(t *testing.T) {
	tests := []struct {
		name   string
		chunks []string
		want   string
	}{
		{"LF", []string{"v2.2.1\n.\n"}, "v2.2.1"},
		{"CRLF", []string{"v2.2.1\r\n.\r\n"}, "v2.2.1"},
		{"split across reads", []string{"v2.", "2.1\r", "\n.", "\r\n"}, "v2.2.1"},
		{"empty reply", []string{".\n"}, ""},
		{"multi-line reply", []string{"a\nb\n.\n"}, "a\nb"},
		{"dot inside a line", []string{"1.2\n..\n.\n"}, "1.2\n.."},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			p := &fakePort{}
			for _, c := range tt.chunks {
				p.chunks = append(p.chunks, []byte(c))
			}
			got, err := testClient(openFake(p)).Command("/dev/test", "version")
			if err != nil {
				t.Fatal(err)
			}
			if got != tt.want {
				t.Errorf("reply = %q, want %q", got, tt.want)
			}
			if p.written.String() != "version\n" {
				t.Errorf("written = %q", p.written.String())
			}
			if !p.closed {
				t.Error("port not closed")
			}
		})
	}
}

func TestCommandTimeout(t *testing.T) {
	p := &fakePort{chunks: [][]byte{[]byte("v2.2.1\n")}} // terminator never arrives
	_, err := testClient(openFake(p)).Command("/dev/test", "version")
	if !errors.Is(err, ErrTimeout) {
		t.Fatalf("err = %v, want ErrTimeout", err)
	}
}

func TestCommandRejectsOversizedReply(t *testing.T) {
	p := &fakePort{}
	for i := 0; i < 40; i++ {
		p.chunks = append(p.chunks, bytes.Repeat([]byte("x"), 200))
	}
	_, err := testClient(openFake(p)).Command("/dev/test", "version")
	if !errors.Is(err, ErrResponseTooLarge) {
		t.Fatalf("err = %v, want ErrResponseTooLarge", err)
	}
}

func TestCommandRejectsLineBreaks(t *testing.T) {
	opened := false
	c := testClient(func(string) (Port, error) { opened = true; return &fakePort{}, nil })
	for _, cmd := range []string{"layer.moveTo 1\nversion", "version\r"} {
		if _, err := c.Command("/dev/test", cmd); !errors.Is(err, ErrInvalidCommand) {
			t.Errorf("Command(%q) err = %v, want ErrInvalidCommand", cmd, err)
		}
	}
	if opened {
		t.Error("port was opened for an invalid command")
	}
}

func TestCommandRetriesBusyPort(t *testing.T) {
	attempts := 0
	p := &fakePort{chunks: [][]byte{[]byte(".\n")}}
	c := testClient(func(string) (Port, error) {
		attempts++
		if attempts < 3 {
			return nil, errors.New("resource busy")
		}
		return p, nil
	})
	if _, err := c.Command("/dev/test", "layer.moveTo 2"); err != nil {
		t.Fatal(err)
	}
	if attempts != 3 {
		t.Errorf("attempts = %d, want 3", attempts)
	}
}

func TestCommandGivesUpOnBusyPort(t *testing.T) {
	c := testClient(func(string) (Port, error) { return nil, errors.New("permission denied") })
	_, err := c.Command("/dev/test", "version")
	if !errors.Is(err, ErrBusy) || !strings.Contains(err.Error(), "permission denied") {
		t.Fatalf("err = %v, want ErrBusy with cause", err)
	}
}

func TestCommandReadAndWriteErrors(t *testing.T) {
	readFail := &fakePort{readErr: errors.New("device removed")}
	if _, err := testClient(openFake(readFail)).Command("/dev/test", "version"); err == nil ||
		!strings.Contains(err.Error(), "device removed") {
		t.Errorf("read error = %v", err)
	}
	writeFail := &fakePort{writeErr: errors.New("broken pipe")}
	if _, err := testClient(openFake(writeFail)).Command("/dev/test", "version"); err == nil ||
		!strings.Contains(err.Error(), "broken pipe") {
		t.Errorf("write error = %v", err)
	}
}

func TestCommandsAreSerialised(t *testing.T) {
	var mu sync.Mutex
	active, maxActive := 0, 0
	c := testClient(func(string) (Port, error) {
		mu.Lock()
		active++
		if active > maxActive {
			maxActive = active
		}
		mu.Unlock()
		return &countingPort{fakePort: fakePort{chunks: [][]byte{[]byte(".\n")}}, done: func() {
			mu.Lock()
			active--
			mu.Unlock()
		}}, nil
	})
	var wg sync.WaitGroup
	for i := 0; i < 8; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if _, err := c.Command("/dev/test", "version"); err != nil {
				t.Error(err)
			}
		}()
	}
	wg.Wait()
	if maxActive != 1 {
		t.Fatalf("%d ports open at the same time, want 1", maxActive)
	}
}

type countingPort struct {
	fakePort
	done func()
}

func (p *countingPort) Close() error { p.done(); return nil }

func TestDisplayText(t *testing.T) {
	tests := []struct {
		in   string
		max  int
		want string
	}{
		{"v2.2.1", 40, "v2.2.1"},
		{"v2.2.1\nsecond line", 40, "v2.2.1"},
		{"v2\x1b[31m.2", 40, "v2[31m.2"},             // escape character removed
		{"v2\u202e1.2.2", 40, "v21.2.2"},                  // right-to-left override removed
		{"  padded  ", 40, "padded"},                 // surrounding spaces trimmed
		{strings.Repeat("a", 50), 10, "aaaaaaaaaa…"}, // shortened
		{"", 10, ""},
	}
	for _, tt := range tests {
		if got := DisplayText(tt.in, tt.max); got != tt.want {
			t.Errorf("DisplayText(%q, %d) = %q, want %q", tt.in, tt.max, got, tt.want)
		}
	}
}

func TestOpenSerialMissingDevice(t *testing.T) {
	if _, err := OpenSerial("/dev/does-not-exist-bazecortray"); err == nil {
		t.Fatal("OpenSerial succeeded for a missing device")
	}
}
