package storage

import "sync"

// Node 表示 LRU 缓存中的一个节点，存储键值对数据，同时有prev 和 next 指针。
type Node struct {
	key   string
	value interface{}
	prev  *Node
	next  *Node
}

// TODO 用一个字段来表示键值对的最近一次访问时间，代替链表（Redis）
// LRUCache 实现了一个最近最少使用（LRU）缓存，
type LRUCache struct {
	// 哈希表，用于O(1)查找，优化链表查找指定元素的O(n)弊端
	// Zset 底层数据结构就是dict + skipList
	cache map[string]*Node
	// 一个双向无环链表，用于存储键值对数据，实现leaest rencently used，靠近head说明最近使用，靠近tail说明最少最近使用。
	head *Node
	tail *Node
	mu   sync.RWMutex
}

// NewLRU 创建一个新的 LRU 缓存实例
func NewLRU() *LRUCache {
	return &LRUCache{
		cache: make(map[string]*Node),
		head:  nil,
		tail:  nil,
	}
}

// Get 从 LRU 缓存中获取指定键对应的值
func (l *LRUCache) Get(key string) interface{} {
	l.mu.RLock()
	defer l.mu.RUnlock()

	// 利用哈希表快速查找到键所对应的节点node，然后将该node移动到LRU的链表的头部。
	if node, exists := l.cache[key]; exists {
		l.moveToHead(node)
		return node.value
	}
	return nil
}

// Put 向 LRU 缓存中插入或更新键值对
func (l *LRUCache) Put(key string, value interface{}) {
	l.mu.Lock()
	defer l.mu.Unlock()

	if node, exists := l.cache[key]; exists {
		node.value = value
		l.moveToHead(node)
	} else {
		newNode := &Node{key: key, value: value}
		l.cache[key] = newNode
		l.addToHead(newNode)
	}
}

// removeOldest 移除 LRU 缓存中最久未使用的节点
func (l *LRUCache) RemoveOldest() string {
	if l.tail != nil {
		key := l.tail.key
		delete(l.cache, l.tail.key)
		l.removeNode(l.tail)
		return key
	}
	return ""
}

// addToHead 将指定节点添加到双向链表的头部
func (l *LRUCache) addToHead(node *Node) {
	if l.head == nil {
		l.head = node
		l.tail = node
		node.prev = nil
		node.next = nil
	} else {
		node.next = l.head
		l.head.prev = node
		node.prev = nil
		l.head = node
	}
}

// removeNode 从双向链表中移除指定节点
func (l *LRUCache) removeNode(node *Node) {
	if node.prev != nil {
		node.prev.next = node.next
	} else {
		l.head = node.next
	}
	if node.next != nil {
		node.next.prev = node.prev
	} else {
		l.tail = node.prev
	}
}

// moveToHead 将指定节点移动到双向链表的头部
func (l *LRUCache) moveToHead(node *Node) {
	// 分两步执行。
	// 1.直接移除该节点
	// 2.把该节点直接加到链表头部
	l.removeNode(node)
	l.addToHead(node)
}

// Remove 从 LRU 缓存中移除指定键的节点
func (l *LRUCache) Remove(key string) {
	l.mu.Lock()
	defer l.mu.Unlock()

	if node, exists := l.cache[key]; exists {
		delete(l.cache, key)
		l.removeNode(node)
	}
}
