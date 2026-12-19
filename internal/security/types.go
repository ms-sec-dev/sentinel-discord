package security

import "time"

type Action int

const (
	ActionAllow Action = iota
	ActionDelete
	ActionTimeout
	ActionBan
)

type MessageContext struct {
	GuildID   string
	ChannelID string
	UserID    string
	MessageID string
	Content   string
	Timestamp time.Time
}

type Decision struct {
	Action Action
	Reason string
}
