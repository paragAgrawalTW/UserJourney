package main

import (
	"database/sql"
	"time"
)

type JourneyState string

const (
	StatePanPending     JourneyState = "PAN_PENDING"
	StateDobPending     JourneyState = "DOB_PENDING"
	StateAddressPending JourneyState = "ADDRESS_PENDING"
	StateCompleted      JourneyState = "COMPLETED"
)

func (s JourneyState) NextStep() string {
	switch s {
	case StatePanPending:
		return "pan"
	case StateDobPending:
		return "dob"
	case StateAddressPending:
		return "address"
	case StateCompleted:
		return "completed"
	default:
		return ""
	}
}

type UserJourney struct {
	ID        int64          `json:"id"`
	Mobile    string         `json:"mobile"`
	PAN       sql.NullString `json:"-"`
	DOB       sql.NullTime   `json:"-"`
	Address   sql.NullString `json:"-"`
	State     JourneyState   `json:"state"`
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
}

type JourneyResponse struct {
	Mobile   string `json:"mobile"`
	PAN      string `json:"pan,omitempty"`
	DOB      string `json:"dob,omitempty"`
	Address  string `json:"address,omitempty"`
	State    string `json:"state"`
	NextStep string `json:"next_step"`
}

func (u *UserJourney) ToResponse() JourneyResponse {
	resp := JourneyResponse{
		Mobile:   u.Mobile,
		State:    string(u.State),
		NextStep: u.State.NextStep(),
	}

	if u.PAN.Valid {
		resp.PAN = u.PAN.String
	}
	if u.DOB.Valid {
		resp.DOB = u.DOB.Time.Format("2006-01-02")
	}
	if u.Address.Valid {
		resp.Address = u.Address.String
	}

	return resp
}

type StartRequest struct {
	Mobile string `json:"mobile"`
}

type PANRequest struct {
	Mobile string `json:"mobile"`
	PAN    string `json:"pan"`
}

type DOBRequest struct {
	Mobile string `json:"mobile"`
	DOB    string `json:"dob"`
}

type AddressRequest struct {
	Mobile  string `json:"mobile"`
	Address string `json:"address"`
}
