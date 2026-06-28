package sdks

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"time"

	"github.com/BMokarzel/try/advice-services/contracts"
	"github.com/BMokarzel/try/advice-services/enrollment/contract"
)

type ES2Repository struct {
	client *http.Client
	urls   ES2Urls
	logger contract.Logger
}

type ES2Urls struct {
	Evaluate string
}

// as estruturas de respostas externas ao pacote estariam no contrato?

func New() *ES2Repository {
	// aqui precisaria usar a propria lib do bff? ou abrir a lib para ele?

	client := http.Client{
		Transport: &http.Transport{},
		Timeout:   time.Millisecond * 1000,
	}

	return &ES2Repository{
		client: &client,
	}
}

type EligibilityScreen struct{}

func (e *ES2Repository) Check(ctx context.Context) (EvaluateResponse, error) {
	res, err := e.client.Get(e.urls.Evaluate)
	if err != nil {
		e.logger.Error(ctx, "", err)
		return EvaluateResponse{}, nil
	}
	defer res.Body.Close()

	// criar um padrão de resposta http que envie o status, header, body, erro, etc?
	e.logger.Info(ctx, "", "")

	var data EvaluateResponse
	err = json.NewDecoder(res.Body).Decode(&data)
	if err != nil {
		return EvaluateResponse{}, nil
	}

	return data, nil
}

type EvaluateResponse struct {
	Client  struct{}
	Account struct{}
	Plan    struct{}
}

func ParseES2EvaluateResponse(body io.ReadCloser) (contracts.ES2EvaluationResponse, error) {
	var data contracts.ES2EvaluationResponse
	err := json.NewDecoder(body).Decode(&data)
	if err != nil {
		return contracts.ES2EvaluationResponse{}, nil
	}

	// adicionar o de:para na resposta
	// conversao dos motivos de ineligibilidade

	return contracts.ES2EvaluationResponse{}, nil
}
