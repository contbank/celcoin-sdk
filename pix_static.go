package celcoin

import (
	"context"
	"encoding/json"
	"fmt"
	"io/ioutil"
	"net/http"
	"strconv"

	"github.com/sirupsen/logrus"
)

// pixStaticDefaultMCC é o merchantCategoryCode padrão da Celcoin para o QR Code estático.
const pixStaticDefaultMCC = "5651"

// GetPixCashInStatic consulta os dados de um QR Code estático pelo transactionId numérico devolvido na criação.
func (s *Pix) GetPixCashInStatic(ctx context.Context, transactionID int64) (*PixCashInStaticDetailsResponse, error) {
	endpoint, err := s.BuildEndpoint(PixStaticPath, nil, strconv.FormatInt(transactionID, 10))
	if err != nil {
		return nil, err
	}

	var response *PixCashInStaticDetailsResponse
	if err := s.doStaticRequest(ctx, http.MethodGet, *endpoint, transactionID, &response); err != nil {
		return nil, err
	}
	return response, nil
}

// GetPixCashInStaticImage devolve a imagem PNG (base64) do QR Code estático. pixelsPerModule <= 0 usa o padrão da Celcoin.
func (s *Pix) GetPixCashInStaticImage(ctx context.Context, transactionID int64, pixelsPerModule int) (*PixCashInStaticImageResponse, error) {
	query := map[string]string{"imageType": "PNG"}
	if pixelsPerModule > 0 {
		query["pixelsPerModule"] = strconv.Itoa(pixelsPerModule)
	}

	endpoint, err := s.BuildEndpoint(PixStaticPath, query, strconv.FormatInt(transactionID, 10), "base64")
	if err != nil {
		return nil, err
	}

	var response *PixCashInStaticImageResponse
	if err := s.doStaticRequest(ctx, http.MethodGet, *endpoint, transactionID, &response); err != nil {
		return nil, err
	}
	return response, nil
}

// DeletePixCashInStatic exclui o QR Code estático: a partir daí o banco recusa novos pagamentos.
// A Celcoin não documenta o que acontece com pagamentos já recebidos nem com os feitos depois da exclusão.
func (s *Pix) DeletePixCashInStatic(ctx context.Context, transactionID int64) (*PixDeleteResponse, error) {
	endpoint, err := s.BuildEndpoint(PixStaticPath, nil, strconv.FormatInt(transactionID, 10))
	if err != nil {
		return nil, err
	}

	var response *PixDeleteResponse
	if err := s.doStaticRequest(ctx, http.MethodDelete, *endpoint, transactionID, &response); err != nil {
		return nil, err
	}
	return response, nil
}

// doStaticRequest executa a chamada, decodifica o sucesso em out e converte 429, 404 e o erro padrão do Pix.
func (s *Pix) doStaticRequest(ctx context.Context, method, endpoint string, transactionID int64, out interface{}) error {
	fields := logrus.Fields{"method": method, "transactionId": transactionID}

	httpReq, err := http.NewRequestWithContext(ctx, method, endpoint, nil)
	if err != nil {
		logrus.WithFields(fields).WithError(err).Error("Error creating HTTP request")
		return fmt.Errorf("error creating HTTP request: %v", err)
	}
	httpReq.Header.Set("Content-Type", "application/json")

	resp, err := s.httpClient.Do(httpReq)
	if err != nil {
		logrus.WithFields(fields).WithError(err).Error("Error in HTTP client")
		return err
	}
	defer resp.Body.Close()

	respBody, err := ioutil.ReadAll(resp.Body)
	if err != nil {
		logrus.WithFields(fields).WithError(err).Error("Erro ao ler o corpo da resposta")
		return err
	}

	switch resp.StatusCode {
	case http.StatusOK, http.StatusAccepted, http.StatusCreated:
		if err := json.Unmarshal(respBody, out); err != nil {
			logrus.WithFields(fields).WithError(err).Error("erro ao decodificar a resposta JSON")
			return ErrDefaultPix
		}
		return nil
	case http.StatusTooManyRequests:
		logrus.WithField("celcoin_body", string(respBody)).Warn("celcoin rate limit exceeded")
		return ErrTooManyRequests
	case http.StatusNotFound:
		return ErrEntryNotFound
	}

	var errResponse *ErrorDefaultResponse
	if err := json.Unmarshal(respBody, &errResponse); err != nil || errResponse == nil {
		logrus.WithFields(fields).WithField("status", resp.StatusCode).Error("resposta de erro fora do formato do Pix")
		return ErrDefaultPix
	}

	if errResponse.Error != nil && errResponse.Error.ErrorCode != nil {
		err := FindPixErrorWithMessage(*errResponse.Error.ErrorCode, &resp.StatusCode, errResponse.Error.Message)
		logrus.WithField("celcoin_error", errResponse.Error).WithFields(fields).WithError(err).Error("erro no serviço Pix")
		return err
	}

	return ErrDefaultPix
}
