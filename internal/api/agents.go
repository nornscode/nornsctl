package api

import (
	"encoding/json"
	"fmt"

	"github.com/nornscode/nornsctl/internal/client"
)

type AgentService struct {
	Client *client.Client
}

func (s *AgentService) List() ([]Agent, error) {
	data, err := s.Client.Get("/subagents")
	if err != nil {
		return nil, err
	}
	var resp struct {
		Data []Agent `json:"data"`
	}
	if err := json.Unmarshal(data, &resp); err != nil {
		return nil, fmt.Errorf("parsing response: %w", err)
	}
	return resp.Data, nil
}

func (s *AgentService) Get(id int) (*Agent, error) {
	data, err := s.Client.Get(fmt.Sprintf("/subagents/%d", id))
	if err != nil {
		return nil, err
	}
	var resp struct {
		Data Agent `json:"data"`
	}
	if err := json.Unmarshal(data, &resp); err != nil {
		return nil, fmt.Errorf("parsing response: %w", err)
	}
	return &resp.Data, nil
}

func (s *AgentService) Create(input AgentCreate) (*Agent, error) {
	data, err := s.Client.Post("/subagents", input)
	if err != nil {
		return nil, err
	}
	var resp struct {
		Data Agent `json:"data"`
	}
	if err := json.Unmarshal(data, &resp); err != nil {
		return nil, fmt.Errorf("parsing response: %w", err)
	}
	return &resp.Data, nil
}

func (s *AgentService) Update(id int, input AgentUpdate) (*Agent, error) {
	data, err := s.Client.Put(fmt.Sprintf("/subagents/%d", id), input)
	if err != nil {
		return nil, err
	}
	var resp struct {
		Data Agent `json:"data"`
	}
	if err := json.Unmarshal(data, &resp); err != nil {
		return nil, fmt.Errorf("parsing response: %w", err)
	}
	return &resp.Data, nil
}

// Archive retires an agent. Its runs, conversations, and events survive —
// only the definition is put away, and its name is freed for reuse. The API
// refuses with a 409 while a run is in flight unless force is set.
func (s *AgentService) Archive(id int, force bool) error {
	path := fmt.Sprintf("/subagents/%d", id)
	if force {
		path += "?force=true"
	}
	_, err := s.Client.Delete(path)
	return err
}

func (s *AgentService) Status(agentID int) (*AgentStatus, error) {
	data, err := s.Client.Get(fmt.Sprintf("/subagents/%d/status", agentID))
	if err != nil {
		return nil, err
	}
	var resp struct {
		Data AgentStatus `json:"data"`
	}
	if err := json.Unmarshal(data, &resp); err != nil {
		return nil, fmt.Errorf("parsing response: %w", err)
	}
	return &resp.Data, nil
}

type SendMessageInput struct {
	Content         string `json:"content"`
	ConversationKey string `json:"conversation_key,omitempty"`
	GardID          int    `json:"gard_id,omitempty"`
}

type SendMessageResponse struct {
	Status string `json:"status"`
	RunID  int    `json:"run_id"`
}

func (s *AgentService) SendMessage(agentID int, input SendMessageInput) (*SendMessageResponse, error) {
	data, err := s.Client.Post(fmt.Sprintf("/subagents/%d/messages", agentID), input)
	if err != nil {
		return nil, err
	}
	var resp SendMessageResponse
	if err := json.Unmarshal(data, &resp); err != nil {
		return nil, fmt.Errorf("parsing response: %w", err)
	}
	return &resp, nil
}
