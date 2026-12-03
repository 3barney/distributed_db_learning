// Package crash provides injection points for deterministic local recovery tests.
package crash

// Point names a write, sync, manifest, application, or reply boundary.
type Point = string

// Hook lets the test choose a failure boundary. Production code chooses how to supply it.
type Hook func(Point) error

// Exercise runs setup, a single injected failure, reopen, and a learner-provided check.
func Exercise(at Point, run func(Hook) error, reopen func() error, check func() error) error {
	panic("TODO: isolate the fixture, trigger the selected boundary, reopen, and check durable effects")
}
