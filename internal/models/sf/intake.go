package sf

type Intake struct {
	ID         string `json:"ID"`
	ClientID   string `json:"litify_pm__Client__c"`
	Name       string `json:"Name"`
	MatterID   string `json:"litify_pm__Matter__c"`
	CaseType   string `json:"Case_Type_text__c"`
	StatusText string `json:"litify_pm__Status__c"`
}

func (i Intake) IsPipArb() bool {
	return i.CaseType == "PIP Arb"
}

func (i Intake) Closed() bool {
	// @todo more statuses
	return i.StatusText == "Closed"
}
