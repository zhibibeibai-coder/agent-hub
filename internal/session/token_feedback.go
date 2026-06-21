package session

import (
	"strings"
	"time"

	"github.com/zhibibeibai-coder/agent-hub/internal/tokenpolicy"
)

type TokenFeedback struct {
	Role      string    `json:"role"`
	Model     string    `json:"model"`
	Sentiment string    `json:"sentiment"`
	Reason    string    `json:"reason,omitempty"`
	CreatedAt time.Time `json:"created_at"`
}

func (s *Store) RecordTokenFeedback(feedback TokenFeedback) {
	feedback.Role = strings.TrimSpace(feedback.Role)
	feedback.Model = strings.TrimSpace(feedback.Model)
	feedback.Sentiment = strings.TrimSpace(feedback.Sentiment)
	if feedback.Role == "" || feedback.Model == "" || feedback.Sentiment == "" {
		return
	}
	if feedback.CreatedAt.IsZero() {
		feedback.CreatedAt = time.Now()
	}
	s.mu.Lock()
	s.tokenFeedback = append(s.tokenFeedback, feedback)
	s.mu.Unlock()
	_ = s.autosave()
}

func (s *Store) ListTokenFeedback() []TokenFeedback {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := make([]TokenFeedback, len(s.tokenFeedback))
	copy(out, s.tokenFeedback)
	return out
}

func (f TokenFeedback) ToTokenPolicyFeedback() tokenpolicy.UserFeedback {
	return tokenpolicy.UserFeedback{
		Role:      f.Role,
		Model:     f.Model,
		Sentiment: f.Sentiment,
		Reason:    f.Reason,
	}
}
