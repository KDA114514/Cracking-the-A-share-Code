package types

type Message struct {
	Type string `json:"type"`
	Code int    `json:"code,omitempty"`
	UID  string `json:"uid,omitempty"`
	Data any    `json:"data,omitempty"`
	Msg  string `json:"msg,omitempty"`
}

func (this *Message) IsRequest() bool {
	return this.Code == 0
}

func (this *Message) IsResponse() bool {
	return this.Code != 0
}

func (this *Message) Response(code int, data any, msg string) *Message {
	return &Message{
		Type: this.Type,
		Code: code,
		UID:  this.UID,
		Data: data,
		Msg:  msg,
	}
}
