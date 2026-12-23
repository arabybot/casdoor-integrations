package action

// Runs the compiled module inside Casdoor's own action runtime, against a stand-in for ArabyBot's API.

import (
	"context"
	"crypto/tls"
	"encoding/json"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
)

type sent struct {
	path string
	auth string
	body map[string]interface{}
}

func standIn(t *testing.T, status int, answer string) *[]sent {
	t.Helper()
	calls := &[]sent{}
	server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		data, _ := io.ReadAll(r.Body)
		body := map[string]interface{}{}
		if err := json.Unmarshal(data, &body); err != nil {
			t.Errorf("the request is not JSON: %s", data)
		}
		*calls = append(*calls, sent{path: r.Method + " " + r.Host + r.URL.Path, auth: r.Header.Get("Authorization"), body: body})
		w.WriteHeader(status)
		_, _ = w.Write([]byte(answer))
	}))
	before := fetchClient.Transport
	fetchClient.Transport = &http.Transport{
		TLSClientConfig: &tls.Config{InsecureSkipVerify: true},
		DialContext: func(ctx context.Context, network, address string) (net.Conn, error) {
			return (&net.Dialer{}).DialContext(ctx, network, server.Listener.Addr().String())
		},
	}
	t.Cleanup(func() { fetchClient.Transport = before; server.Close() })
	return calls
}

func module(t *testing.T) []byte {
	t.Helper()
	data, err := os.ReadFile(os.Getenv("ARABYBOT_WASM"))
	if err != nil {
		t.Fatal(err)
	}
	if err = Check(data); err != nil {
		t.Fatal(err)
	}
	return data
}

func sendCode(t *testing.T, config *Config, code string, phones ...string) error {
	client := NewSmsClient("arabybot", module(t), []string{"app.arabybot.com"}, config)
	return client.SendMessage(map[string]string{"code": code}, phones...)
}

const accepted = `{"success":true,"id":7,"message_id":"wamid.x","status":"accepted","to":"201001234567"}`

func TestSends(t *testing.T) {
	calls := standIn(t, 200, accepted)
	err := sendCode(t, &Config{ClientSecret: " abk_test ", SignName: "+20 100 000 0000", TemplateCode: "login_code:ar"}, "482913", "+201001234567", "+966501234567")
	if err != nil {
		t.Fatal(err)
	}
	if len(*calls) != 2 {
		t.Fatalf("%d requests instead of 2", len(*calls))
	}
	first := (*calls)[0]
	if first.path != "POST app.arabybot.com/api/v1/messages/template" || first.auth != "Bearer abk_test" {
		t.Errorf("wrong request: %+v", first)
	}
	got, _ := json.Marshal(first.body)
	want := `{"from":"201000000000","language":"ar","template":"login_code","to":"201001234567","variables":["482913"]}`
	if string(got) != want {
		t.Errorf("wrong body:\n%s\n%s", got, want)
	}
	if (*calls)[1].body["to"] != "966501234567" {
		t.Errorf("wrong second number: %v", (*calls)[1].body["to"])
	}
}

func TestLeavesOutWhatIsEmpty(t *testing.T) {
	calls := standIn(t, 200, `{"success":true,"status":"queued"}`)
	if err := sendCode(t, &Config{ClientSecret: "abk_test", TemplateCode: "login_code"}, "1234", "+201001234567"); err != nil {
		t.Fatal(err)
	}
	body := (*calls)[0].body
	if _, ok := body["language"]; ok {
		t.Error("an empty language was sent")
	}
	if _, ok := body["from"]; ok {
		t.Error("an empty sender was sent")
	}
}

func TestRefusals(t *testing.T) {
	standIn(t, 404, `{"success":false,"error_code":"TEMPLATE_NOT_FOUND","message":"-","message_en":"No template named \"x\" on this number."}`)
	err := sendCode(t, &Config{ClientSecret: "abk_test", TemplateCode: "x"}, "1234", "+201001234567")
	if err == nil || !strings.Contains(err.Error(), `No template named "x" on this number. (TEMPLATE_NOT_FOUND)`) {
		t.Errorf("wrong error: %v", err)
	}
	if err != nil && strings.Contains(err.Error(), "201001234567") {
		t.Errorf("the number is in the error: %v", err)
	}
}

func TestAnswerLost(t *testing.T) {
	standIn(t, 202, `{"success":false,"error_code":"UNCERTAIN","message_en":"WhatsApp stopped answering after the request left"}`)
	if err := sendCode(t, &Config{ClientSecret: "abk_test", TemplateCode: "x"}, "1234", "+201001234567"); err != nil {
		t.Errorf("a code that may have arrived was reported as failed: %v", err)
	}
}

func TestNotJson(t *testing.T) {
	standIn(t, 502, `<html>Bad gateway</html>`)
	err := sendCode(t, &Config{ClientSecret: "abk_test", TemplateCode: "x"}, "1234", "+201001234567")
	if err == nil || !strings.Contains(err.Error(), "HTTP 502") {
		t.Errorf("wrong error: %v", err)
	}
}

func TestMissingSettings(t *testing.T) {
	calls := standIn(t, 200, accepted)
	for want, config := range map[string]*Config{
		"send key":      {TemplateCode: "x"},
		"template code": {ClientSecret: "abk_test", TemplateCode: " :ar"},
	} {
		err := sendCode(t, config, "1234", "+201001234567")
		if err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("wrong error for the missing %s: %v", want, err)
		}
	}
	if err := sendCode(t, &Config{ClientSecret: "abk_test", TemplateCode: "x"}, "", "+201001234567"); err == nil {
		t.Error("a message without a code was sent")
	}
	if len(*calls) != 0 {
		t.Errorf("%d requests were sent", len(*calls))
	}
}

// The real API, with a key that does not exist: nothing is sent, but the host, TLS and the error format are the real ones.
func TestRealApiRefusesUnknownKey(t *testing.T) {
	err := sendCode(t, &Config{ClientSecret: "abk_this_key_does_not_exist", TemplateCode: "login_code"}, "1234", "+201001234567")
	if err == nil || !strings.Contains(err.Error(), "INVALID_KEY") {
		t.Errorf("wrong error: %v", err)
	}
}
