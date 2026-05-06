package sf

import (
	"encoding/json"
	"github.com/micronetbd/file-sync-indexer/internal/path"
)

type File struct {
	ID               string `json:"ID"`
	Name             string `json:"Name"`
	FolderPath       string `json:"litify_docs__Folder_Path__c"`
	RelatedApiName   string `json:"litify_docs__Related_To_Api_Name__c"`
	RelatedID        string `json:"litify_docs__Related_To__c"`
	VersionID        string `json:"litify_docs__Version_Id__c"`
	Size             int    `json:"litify_docs__File_Size__c"`
	LastModifiedDate string `json:"LastModifiedDate"`
}

func (f *File) SafeName() string {
	name := path.SanitizeString(f.Name)
	if len(name) == 0 {
		return f.ID
	}
	return name
}

func (f *File) SafePath() (res string) {
	if f.FolderPath == "" {
		return
	}

	var dirs []string
	err := json.Unmarshal([]byte(f.FolderPath), &dirs)
	if err != nil {
		return
	}

	res = path.SanitizeSlice(dirs)
	return
}
