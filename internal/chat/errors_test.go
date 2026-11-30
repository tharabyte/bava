package chat

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/tharabyte/bava/internal/model"
)

func failingService(t *testing.T, status int, body string) string {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(status)
		fmt.Fprint(w, body)
	}))
	t.Cleanup(srv.Close)
	return srv.URL
}

func onlineRequest(address, key string) Request {
	return Request{Chat: "c1", Online: true, Service: model.OpenAI, Address: address, Model: "gpt-x", Key: key, Message: userSays("Hi")}
}

func TestErrorsAsCodes(t *testing.T) {
	cases := []struct {
		status int
		body   string
		code   string
	}{
		{401, `{"error":{"message":"Incorrect API key"}}`, model.ErrBadKey},
		{403, `{"error":{"message":"forbidden"}}`, model.ErrBadKey},
		{402, `{"error":{"message":"pay up"}}`, model.ErrQuota},
		{429, `{"error":{"message":"You exceeded your current quota"}}`, model.ErrQuota},
		{429, `{"error":{"message":"Rate limit reached"}}`, model.ErrRateLimit},
		{404, `{"error":{"message":"The model gpt-x does not exist"}}`, model.ErrModelGone},
		{400, `{"error":{"message":"this model does not support image input"}}`, model.ErrRefusedPicture},
	}
	for _, c := range cases {
		t.Run(fmt.Sprint(c.status, c.code), func(t *testing.T) {
			res := replier(&events{}, nil, nil, nil).Reply(context.Background(), onlineRequest(failingService(t, c.status, c.body), "sk-k"))
			if res.Done.Code != c.code || res.Done.Failed == "" {
				t.Fatalf("done %+v", res.Done)
			}
		})
	}
	srv := httptest.NewServer(nil)
	address := srv.URL
	srv.Close()
	res := replier(&events{}, nil, nil, nil).Reply(context.Background(), onlineRequest(address, "sk-k"))
	if res.Done.Code != model.ErrUnreachable {
		t.Fatalf("unreachable %+v", res.Done)
	}
}

func TestKeyNeverInAnError(t *testing.T) {
	const key = "sk-echoed-back-9911"
	address := failingService(t, 401, `{"error":{"message":"Incorrect API key provided: `+key+`"}}`)
	res := replier(&events{}, nil, nil, nil).Reply(context.Background(), onlineRequest(address, key))
	if strings.Contains(res.Done.Failed, key) || res.Done.Code != model.ErrBadKey {
		t.Fatalf("done %+v", res.Done)
	}
}

func TestReplyNamesItsModel(t *testing.T) {
	s := &standIn{turns: []turn{{words: []string{"Hi."}}}}
	ev := &events{}
	res := replier(ev, nil, nil, nil).Reply(context.Background(), request(serveStandIn(t, s)))
	if res.Done.Model != "m" {
		t.Fatalf("model %q", res.Done.Model)
	}
}
