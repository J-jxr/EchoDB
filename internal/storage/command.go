package storage

import "time"

// Command 表示发送给存储引擎的命令结构体
type Command struct {
	Action string
	Key    string
	Value  interface{}
	TTL    time.Duration
	Result chan interface{}
	Error  chan error
}
