// SPDX-License-Identifier: MIT
// SPDX-FileCopyrightText: 2026 Steadybit GmbH

package extpreflight

import (
	"errors"
	"time"
)

type changeTicketStatus string

const (
	changeTicketApproved changeTicketStatus = "approved"
	changeTicketPending  changeTicketStatus = "pending"
	changeTicketRejected changeTicketStatus = "rejected"
	changeTicketUnknown  changeTicketStatus = "unknown"
)

type changeTicket struct {
	Status     changeTicketStatus
	ApprovedBy string
}

// changeSystem is what the change ticket preflight needs from a change management system. In
// your extension, this is where the calls to your ITSM tool go.
type changeSystem interface {
	// lookup returns the ticket. attempt counts the lookups of one preflight execution, starting at 1.
	lookup(ticketId string, attempt int) (changeTicket, error)
	// hasOpenIncident reports whether an incident is open that should stop running experiments.
	hasOpenIncident(experimentRunningFor time.Duration) bool
}

// mockChangeSystem stands in for a real change management system, so that the scaffold runs
// without one. It knows four tickets:
//
//   - CHG-1001 is approved.
//   - CHG-1002 is waiting for approval on the first two lookups and approved from the third.
//   - CHG-1003 is rejected.
//   - CHG-9999 makes the lookup fail, like a change system that cannot be reached.
type mockChangeSystem struct {
	// incidentAfter makes the mock report an incident once an experiment has been running this long. 0 turns it off.
	incidentAfter time.Duration
}

func (m *mockChangeSystem) lookup(ticketId string, attempt int) (changeTicket, error) {
	switch ticketId {
	case "CHG-1001":
		return changeTicket{Status: changeTicketApproved, ApprovedBy: "Change Advisory Board"}, nil
	case "CHG-1002":
		if attempt < 3 {
			return changeTicket{Status: changeTicketPending}, nil
		}
		return changeTicket{Status: changeTicketApproved, ApprovedBy: "Change Advisory Board"}, nil
	case "CHG-1003":
		return changeTicket{Status: changeTicketRejected}, nil
	case "CHG-9999":
		return changeTicket{}, errors.New("change system did not answer")
	default:
		return changeTicket{Status: changeTicketUnknown}, nil
	}
}

func (m *mockChangeSystem) hasOpenIncident(experimentRunningFor time.Duration) bool {
	return m.incidentAfter > 0 && experimentRunningFor > m.incidentAfter
}
