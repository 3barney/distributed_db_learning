// Package network defines the single-node AtlasDB wire operations.
package network

import (
	"context"
	"io"
	"net"

	"atlasdb/internal/storage"
)

type Operation string

const (
	Get    Operation = "GET"
	Put    Operation = "PUT"
	Delete Operation = "DELETE"
	CAS    Operation = "CAS"
	Batch  Operation = "BATCH"
)

type Request struct {
	ClientID  string
	RequestID uint64
	Op        Operation
	Key       []byte
	Value     []byte
	Expected  storage.ExpectedValue
	Batch     []storage.Mutation
}

type Response struct {
	RequestID uint64
	Value     []byte
	Found     bool
	Swapped   bool
	Error     string
}

type Handler interface {
	Handle(ctx context.Context, req Request) (Response, error)
}

type LocalStore interface {
	storage.Engine
	CompareAndSwap(key []byte, expected storage.ExpectedValue, replacement []byte) (bool, error)
}

type LocalHandler struct {
	Store LocalStore
}

func (h *LocalHandler) Handle(ctx context.Context, req Request) (Response, error) {
	panic("TODO: dispatch a single-node request and return its outcome")
}

var _ Handler = (*LocalHandler)(nil)

type FrameCodec struct {
	MaxPayload uint32
}

func (codec FrameCodec) ReadFrame(r io.Reader) ([]byte, error) {
	panic("TODO: validate the length and read exactly one frame")
}

func (codec FrameCodec) WriteFrame(w io.Writer, payload []byte) error {
	panic("TODO: frame a bounded payload")
}

type Server struct {
	Handler Handler
	Codec   FrameCodec
}

func (s *Server) Serve(ctx context.Context, listener net.Listener) error {
	panic("TODO: serve framed requests until shutdown")
}

type Client struct {
	// TODO: store the connection, codec, and request synchronization here.
}

func Dial(ctx context.Context, address string, codec FrameCodec) (*Client, error) {
	panic("TODO: establish a TCP connection within the caller's deadline")
}

func (c *Client) Call(ctx context.Context, req Request) (Response, error) {
	panic("TODO: send a framed request and handle timeouts and ambiguous responses")
}

func (c *Client) Close() error {
	panic("TODO: release the connection")
}
