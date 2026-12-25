package isaacus

import (
	"bufio"
	"context"
	"encoding/json"
	"io"
	"iter"
	"strconv"
	"strings"
)

// ServerSentEvent is one event of a text/event-stream response.
type ServerSentEvent struct {
	Event string
	Data  string
	ID    string
	// Retry is the reconnection time in milliseconds, or nil if not given.
	Retry *int
}

type sseDecoder struct {
	lines   lineReader
	started bool
	data    []string
	event   string
	id      string
	retry   *int
}

// next returns the next event, or io.EOF. An event cut short by the end of the
// stream is dropped, as the specification has it.
func (d *sseDecoder) next() (ServerSentEvent, error) {
	for {
		line, err := d.lines.next()
		if err != nil {
			return ServerSentEvent{}, err
		}
		if !d.started {
			d.started = true
			line = strings.TrimPrefix(line, "\ufeff")
		}
		if line == "" {
			if d.event == "" && d.data == nil && d.retry == nil {
				continue
			}
			event := ServerSentEvent{Event: d.event, Data: strings.Join(d.data, "\n"), ID: d.id, Retry: d.retry}
			d.event, d.data, d.retry = "", nil, nil // the ID carries over
			return event, nil
		}
		field, value, _ := strings.Cut(line, ":")
		value = strings.TrimPrefix(value, " ")
		switch field {
		case "event":
			d.event = value
		case "data":
			d.data = append(d.data, value)
		case "id":
			if !strings.Contains(value, "\x00") {
				d.id = value
			}
		case "retry":
			if n, err := strconv.Atoi(value); err == nil {
				d.retry = &n
			}
		}
	}
}

// Stream iterates over the events of a response, decoding the data of each as JSON:
//
//	for stream.Next() {
//		use(stream.Current())
//	}
//	if err := stream.Err(); err != nil { ... }
type Stream[T any] struct {
	// Response is the underlying response.
	Response *BaseAPIResponse

	decoder *sseDecoder
	current T
	err     error
	done    bool
}

// NewStream returns the events of a response made with [StreamingRequest].
func NewStream[T any](r *BaseAPIResponse) *Stream[T] {
	s := &Stream[T]{Response: r}
	body, err := r.stream()
	if err != nil {
		s.err, s.done = err, true
		return s
	}
	s.decoder = &sseDecoder{lines: lineReader{r: bufio.NewReader(body)}}
	return s
}

// StreamRequest makes a request whose response is a stream of events. The stream
// must be closed unless it is read to its end.
func StreamRequest[T any](ctx context.Context, c *Client, method, path string, body any, opts ...RequestOption) (*Stream[T], error) {
	resp, err := StreamingRequest[T](ctx, c, method, path, body, opts...)
	if err != nil {
		return nil, err
	}
	return NewStream[T](resp.BaseAPIResponse), nil
}

// Next moves to the next event that has data. It returns false at the end of the
// stream or on an error.
func (s *Stream[T]) Next() bool {
	for !s.done {
		event, err := s.decoder.next()
		if err == nil && event.Data == "" {
			continue
		}
		var value T
		if err == nil {
			err = json.Unmarshal([]byte(event.Data), &value)
		}
		if err == nil {
			s.current = value
			return true
		}
		if err != io.EOF {
			s.err = err
		}
		s.done = true
		s.Close()
	}
	return false
}

// Current returns the value [Stream.Next] moved to.
func (s *Stream[T]) Current() T { return s.current }

// Err returns the error that ended the stream, if any.
func (s *Stream[T]) Err() error { return s.err }

// Close ends the stream and frees the connection.
func (s *Stream[T]) Close() error { return s.Response.Close() }

// All iterates over the rest of the stream and then closes it. An error is the
// last item.
func (s *Stream[T]) All() iter.Seq2[T, error] {
	return func(yield func(T, error) bool) {
		defer s.Close()
		for s.Next() {
			if !yield(s.current, nil) {
				return
			}
		}
		if s.err != nil {
			var zero T
			yield(zero, s.err)
		}
	}
}
