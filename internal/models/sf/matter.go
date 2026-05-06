package sf

type Matter struct {
	ID         string `json:"ID"`
	ClientID   string `json:"litify_pm__Client__c"`
	Name       string `json:"Name"`
	IntakeID   string `json:"litify_pm__Primary_Intake__c"`
	CaseType   string `json:"Case_Type_Name__c"`
	StatusText string `json:"litify_pm__Status__c"`
}

func (m Matter) IsPipArb() bool {
	return m.CaseType == "PIP Arb"
}

func (m Matter) Closed() bool {
	// @todo more statuses
	return m.StatusText == "Closed"
}
