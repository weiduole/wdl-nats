// Package codec 提供消息信封的 JSON 编解码。
package codec

import (
	"encoding/json"
	"time"

	"github.com/weiduole/wdl-nats/pkg/message"
)

type envelope struct {
	ID        string
	Subject   string
	Payload   []byte
	Headers   map[string]string
	CreatedAt int64
}

// Encode 将 Message 编码为 JSON 字节。
// 返回编码结果与错误；时间统一以 Unix 秒写入信封。
func Encode(msg message.Message) ([]byte, error) {
	return json.Marshal(envelope{
		ID:        msg.ID,
		Subject:   msg.Subject,
		Payload:   msg.Payload,
		Headers:   msg.Headers,
		CreatedAt: msg.CreatedAt.Unix(),
	})
}

// Decode 将 JSON 字节还原为 Message。
// 返回还原后的消息与解析错误。
func Decode(data []byte) (message.Message, error) {
	var env envelope
	if err := json.Unmarshal(data, &env); err != nil {
		return message.Message{}, err
	}
	var created time.Time
	if env.CreatedAt != 0 {
		created = time.Unix(env.CreatedAt, 0)
	}
	return message.Message{
		ID:        env.ID,
		Subject:   env.Subject,
		Payload:   env.Payload,
		Headers:   env.Headers,
		CreatedAt: created,
	}, nil
}
