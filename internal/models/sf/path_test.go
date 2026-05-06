package sf

import (
	"github.com/stretchr/testify/assert"
	"testing"
)

func TestGetClientName(t *testing.T) {
	type T struct {
		client   Client
		expected string
	}

	var cases = []T{
		{
			Client{
				ID:        "s1d2f3g4",
				FirstName: "Alex",
				LastName:  "Robinbad",
				Name:      "Alex Robinbad",
			},
			"Robinbad, Alex",
		},

		{
			Client{
				ID:        "s1d2f3g4",
				FirstName: "",
				LastName:  "",
				Name:      "Alex Robinbad",
			},
			"Alex Robinbad",
		},
	}

	for _, c := range cases {
		assert.Equal(t, c.expected, getClientName(&c.client))
	}
}

func TestGetFolderPath(t *testing.T) {
	type T struct {
		args     [3]string
		expected string
	}

	var cases = []T{
		{
			[3]string{"MAT-123", "Robinbad, Alex", "Marc'O Polo"},
			"Robinbad, Alex - Marc'O Polo - MAT-123",
		},
		{
			[3]string{"MAT-123", "Robinbad, Alex", ""},
			"Robinbad, Alex - MAT-123",
		},
		{
			[3]string{"MAT-123", "", "Marc'O Polo"},
			"Marc'O Polo - MAT-123",
		},
		{
			[3]string{"MAT-123", "", ""},
			"MAT-123",
		},
		{
			[3]string{"", "", ""},
			"",
		},
		{
			[3]string{"MAT-123 ", " Robinbad, Alex", ""},
			"Robinbad, Alex - MAT-123",
		},
	}

	for _, c := range cases {
		received, _ := getFolderPath(c.args[0], c.args[1], c.args[2])
		assert.Equal(t, c.expected, received)
	}
}

func TestForMatter(t *testing.T) {
	matter := Matter{
		ID:       "a1s2d3f4",
		ClientID: "client",
		Name:     "MAT-123",
		IntakeID: "",
		CaseType: "Incident",
	}

	matterPipArb := Matter{
		ID:       "a1s2d3f4",
		ClientID: "client",
		Name:     "MAT-123",
		IntakeID: "",
		CaseType: "PIP Arb",
	}

	client := Client{
		ID:        "s1d2f3g4",
		FirstName: "Alex",
		LastName:  "Robinbad",
		Name:      "Alex Robinbad",
	}

	party := Client{
		ID:        "s1d2f3g5",
		FirstName: "",
		LastName:  "",
		Name:      "Marc'o Polo",
	}

	t.Run("default (full)", func(t *testing.T) {
		received, _ := ForMatter(&matter, &client, nil)
		expected := "Matters/Robinbad, Alex - MAT-123"
		assert.Equal(t, expected, received)
	})

	t.Run("pip arb (full)", func(t *testing.T) {
		received, _ := ForMatter(&matterPipArb, &client, &party)
		expected := "PIP Arb Matters/Robinbad, Alex - Marc'o Polo - MAT-123"
		assert.Equal(t, expected, received)
	})

	t.Run("pip arb (party)", func(t *testing.T) {
		received, _ := ForMatter(&matter, &client, &party)
		expected := "PIP Arb Matters/Robinbad, Alex - Marc'o Polo - MAT-123"
		assert.Equal(t, expected, received)
	})

	t.Run("pip arb (no party)", func(t *testing.T) {
		received, _ := ForMatter(&matterPipArb, &client, nil)
		expected := "PIP Arb Matters/Robinbad, Alex - MAT-123"
		assert.Equal(t, expected, received)
	})
}

func TestForIntake(t *testing.T) {
	intake := Intake{
		ID:       "a1s2d3f4",
		ClientID: "client",
		Name:     "MAT-123",
		MatterID: "",
		CaseType: "Incident",
	}

	intakePipArb := Intake{
		ID:       "a1s2d3f4",
		ClientID: "client",
		Name:     "MAT-123",
		MatterID: "",
		CaseType: "PIP Arb",
	}

	client := Client{
		ID:        "s1d2f3g4",
		FirstName: "Alex",
		LastName:  "Robinbad",
		Name:      "Alex Robinbad",
	}

	party := Client{
		ID:        "s1d2f3g5",
		FirstName: "",
		LastName:  "",
		Name:      "Marc'o Polo",
	}

	t.Run("default (full)", func(t *testing.T) {
		received, _ := ForIntake(&intake, &client, nil)
		expected := "Intakes - Unconverted/Robinbad, Alex - MAT-123"
		assert.Equal(t, expected, received)
	})

	t.Run("pip arb (full)", func(t *testing.T) {
		received, _ := ForIntake(&intakePipArb, &client, &party)
		expected := "PIP Arb Intakes - Unconverted/Robinbad, Alex - Marc'o Polo - MAT-123"
		assert.Equal(t, expected, received)
	})

	t.Run("pip arb (party)", func(t *testing.T) {
		received, _ := ForIntake(&intake, &client, &party)
		expected := "PIP Arb Intakes - Unconverted/Robinbad, Alex - Marc'o Polo - MAT-123"
		assert.Equal(t, expected, received)
	})

	t.Run("pip arb (no party)", func(t *testing.T) {
		received, _ := ForIntake(&intakePipArb, &client, nil)
		expected := "PIP Arb Intakes - Unconverted/Robinbad, Alex - MAT-123"
		assert.Equal(t, expected, received)
	})
}
