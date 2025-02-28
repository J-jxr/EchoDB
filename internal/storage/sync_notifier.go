package storage

// SyncNotifier 定义数据同步通知接口
// 主要是为了同步删除时的数据，增加的接口，当时为了解决循环依赖而抽取了一个接口
type SyncNotifier interface {
	SendDeleteSync(key string)
}
