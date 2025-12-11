package storage

import "time"

/*
构建一个命令结构体，用来将 捕获到的 HTTP请求 转化成命令结构体，然后通过channel进行传输
*/
// Command 表示发送给存储引擎的命令结构体
type Command struct {
	Action string
	Key    string
	Value  interface{}
	TTL    time.Duration
	Result chan interface{}
	Error  chan error
}
