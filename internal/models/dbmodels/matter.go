package dbmodels

type Matter struct {
	ID              string
	Name            string
	CaseType        *string
	ClientID        *string
	PartyID         *string
	Path            string
	PathStatus      Status
	RealPath        *string
	Structure       *string
	StructureStatus Status
	StatusText      string
}
