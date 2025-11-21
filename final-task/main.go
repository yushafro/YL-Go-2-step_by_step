package main

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"io"
	"strings"
	"time"
)

type Ticket struct {
	Ticket string    `json:"ticket"`
	User   string    `json:"user"`
	Status string    `json:"status"`
	Date   time.Time `json:"date"`
}

const ticketLen = 4
const (
	StatusDone      = "Готово"
	StatusWork      = "В работе"
	StatusNeverDone = "Не будет сделано"
)

func GetTasks(
	ctx context.Context,
	r io.Reader,
	w io.Writer,
	user *string,
	status *string,
	timeout time.Duration,
) error {
	w.Write([]byte("["))
	defer w.Write([]byte("]"))

	firstToken := true
	scanner := bufio.NewScanner(r)
	for scanner.Scan() {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(timeout):
			return errors.New("timeout")
		default:
			message := strings.Split(scanner.Text(), "_")

			if len(message) != ticketLen {
				continue
			}

			var (
				t = strings.TrimSpace(message[0])
				u = strings.TrimSpace(message[1])
				s = strings.TrimSpace(message[2])
				d = strings.TrimSpace(message[3])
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

			ticket := Ticket{
				Ticket: t,
				User:   u,
				Status: s,
				Date:   timeStamp,
			}
			data, err := json.Marshal(&ticket)
			if err != nil {
				return err
			}

			if !firstToken {
				w.Write([]byte{','})
			} else {
				firstToken = false
			}

			_, err = w.Write(data)
			if err != nil {
				return err
			}
		}
	}

	if err := scanner.Err(); err != nil {
		return err
	}

	return nil
}
