package app

import (
	"context"
	"net/http"

	"github.com/tharabyte/bava/internal/model"
)

// ConnectResult is the models the app offers, or why it could not be
// reached.
type ConnectResult struct {
	Models  []string `json:"models"`
	Problem string   `json:"problem"`
}

// ModelService is AI settings' side of a model app on this computer. It
// calls the address only when asked: on Connect and on choosing a model.
type ModelService struct {
	client *http.Client
}

// NewModelService talks to apps through client; nil is Go's default.
func NewModelService(client *http.Client) *ModelService {
	return &ModelService{client: client}
}

// UsualAddress is where an app of that kind listens unless changed.
func (s *ModelService) UsualAddress(kind string) string {
	return model.UsualAddress(kind)
}

// Connect asks the app at address which models it offers.
func (s *ModelService) Connect(kind, address string) ConnectResult {
	models, err := model.Connect(context.Background(), s.client, address)
	if err != nil {
		return ConnectResult{Problem: err.Error()}
	}
	return ConnectResult{Models: models}
}

// Read is what the app says about model: its room and whether it sees
// pictures.
func (s *ModelService) Read(kind, address, name string) model.Report {
	return model.Read(context.Background(), s.client, kind, address, name)
}
