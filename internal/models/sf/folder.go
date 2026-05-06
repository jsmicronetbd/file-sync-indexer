package sf

import "encoding/json"

type Folder struct {
	ID        string `json:"ID"`
	Structure string `json:"litify_docs__Folder_Structure__c"`
	RelatedID string `json:"litify_docs__Record_Id__c"`
}

type FolderStructureItem struct {
	Name       string                `json:"name"`
	Subfolders []FolderStructureItem `json:"subfolders"`
}

func ParseStructure(value string) ([]FolderStructureItem, error) {
	var res []FolderStructureItem
	err := json.Unmarshal([]byte(value), &res)
	if err != nil {
		return []FolderStructureItem{}, err
	}
	return res, nil
}

func (f Folder) Parse() ([]FolderStructureItem, error) {
	return ParseStructure(f.Structure)
}
