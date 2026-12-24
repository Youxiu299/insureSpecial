package notify

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"time"
)

type Event struct {
	Channel       string `json:"channel"`
	Title         string `json:"title"`
	Detail        string `json:"detail"`
	ReservationID string `json:"reservationId,omitempty"`
	Phone         string `json:"phone,omitempty"`
}

type Delivery struct {
	Channel string
	Status  string
	Detail  string
}

type Service struct {
	Endpoints map[string]string
	Client    *http.Client
}

func New(endpoints map[string]string) *Service {
	return &Service{Endpoints: endpoints, Client: &http.Client{Timeout: 8 * time.Second}}
}

func (s *Service) Send(ctx context.Context, event Event) Delivery {
	endpoint := s.Endpoints[event.Channel]
	if endpoint == "" {
		return Delivery{Channel: event.Channel, Status: "skipped", Detail: "未配置外部通知通道"}
	}
	body, err := json.Marshal(event)
	if err != nil {
		return Delivery{Channel: event.Channel, Status: "failed", Detail: err.Error()}
	}
	var lastErr error
	for attempt := 0; attempt < 3; attempt++ {
		req, reqErr := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, bytes.NewReader(body))
		if reqErr != nil {
			lastErr = reqErr
			break
		}
		req.Header.Set("Content-Type", "application/json")
		resp, doErr := s.Client.Do(req)
		if doErr == nil {
			_ = resp.Body.Close()
			if resp.StatusCode >= 200 && resp.StatusCode < 300 {
				return Delivery{Channel: event.Channel, Status: "sent", Detail: fmt.Sprintf("第%d次发送成功", attempt+1)}
			}
			lastErr = fmt.Errorf("通知通道返回HTTP %d", resp.StatusCode)
		} else {
			lastErr = doErr
		}
		if attempt < 2 {
			select {
			case <-ctx.Done():
				return Delivery{Channel: event.Channel, Status: "failed", Detail: ctx.Err().Error()}
			case <-time.After(time.Duration(attempt+1) * 200 * time.Millisecond):
			}
		}
	}
	if lastErr == nil {
		lastErr = errors.New("通知发送失败")
	}
	return Delivery{Channel: event.Channel, Status: "failed", Detail: lastErr.Error()}
}
