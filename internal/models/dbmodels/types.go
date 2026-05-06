package dbmodels

type Status int

const (
	UNKNOWN Status = iota // needs processing
	OK             = 1    // processed successfully
	ERROR          = 2    // errored
	PENDING        = 3    // is being processed
	LOCKED         = 4    // special intake status when it is no longer expected to receive updates
	MOVING         = 5    // pending status for moving intake
	BLOCKED        = 6    // status used to temporarily block records from any ops
)
