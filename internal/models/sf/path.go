package sf

import (
	"errors"
	"fmt"
	"github.com/micronetbd/file-sync-indexer/internal/path"
)

func getClientName(client *Client) string {
	if client == nil {
		return ""
	}

	if client.FirstName != "" && client.LastName != "" {
		return fmt.Sprintf("%s, %s", client.LastName, client.FirstName)
	}

	if client.Name != "" {
		return client.Name
	}

	return ""
}

func getFolderPath(objectName, clientName, partyName string) (s string, err error) {
	if clientName != "" && partyName != "" {
		s = fmt.Sprintf("%s - %s - %s", clientName, partyName, objectName)
	} else if clientName != "" {
		s = fmt.Sprintf("%s - %s", clientName, objectName)
	} else if partyName != "" {
		s = fmt.Sprintf("%s - %s", partyName, objectName)
	} else {
		s = objectName
	}

	s = path.SanitizeString(s)

	if s == "" {
		err = errors.New("empty path")
	}

	return
}

func ForMatter(matter *Matter, client *Client, party *Client) (s string, err error) {
	clientName := getClientName(client)
	partyName := getClientName(party)

	folder, err := getFolderPath(matter.Name, clientName, partyName)
	if err == nil {
		var rootFolder string
		if partyName != "" || matter.IsPipArb() {
			rootFolder = matterPipArbFolder
		} else {
			rootFolder = matterBaseFolder
		}

		s = rootFolder + "/" + folder
	}

	return
}

func ForIntake(intake *Intake, client *Client, party *Client) (s string, err error) {
	clientName := getClientName(client)
	partyName := getClientName(party)

	folder, err := getFolderPath(intake.Name, clientName, partyName)
	if err == nil {
		var rootFolder string
		if partyName != "" || intake.IsPipArb() {
			rootFolder = intakePipArbFolder
		} else {
			rootFolder = intakeBaseFolder
		}

		s = rootFolder + "/" + folder
	}

	return
}
