package main

import (
	"strings"
	"time"
)

type Ticket struct {
	Ticket string
	User   string
	Status string
	Date   time.Time
}

const ticketLen = 4
const (
	StatusDone      = "Готово"
	StatusWork      = "В работе"
	StatusNeverDone = "Не будет сделано"
)

func GetTasks(text string, user *string, status *string) []Ticket {
	messages := strings.Split(text, "\n")
	tickets := make([]Ticket, 0, len(messages))

	for _, message := range messages {
		ticket := strings.Split(message, "_")
		if len(ticket) != ticketLen {
			continue
		}

		var (
			t = strings.TrimSpace(ticket[0])
			u = strings.TrimSpace(ticket[1])
			s = strings.TrimSpace(ticket[2])
			d = strings.TrimSpace(ticket[3])
		)

		if !strings.HasPrefix(t, "TICKET") {
			continue
		}

		if s != StatusDone && s != StatusWork && s != StatusNeverDone {
			continue
		}

		timeStamp, err := time.Parse("2006-01-02", d)
		if err != nil {
			continue
		}

		if user != nil && *user != u {
			continue
		}

		if status != nil && *status != s {
			continue
		}

		tickets = append(tickets, Ticket{
			Ticket: t,
			User:   u,
			Status: s,
			Date:   timeStamp,
		})
	}

	return tickets
}
