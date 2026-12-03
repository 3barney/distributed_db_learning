package raft

import "atlasdb/internal/raft/snapshot"

func (m *MemoryMachine) Checkpoint() (snapshot.Image, error) {
	panic("TODO: capture applied state and client outcomes at one log boundary")
}

func (m *MemoryMachine) Restore(image snapshot.Image) error {
	panic("TODO: install an applied prefix and restore its retry information")
}

func (n *Node) Compact() error {
	panic("TODO: create and persist an eligible snapshot and truncate the covered prefix")
}

func (n *Node) HandleInstall(request snapshot.InstallRequest) (snapshot.InstallReply, error) {
	panic("TODO: install a follower snapshot at a consistent boundary")
}

func (n *Node) HandleInstallReply(from NodeID, request snapshot.InstallRequest, reply snapshot.InstallReply) error {
	panic("TODO: resume replication from the follower's installed prefix")
}
