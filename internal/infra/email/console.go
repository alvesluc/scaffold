package email

import (
	"doce-controle/internal/domain"
	"log"
)

type ConsoleEmailSender struct{}

var _ domain.EmailSender = (*ConsoleEmailSender)(nil)

func NewConsoleEmailSender() *ConsoleEmailSender {
	return &ConsoleEmailSender{}
}

func (s *ConsoleEmailSender) Send(data domain.EmailData) error {
	log.Println("----------------------------------------------------")
	log.Printf("TO: %s", data.To)
	log.Printf("SUBJECT: %s", data.Subject)
	log.Printf("BODY: \n%s", data.Body)
	log.Println("----------------------------------------------------")
	return nil
}
