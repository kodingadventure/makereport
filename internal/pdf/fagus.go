package pdf

import (
	"bytes"
	"context"
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os/exec"
	"time"
)

// The worker protocol of Fagus, docs/protocol.md in its repository. A frame is
// the length of the rest, a type byte, the length of a JSON header, that header
// and the data blocks it lists. Lengths are 4 bytes, little-endian.
const (
	fagusProtocol    = 1
	fagusMaxFrame    = 1 << 30
	fagusRequestID   = 1
	fagusHello       = 'H'
	fagusRender      = 'R'
	fagusPDF         = 'P'
	fagusError       = 'E'
	fagusStopTimeout = 5 * time.Second
)

// fagusHeader holds the fields makereport reads from the frames of a worker.
type fagusHeader struct {
	Protocol int    `json:"protocol"`
	Message  string `json:"message"`
	Blobs    []int  `json:"blobs"`
}

// renderFagus renders one document in a `fagus worker` process of its own.
//
// The request names no base directory and does not let the worker ask for
// resources, so everything but data: URLs is out of its reach. (`fagus render`
// would read files next to its input.) A process per document gives its memory
// back and makes cancelling as simple as killing it.
func renderFagus(ctx context.Context, path string, doc []byte) (out []byte, err error) {
	runCtx, stop := context.WithCancel(ctx)
	defer stop()

	var stderr bytes.Buffer
	// Fagus ignores installed fonts unless told otherwise.
	cmd := exec.CommandContext(runCtx, path, "worker", "--system-fonts")
	hideConsole(cmd)
	cmd.Stderr = &stderr
	cmd.WaitDelay = fagusStopTimeout
	stdin, err := cmd.StdinPipe()
	if err != nil {
		return nil, err
	}
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		return nil, err
	}
	if err := cmd.Start(); err != nil {
		return nil, err
	}

	out, err = talkToFagus(stdin, stdout, doc)
	// The answer is complete, or the worker cannot be trusted any more: either
	// way it has nothing left to do.
	stop()
	_ = cmd.Wait()
	if ctxErr := ctx.Err(); ctxErr != nil {
		return nil, ctxErr
	}
	if err != nil && stderr.Len() > 0 {
		err = fmt.Errorf("%w: %s", err, bytes.TrimSpace(stderr.Bytes()))
	}
	return out, err
}

// talkToFagus waits for the worker's hello, sends the document and reads the
// answer.
func talkToFagus(stdin io.Writer, stdout io.Reader, doc []byte) ([]byte, error) {
	kind, header, _, err := readFagusFrame(stdout)
	if err != nil {
		return nil, fmt.Errorf("fagus did not start: %w", err)
	}
	if kind != fagusHello || header.Protocol != fagusProtocol {
		return nil, fmt.Errorf("fagus speaks worker protocol %d, makereport needs %d", header.Protocol, fagusProtocol)
	}

	request := map[string]any{"id": fagusRequestID, "html": 0, "tagged": false, "blobs": []int{len(doc)}}
	if err := writeFagusFrame(stdin, fagusRender, request, doc); err != nil {
		return nil, fmt.Errorf("send the document to fagus: %w", err)
	}

	kind, header, data, err := readFagusFrame(stdout)
	if err != nil {
		return nil, fmt.Errorf("fagus ended without an answer: %w", err)
	}
	switch kind {
	case fagusPDF:
		if len(header.Blobs) != 1 || header.Blobs[0] != len(data) {
			return nil, fmt.Errorf("fagus sent %d bytes for data blocks %v", len(data), header.Blobs)
		}
		return data, nil
	case fagusError:
		return nil, errors.New(header.Message)
	default:
		return nil, fmt.Errorf("unexpected fagus frame %q", kind)
	}
}

func writeFagusFrame(w io.Writer, kind byte, header any, data []byte) error {
	encoded, err := json.Marshal(header)
	if err != nil {
		return err
	}
	size := 5 + len(encoded) + len(data)
	if size > fagusMaxFrame {
		return fmt.Errorf("the document is larger than %d bytes", fagusMaxFrame)
	}
	head := binary.LittleEndian.AppendUint32(nil, uint32(size)) //nolint:gosec // bounded above
	head = append(head, kind)
	head = binary.LittleEndian.AppendUint32(head, uint32(len(encoded))) //nolint:gosec // smaller than size
	if _, err := w.Write(append(head, encoded...)); err != nil {
		return err
	}
	_, err = w.Write(data)
	return err
}

// readFagusFrame reads one frame: its type, header and data blocks.
func readFagusFrame(r io.Reader) (kind byte, header fagusHeader, data []byte, err error) {
	var prefix [4]byte
	if _, err := io.ReadFull(r, prefix[:]); err != nil {
		return 0, header, nil, err
	}
	size := binary.LittleEndian.Uint32(prefix[:])
	if size < 5 || size > fagusMaxFrame {
		return 0, header, nil, fmt.Errorf("invalid frame of %d bytes", size)
	}
	// Grows with what arrives, so a bogus length allocates nothing.
	var body bytes.Buffer
	if _, err := io.CopyN(&body, r, int64(size)); err != nil {
		if errors.Is(err, io.EOF) {
			err = io.ErrUnexpectedEOF
		}
		return 0, header, nil, err
	}
	frame := body.Bytes()
	headerSize := binary.LittleEndian.Uint32(frame[1:5])
	if headerSize > size-5 {
		return 0, header, nil, fmt.Errorf("header of %d bytes in a frame of %d", headerSize, size)
	}
	if err := json.Unmarshal(frame[5:5+headerSize], &header); err != nil {
		return 0, header, nil, fmt.Errorf("frame header: %w", err)
	}
	return frame[0], header, frame[5+headerSize:], nil
}
