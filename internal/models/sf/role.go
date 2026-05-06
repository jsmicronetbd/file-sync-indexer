package sf

type MatterRole struct {
	ID        string `json:"litify_pm__Party__c"`
	RelatedID string `json:"litify_pm__Matter__c"`
}

type IntakeRole struct {
	ID        string `json:"litify_pm__Party__c"`
	RelatedID string `json:"litify_pm__Intake__c"`
}
