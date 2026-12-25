package harness

import (
	"fmt"
	"time"
)

// Ticket is the subset of ticket responses used by tests.
type Ticket struct {
	ID            string     `json:"id"`
	QueueNumber   string     `json:"queueNumber"`
	Status        string     `json:"status"`
	StatusReason  *string    `json:"statusReason"`
	CustomerAlias string     `json:"customerAlias"`
	MaskedPhone   string     `json:"maskedPhone"`
	Source        string     `json:"source"`
	VisitDate     string     `json:"visitDate"`
	CanCancel     bool       `json:"canCancel"`
	Actions       []string   `json:"actions"`
	RestoreUntil  *time.Time `json:"restoreUntil"`
	Queue         *struct {
		Ahead           int        `json:"ahead"`
		EstimatedCallAt *time.Time `json:"estimatedCallAt"`
		ActiveCounters  int        `json:"activeCounters"`
		Flags           []string   `json:"flags"`
	} `json:"queue"`
	CheckIn *struct {
		OpensAt    time.Time `json:"opensAt"`
		DeadlineAt time.Time `json:"deadlineAt"`
	} `json:"checkIn"`
	Call *struct {
		CounterNumber int `json:"counterNumber"`
		CallNumber    int `json:"callNumber"`
	} `json:"call"`
	Counter *struct {
		Number int `json:"number"`
	} `json:"counter"`
	Alerts *struct {
		BrowserEnabled bool `json:"browserEnabled"`
		Recent         []struct {
			ID              string  `json:"id"`
			Kind            string  `json:"kind"`
			BrowserIntentID *string `json:"browserIntentId"`
		} `json:"recent"`
	} `json:"alerts"`
}

// Issued is a creation response.
type Issued struct {
	PublicID string `json:"publicId"`
	Ticket   Ticket `json:"ticket"`
}

// Booking builds a valid registration. person keeps phone numbers distinct.
func Booking(serviceID, date string, person int) map[string]any {
	return map[string]any{"serviceId": serviceID, "visitDate": date, "fullName": fmt.Sprintf("Pelanggan Contoh %c", 'A'+person%26), "phone": fmt.Sprintf("0812%08d", person),
		"consent": true, "consentVersion": "PRIVACY_POLICY_V1"}
}

// WalkIn registers a present customer and checks them in.
func (c *Client) WalkIn(serviceID string, person int) Issued {
	c.env.T.Helper()
	body := Booking(serviceID, c.env.Today(), person)
	body["checkIn"] = true
	issued := Decode[Issued](c.env.T, c.Post("/api/v1/staff/queues", body))
	if issued.Ticket.Status != "CHECKED_IN" {
		c.env.T.Fatalf("walk-in status = %s", issued.Ticket.Status)
	}
	return issued
}

// Today is the local date in Jakarta.
func (e *Env) Today() string {
	return e.Clock.Now().In(time.FixedZone("WIB", 7*3600)).Format(time.DateOnly)
}

// OpenCounter starts a session at a Jakarta counter.
func (c *Client) OpenCounter(number int) string {
	c.env.T.Helper()
	return Decode[struct {
		ID string `json:"id"`
	}](c.env.T, c.Post("/api/v1/staff/counter-sessions", map[string]string{"counterId": c.env.Counter("JKT", number)})).ID
}

// Next calls the next ticket.
func (c *Client) Next() Ticket {
	c.env.T.Helper()
	return Decode[Ticket](c.env.T, c.Post("/api/v1/staff/queues/next", nil))
}

// Act performs one staff action on a ticket.
func (c *Client) Act(ticketID, action string, body any) Response {
	return c.Post("/api/v1/staff/queues/"+ticketID+"/"+action, body)
}

// Status reads the authoritative status.
func (e *Env) Status(ticketID string) string {
	e.T.Helper()
	return Value[string](e, `SELECT status FROM queue_tickets WHERE id = $1`, ticketID)
}
