// Package focus implements the client side of the Focus protocol, the text
// protocol that Dygma keyboards accept on their USB serial interface.
//
// A request is one command line terminated by "\n". The keyboard answers with
// zero or more lines followed by a line that contains only ".".
package focus

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"strings"
	"sync"
	"time"
	"unicode"

	"go.bug.st/serial"
)

// MaxResponseSize limits the size of a reply, including the terminating line.
// Replies of the commands BazecorTray sends are a few bytes long; the limit
// protects against faulty or malicious devices that send without end.
const MaxResponseSize = 4096

var (
	// ErrBusy reports that the port could not be opened, for example because
	// another program holds it, the device is missing or access is denied.
	ErrBusy = errors.New("port busy")
	// ErrTimeout reports that the reply did not end within the read timeout.
	ErrTimeout = errors.New("timeout")
	// ErrResponseTooLarge reports a reply larger than MaxResponseSize.
	ErrResponseTooLarge = errors.New("response too large")
	// ErrInvalidCommand reports a command that contains a line break.
	ErrInvalidCommand = errors.New("invalid command")
)

// Port is the part of a serial port the client uses.
type Port interface {
	io.ReadWriteCloser
	SetReadTimeout(time.Duration) error
}

// Opener opens the serial port with the given name.
type Opener func(name string) (Port, error)

// OpenSerial opens a serial port with the settings of Dygma keyboards.
func OpenSerial(name string) (Port, error) {
	return serial.Open(name, &serial.Mode{BaudRate: 115200})
}

// Client sends commands to a keyboard. Its zero value is not usable; create
// it with NewClient. All methods are safe for concurrent use; commands are
// sent one after another.
type Client struct {
	open         Opener
	readTimeout  time.Duration
	pollPeriod   time.Duration
	retryTimeout time.Duration
	retryDelay   time.Duration

	mu sync.Mutex
}

// NewClient returns a client that opens ports with open, waits up to 2 s for
// a reply and retries opening a busy port for up to 5 s.
func NewClient(open Opener) *Client {
	return &Client{
		open:         open,
		readTimeout:  2 * time.Second,
		pollPeriod:   100 * time.Millisecond,
		retryTimeout: 5 * time.Second,
		retryDelay:   200 * time.Millisecond,
	}
}

// Command sends cmd to the keyboard on port and returns the reply without the
// terminating "." line and without surrounding whitespace.
//
// If the port cannot be opened, Command retries for the retry timeout and then
// returns an error matching ErrBusy. Write and read errors, ErrTimeout and
// ErrResponseTooLarge are returned without retry.
func (c *Client) Command(port, cmd string) (string, error) {
	if strings.ContainsAny(cmd, "\r\n") {
		return "", fmt.Errorf("%w: %q contains a line break", ErrInvalidCommand, cmd)
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	deadline := time.Now().Add(c.retryTimeout)
	for {
		resp, err := c.send(port, cmd)
		if err == nil || !errors.Is(err, ErrBusy) || !time.Now().Before(deadline) {
			return resp, err
		}
		time.Sleep(c.retryDelay)
	}
}

func (c *Client) send(name, cmd string) (string, error) {
	p, err := c.open(name)
	if err != nil {
		return "", fmt.Errorf("%w: cannot open %s: %v", ErrBusy, name, err)
	}
	defer p.Close()
	if err := p.SetReadTimeout(c.pollPeriod); err != nil {
		return "", err
	}
	if _, err := p.Write([]byte(cmd + "\n")); err != nil {
		return "", fmt.Errorf("write error (%s): %w", cmd, err)
	}

	var r reply
	chunk := make([]byte, 256)
	deadline := time.Now().Add(c.readTimeout)
	for time.Now().Before(deadline) {
		n, err := p.Read(chunk)
		if err != nil {
			return "", fmt.Errorf("read error: %w", err)
		}
		body, done, err := r.add(chunk[:n])
		if err != nil {
			return "", err
		}
		if done {
			return body, nil
		}
	}
	return "", fmt.Errorf("%w waiting for reply to %q", ErrTimeout, cmd)
}

// reply collects the bytes of a reply and detects its end. Each byte is
// inspected once.
type reply struct {
	buf       []byte
	lineStart int // start of the line that is not yet complete
}

func (r *reply) add(data []byte) (body string, done bool, err error) {
	if len(r.buf)+len(data) > MaxResponseSize {
		return "", false, fmt.Errorf("%w: more than %d bytes", ErrResponseTooLarge, MaxResponseSize)
	}
	scanFrom := len(r.buf)
	r.buf = append(r.buf, data...)
	for {
		i := bytes.IndexByte(r.buf[scanFrom:], '\n')
		if i < 0 {
			return "", false, nil
		}
		end := scanFrom + i
		line := bytes.TrimSuffix(r.buf[r.lineStart:end], []byte("\r"))
		if string(line) == "." {
			return strings.TrimSpace(string(r.buf[:r.lineStart])), true, nil
		}
		r.lineStart = end + 1
		scanFrom = end + 1
	}
}

// DisplayText prepares text received from a device for display in a menu:
// it keeps the first line only, removes control and formatting characters
// (including bidirectional overrides) and shortens the result to at most
// maxRunes characters, marking a cut with "…".
func DisplayText(s string, maxRunes int) string {
	if i := strings.IndexAny(s, "\r\n"); i >= 0 {
		s = s[:i]
	}
	var b strings.Builder
	n := 0
	for _, r := range s {
		if !unicode.IsPrint(r) || unicode.Is(unicode.Cf, r) {
			continue
		}
		if n == maxRunes {
			return strings.TrimSpace(b.String()) + "…"
		}
		b.WriteRune(r)
		n++
	}
	return strings.TrimSpace(b.String())
}
