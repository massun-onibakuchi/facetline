package link

import (
	"bufio"
	"io"
	"os"
	"os/exec"
	"sync/atomic"
	"time"

	"github.com/massun-onibakuchi/gemgate/server/internal/wire"
)

// Process is a link to a program that reads and writes one JSON message per line.
type Process struct {
	command *exec.Cmd
	in      io.WriteCloser
	out     *bufio.Reader
	box     outbox
	quit    chan struct{}
	seen    atomic.Int64
}

// StartProcess runs a program. Its standard error goes to ours. GEMGATE_LINES tells a program that
// can also connect by itself that it has been started to read and write lines.
func StartProcess(command *exec.Cmd) (*Process, error) {
	command.Env = append(command.Environ(), "GEMGATE_LINES=1")
	in, err := command.StdinPipe()
	if err != nil {
		return nil, err
	}
	out, err := command.StdoutPipe()
	if err != nil {
		return nil, err
	}
	command.Stderr = os.Stderr
	if err := command.Start(); err != nil {
		return nil, err
	}
	p := &Process{command: command, in: in, out: bufio.NewReaderSize(out, wire.MaxMessage), box: newOutbox(true), quit: make(chan struct{})}
	p.seen.Store(time.Now().UnixNano())
	return p, nil
}

// Send queues a message. The line transport has only the JSON form.
func (p *Process) Send(_ wire.Form, message []byte, sent func(time.Time)) {
	if p.box.push(wire.JSON, message, sent) != nil {
		p.Close(0, "")
	}
}

// LastSeen returns when the program last wrote.
func (p *Process) LastSeen() time.Time { return time.Unix(0, p.seen.Load()) }

// Close stops the program.
func (p *Process) Close(int, string) { p.command.Process.Kill() }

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
			p.command.Process.Kill() // a line longer than any message
		}
		if err != nil {
			break
		}
	}
	close(p.quit)
	p.box.close()
	return p.command.Wait()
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
			select {
			case <-p.box.wake:
				continue
			case <-p.quit:
				return
			}
		}
		if _, err := p.in.Write(append(f.payload(), '\n')); err != nil {
			return
		}
		p.box.done(f, time.Now())
	}
}
