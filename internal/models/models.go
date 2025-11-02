package models

type Dialog struct {
	From string `json:"from_user_id"`
	To   string `json:"to_user_id"`
	Text string `json:"text"`
}
