package link

import (
	"bufio"
	"cmp"
	"errors"
	"io"
	"os"
	"os/exec"
	"slices"
	"strings"
	"sync/atomic"
	"time"

	"github.com/massun-onibakuchi/facetline/server/internal/wire"
)

// Process is a link to a program that reads and writes one JSON message per line. What the program has
// started ends with it: many a bot is a script around another program.
type Process struct {
	command *exec.Cmd
	tree    tree
	in      io.WriteCloser
	out     *bufio.Reader
	box     outbox
	quit    chan struct{}
	seen    atomic.Int64
	reason  atomic.Pointer[error] // why this side ended it
}

var (
	errStuck = errors.New("it does not read its input")
	errLine  = errors.New("it wrote a line longer than any message")
)

// StartProcess runs a program. Its standard error goes to ours. FACETLINE_LINES tells a program that
// can also connect by itself that it has been started to read and write lines. The token stays here:
// the program may be somebody else's.
func StartProcess(command *exec.Cmd) (*Process, error) {
	command.Env = append(slices.DeleteFunc(command.Environ(), func(variable string) bool {
		name, _, _ := strings.Cut(variable, "=")
		return strings.EqualFold(name, "FACETLINE_TOKEN")
	}), "FACETLINE_LINES=1")
	in, err := command.StdinPipe()
	if err != nil {
		return nil, err
	}
	out, err := command.StdoutPipe()
	if err != nil {
		return nil, err
	}
	command.Stderr = os.Stderr
	p := &Process{command: command, in: in, out: bufio.NewReaderSize(out, wire.MaxMessage), box: newOutbox(true), quit: make(chan struct{})}
	p.tree.prepare(command)
	command.Cancel = func() error { p.tree.kill(command); return nil }
	if err := command.Start(); err != nil {
		return nil, err
	}
	if err := p.tree.started(command); err != nil {
		command.Process.Kill()
		command.Wait()
		return nil, err
	}
	p.seen.Store(time.Now().UnixNano())
	return p, nil
}

// Send queues a message. The line transport has only the JSON form.
func (p *Process) Send(_ wire.Form, message []byte, sent func(time.Time)) {
	if p.box.push(wire.JSON, message, sent) != nil {
		p.end(errStuck)
	}
}

// LastSeen returns when the program last wrote.
func (p *Process) LastSeen() time.Time { return time.Unix(0, p.seen.Load()) }

// Close stops the program.
func (p *Process) Close(int, string) { p.tree.kill(p.command) }

// Finish closes the program's input once it has got everything, so that it can end by itself.
func (p *Process) Finish() { p.box.finish() }

func (p *Process) end(reason error) {
	p.reason.CompareAndSwap(nil, &reason)
	p.tree.kill(p.command)
}

// Lines hands every line the program writes to visit and returns when it ends.
func (p *Process) Lines(visit func(line []byte, at time.Time)) error {
	go p.write()
	for {
		line, err := p.out.ReadSlice('\n')
		if len(line) > 0 && (err == nil || err == io.EOF) {
			now := time.Now()
			p.seen.Store(now.UnixNano())
			visit(line, now)
		}
		if err == bufio.ErrBufferFull {
			p.end(errLine)
		}
		if err != nil {
			break
		}
	}
	close(p.quit)
	p.box.close()
	// Without an output it is of no use any more, whether it knows or not.
	p.in.Close()
	late := time.AfterFunc(2*time.Second, func() { p.tree.kill(p.command) })
	err := p.command.Wait()
	late.Stop()
	p.tree.ended(p.command)
	if reason := p.reason.Load(); reason != nil {
		return *reason
	}
	return err
}

// Serve reads until the program ends, and returns how it did.
func (p *Process) Serve(h Handler) error {
	err := p.Lines(func(line []byte, at time.Time) {
		f := wire.ReadFrame(wire.JSON, line)
		for m := (wire.Incoming{}); f.Next(&m); {
			h.Message(&m, at)
		}
	})
	h.Closed(time.Now())
	return err
}

func (p *Process) write() {
	for {
		f, ok := p.box.take()
		if !ok {
			if p.box.finished() {
				p.in.Close()
				return
			}
			select {
			case <-p.box.wake:
				continue
			case <-p.quit:
				return
			}
		}
		// A pipe holds only so much. Whoever leaves it full would otherwise hold up the game for good.
		stuck := time.AfterFunc(writeLimit, func() { p.end(errStuck) })
		_, err := p.in.Write(append(f.payload(), '\n'))
		stuck.Stop()
		if err != nil {
			p.end(cmp.Or(err, errStuck))
			return
		}
		p.box.done(f, time.Now())
	}
}
