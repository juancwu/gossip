package protocol

type Message struct {
	Type    string `json:"type"`
	Sender  string `json:"sender"`
	Target  string `json:"target"`
	Content string `json:"content"`
}
