package store

import (
	"sync"
	"time"
)

// Message 消息
type Message struct {
	ID             uint64
	ConversationID uint64
	Role           string // user / assistant
	Content        string
	CreatedAt      time.Time
}

// Conversation 对话
type Conversation struct {
	ID         uint64
	UserID     uint64
	Title      string
	Status     int8
	CreatedAt  time.Time
	UpdatedAt  time.Time
	_msgCount  int
}

// Store 内存存储
type Store struct {
	mu sync.Mutex

	userSeq         uint64
	users           map[string]uint64 // openid → userID

	convSeq         uint64
	conversations   map[uint64]*Conversation
	userConvs       map[uint64][]uint64 // userID → convIDs

	msgSeq          uint64
	messages        map[uint64][]*Message // convID → messages
}

func New() *Store {
	return &Store{
		users:         make(map[string]uint64),
		conversations: make(map[uint64]*Conversation),
		userConvs:     make(map[uint64][]uint64),
		messages:      make(map[uint64][]*Message),
	}
}

// GetOrCreateUser 静默获取或创建用户
func (s *Store) GetOrCreateUser(openid string) (uint64, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	if id, ok := s.users[openid]; ok {
		return id, nil
	}
	s.userSeq++
	s.users[openid] = s.userSeq
	return s.userSeq, nil
}

// CreateConversation 创建对话
func (s *Store) CreateConversation(userID uint64, title string) (*Conversation, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.convSeq++
	now := time.Now()
	conv := &Conversation{
		ID:        s.convSeq,
		UserID:    userID,
		Title:     trunc(title, 32),
		Status:    1,
		CreatedAt: now,
		UpdatedAt: now,
	}
	s.conversations[conv.ID] = conv
	s.userConvs[userID] = append([]uint64{conv.ID}, s.userConvs[userID]...)
	return conv, nil
}

// GetConversation 获取单条对话
func (s *Store) GetConversation(id, userID uint64) (*Conversation, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()

	conv, ok := s.conversations[id]
	if !ok || conv.UserID != userID || conv.Status == 0 {
		return nil, false
	}
	return conv, true
}

// ListConversations 获取用户对话列表
func (s *Store) ListConversations(userID uint64) []*Conversation {
	s.mu.Lock()
	defer s.mu.Unlock()

	convIDs := s.userConvs[userID]
	result := make([]*Conversation, 0, len(convIDs))
	for _, id := range convIDs {
		if c, ok := s.conversations[id]; ok && c.Status == 1 {
			c._msgCount = len(s.messages[id])
			result = append(result, c)
		}
	}
	return result
}

// SaveMessage 保存消息
func (s *Store) SaveMessage(msg *Message) {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.msgSeq++
	msg.ID = s.msgSeq
	msg.CreatedAt = time.Now()
	s.messages[msg.ConversationID] = append(s.messages[msg.ConversationID], msg)

	// 更新对话时间
	if conv, ok := s.conversations[msg.ConversationID]; ok {
		conv.UpdatedAt = msg.CreatedAt
		conv._msgCount = len(s.messages[msg.ConversationID])
	}
}

// ListMessages 获取对话消息列表
func (s *Store) ListMessages(convID uint64) []*Message {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.messages[convID]
}

// DeleteConversation 软删除
func (s *Store) DeleteConversation(id, userID uint64) {
	s.mu.Lock()
	defer s.mu.Unlock()

	if conv, ok := s.conversations[id]; ok && conv.UserID == userID {
		conv.Status = 0
	}
}

func trunc(s string, n int) string {
	r := []rune(s)
	if len(r) > n {
		return string(r[:n])
	}
	return s
}
