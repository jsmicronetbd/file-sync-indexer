package dbmodels

type Intake struct {
	ID              string
	Name            string
	CaseType        *string
	ClientID        *string
	PartyID         *string
	MatterID        *string
	Path            string
	PathStatus      Status
	RealPath        *string
	Structure       *string
	StructureStatus Status
	StatusText      string
}

type IntakeMove struct {
	Name string
	Path string
	Dest string
}
