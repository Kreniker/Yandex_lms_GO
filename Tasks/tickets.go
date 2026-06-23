package main
import (
    "strings"
    "time"
		"fmt"
)
type Ticket struct {
	Ticket string
	User   string
	Status string
	Date   time.Time
}

func GetTasks(text string, user *string, status *string) []Ticket {
	allUsers := strings.Split(text, "\n")
	var res []Ticket
	for i := 0; i < len(allUsers); i++ {
		line := strings.TrimSpace(allUsers[i])
		useri := strings.Split(line, "_")
		if len(useri) != 4 || len(useri[0]) < 6 || useri[0][:6] != "TICKET" {
			continue
		}
		timeStamp, err := time.Parse("2006-01-02", useri[3])
		statusText := useri[2]
		if !(statusText == "Готово" || statusText == "В работе" || statusText == "Не будет сделано") {
			continue
		}
		if err != nil {
			continue
		}
		if (user == nil || *user == useri[1])  && (status == nil || *status == useri[2]) {
			res = append(res, Ticket{Ticket: useri[0], User: useri[1], Status: useri[2], Date: timeStamp})
		}
	}
	return res
}

func main() {
	text := "TICKET-12345_Паша Попов_Готово_2024-01-01\nTICKET-12346_Иван Иванов_В работе_2024-01-02\nTICKET-12347_Анна Смирнова_Не будет сделано_2024-01-03\nTICKET-12348_Паша Попов_В работе_2024-01-04"
	user := "Паша Попов"
	tasks := GetTasks(text, &user, nil)
	fmt.Println(tasks)
}