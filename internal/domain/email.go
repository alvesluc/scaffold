package domain

type EmailData struct {
	To      string
	Subject string
	Body    string
}

type EmailSender interface {
	Send(data EmailData) error
}
