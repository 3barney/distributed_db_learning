package admin

import (
	"context"
	"net/http"
	"time"
)

type Limits struct {
	MaxFrameBytes  int
	MaxConnections int
	RequestTimeout time.Duration
}

func (l Limits) Validate() error {
	panic("TODO: reject invalid resource bounds before starting the server")
}

type Authorizer interface {
	Authorize(ctx context.Context, credential, operation string) error
}

type BasicAuth struct {
	// TODO: supply trusted credential configuration without logging the credential.
}

func (a *BasicAuth) Authorize(ctx context.Context, credential, operation string) error {
	panic("TODO: authenticate the caller and authorize the requested admin operation")
}

type Status struct {
	Ready  bool
	Reason string
}

// Service owns the admin boundary and the in-flight work it must drain.
type Service struct {
	Auth   Authorizer
	Limits Limits
}

func (s *Service) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	panic("TODO: authenticate administrative actions and enforce request bounds")
}

func (s *Service) Health(ctx context.Context) (Status, error) {
	panic("TODO: report whether the node can serve its documented operations")
}

func (s *Service) Shutdown(ctx context.Context) error {
	panic("TODO: stop admission, drain pending work, and close durable state")
}
