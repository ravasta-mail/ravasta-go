package ravasta

import "time"

// Stream is the kind of email; streams do not share sending controls.
type Stream string

const (
	StreamTransactional Stream = "transactional"
	StreamMarketing     Stream = "marketing"
	StreamPromotional   Stream = "promotional"
)

// SendEmailRequest is one message. Give Subject with HTML, Text or both; or
// give TemplateID alone, which sends that template's published version.
type SendEmailRequest struct {
	From    string            `json:"from"`
	To      []string          `json:"to"`
	Cc      []string          `json:"cc,omitempty"`
	Bcc     []string          `json:"bcc,omitempty"`
	ReplyTo []string          `json:"reply_to,omitempty"`
	Subject string            `json:"subject,omitempty"`
	HTML    string            `json:"html,omitempty"`
	Text    string            `json:"text,omitempty"`
	Headers map[string]string `json:"headers,omitempty"`
	Tags    map[string]string `json:"tags,omitempty"`
	// Stream defaults on the server to transactional, or to the template's
	// category when TemplateID is set.
	Stream Stream `json:"stream,omitempty"`
	// TemplateID replaces Subject, HTML and Text, which must then be empty.
	TemplateID   string        `json:"template_id,omitempty"`
	TemplateData *TemplateData `json:"template_data,omitempty"`
	// Attachments are up to 10 files, at most 25 MB together.
	Attachments []Attachment `json:"attachments,omitempty"`
}

// Attachment is a file sent with a message. Content is the file's bytes;
// it is put in base64 for you.
type Attachment struct {
	Filename string `json:"filename"`
	Content  []byte `json:"content"`
	// ContentType is worked out from the content when empty.
	ContentType string `json:"content_type,omitempty"`
	// ContentID makes the file a picture shown inside the HTML body:
	// <img src="cid:logo"> for "logo".
	ContentID string `json:"content_id,omitempty"`
}

// TemplateData holds the values for a template's merge tags. Fields fills
// the {{fields.<key>}} tags; its values are strings, numbers or booleans.
type TemplateData struct {
	FirstName string `json:"first_name,omitempty"`
	LastName  string `json:"last_name,omitempty"`
	// Email defaults to the first To address.
	Email  string         `json:"email,omitempty"`
	Fields map[string]any `json:"fields,omitempty"`
}

// EmailReceipt is what the API returns for an accepted message.
type EmailReceipt struct {
	ID       string `json:"id"`
	Status   string `json:"status"`
	Stream   Stream `json:"stream"`
	TestMode bool   `json:"test_mode"`
	// Replayed is true when the answer is the stored response of an earlier
	// request with the same idempotency key (Idempotent-Replayed header).
	Replayed bool `json:"-"`
}

// MessageRecipient is the delivery state of one recipient.
type MessageRecipient struct {
	Email         string     `json:"email"`
	Type          string     `json:"type"`
	Status        string     `json:"status"`
	Reason        string     `json:"reason,omitempty"`
	AcceptedAt    *time.Time `json:"accepted_at"`
	DeliveredAt   *time.Time `json:"delivered_at"`
	HardBouncedAt *time.Time `json:"hard_bounced_at"`
	SoftBouncedAt *time.Time `json:"soft_bounced_at"`
	ComplainedAt  *time.Time `json:"complained_at"`
	CancelledAt   *time.Time `json:"cancelled_at"`
	FailedAt      *time.Time `json:"failed_at"`
}

// Message is a submitted email. The body is never returned.
type Message struct {
	ID             string             `json:"id"`
	Status         string             `json:"status"`
	Reason         string             `json:"reason,omitempty"`
	Stream         Stream             `json:"stream"`
	From           string             `json:"from"`
	Subject        string             `json:"subject"`
	To             string             `json:"to"`
	RecipientCount int                `json:"recipient_count"`
	TestMode       bool               `json:"test_mode"`
	SubmittedAt    time.Time          `json:"submitted_at"`
	Recipients     []MessageRecipient `json:"recipients,omitempty"`
}

// Event is one entry of the delivery event ledger.
type Event struct {
	ID         string    `json:"id"`
	EmailID    string    `json:"email_id"`
	Type       string    `json:"type"`
	Recipient  string    `json:"recipient,omitempty"`
	Stream     Stream    `json:"stream"`
	Detail     string    `json:"detail,omitempty"`
	TestMode   bool      `json:"test_mode"`
	OccurredAt time.Time `json:"occurred_at"`
}

// Usage is this month's sending against the quota.
type Usage struct {
	PeriodStart     time.Time `json:"period_start"`
	PeriodEnd       time.Time `json:"period_end"`
	EmailsSubmitted int64     `json:"emails_submitted"`
	EmailsSent      int64     `json:"emails_sent"`
	MonthlyQuota    int64     `json:"monthly_quota"`
	Remaining       int64     `json:"remaining"`
	// CreditBalance is the prepaid credits that can be spent now; Remaining
	// already includes them.
	CreditBalance int64 `json:"credit_balance"`
}

// DNSRecord is one record a domain needs, with the result of its last check.
type DNSRecord struct {
	Purpose       string     `json:"purpose"`
	Type          string     `json:"type"`
	Name          string     `json:"name"`
	Value         string     `json:"value"`
	Priority      *int       `json:"priority,omitempty"`
	Status        string     `json:"status"`
	LastCheckedAt *time.Time `json:"last_checked_at"`
	Problem       string     `json:"problem,omitempty"`
	ProblemCode   string     `json:"problem_code,omitempty"`
}

// Domain is a sending domain.
type Domain struct {
	ID             string      `json:"id"`
	Name           string      `json:"name"`
	Status         string      `json:"status"`
	SendingEnabled bool        `json:"sending_enabled"`
	VerifiedAt     *time.Time  `json:"verified_at"`
	LastCheckedAt  *time.Time  `json:"last_checked_at"`
	CreatedAt      time.Time   `json:"created_at"`
	DNSRecords     []DNSRecord `json:"dns_records,omitempty"`
}

// CreateWebhookRequest registers an endpoint. Empty EventTypes means all.
type CreateWebhookRequest struct {
	URL         string   `json:"url"`
	Description string   `json:"description,omitempty"`
	EventTypes  []string `json:"event_types,omitempty"`
}

// Webhook is an endpoint. SigningSecret is present only in the response to
// creating it; store it then.
type Webhook struct {
	ID              string    `json:"id"`
	URL             string    `json:"url"`
	Description     string    `json:"description"`
	EventTypes      []string  `json:"event_types"`
	Enabled         bool      `json:"enabled"`
	CreatedAt       time.Time `json:"created_at"`
	LastEventStatus *string   `json:"last_event_status"`
	SigningSecret   string    `json:"signing_secret,omitempty"`
}
