package security

import "time"

// Action نوع حکم امنیتی را مشخص می‌کند
type Action int

const (
	ActionAllow   Action = iota // 0: مجاز
	ActionDelete                // 1: حذف پیام
	ActionTimeout               // 2: سایلنت/محدود کردن کاربر
	ActionBan                  // 3: مسدودسازی کاربر
)

// MessageContext تمام اطلاعاتی است که موتور امنیت برای بررسی پیام نیاز دارد
type MessageContext struct {
	GuildID   string
	ChannelID string
	UserID    string
	MessageID string
	Content   string
	Timestamp time.Time
}

// Decision نتیجه و حکم نهایی موتور امنیتی است
type Decision struct {
	Action Action
	Reason string
}

