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

func GetTasks(text string, user *string, status *string) []Ticket {
	allUsers := strings.Split(text, "\n")
	res := make([]Ticket, len(allUsers))
	for i := 0; i < len(allUsers); i++ {
		useri := strings.Split(allUsers[i], "_")
		if len(useri) != 4 || len(useri[0]) < 6 || useri[0][:6] != "TICKET" {
			continue
		}
		timeStamp, err := time.Parse(useri[3], "2024-01-01")
		if err != nil {
			continue
		}
		if *user == useri[1] || user == nil && status == nil || *status == useri[2] {
			res = append(res, Ticket{Ticket: useri[0], User: useri[1], Status: useri[2], Date: timeStamp})
		}
	}
	return res
}