package logredact_test

import (
	"bytes"
	"fmt"
	"log/slog"
	"strings"
	"testing"

	"github.com/equalignorecase/Smurfy/internal/logredact"
)

func TestRedactTextRemovesLabelledSecretsAndQRChallenges(t *testing.T) {
	sentinels := []string{
		"PASSWORD_SENTINEL", "SHARED_SENTINEL", "IDENTITY_SENTINEL",
		"REVOCATION_SENTINEL", "TOKEN_SENTINEL", "SESSION_SENTINEL",
		"CHALLENGE_SENTINEL", "76543210987654321",
	}
	input := `password=PASSWORD_SENTINEL shared_secret="SHARED_SENTINEL" ` +
		`identity-secret:'IDENTITY_SENTINEL' revocation_code=REVOCATION_SENTINEL ` +
		`AccessToken=TOKEN_SENTINEL SessionID=SESSION_SENTINEL ` +
		`challenge=CHALLENGE_SENTINEL https://s.team/q/1/76543210987654321`
	output := logredact.RedactText(input)
	assertAbsent(t, output, sentinels...)
}

func TestHandlerRedactsStructuredCredentialsAndPreservesIdentifiers(t *testing.T) {
	const (
		password  = "PASSWORD_STRUCT_SENTINEL"
		token     = "TOKEN_STRUCT_SENTINEL"
		wrapped   = "WRAPPED_ERROR_SENTINEL"
		accountID = "public-account-id"
		username  = "ordinary_username"
	)
	account := struct {
		Username string
		Password string
		Details  map[string]string
	}{
		Username: username,
		Password: password,
		Details:  map[string]string{"access_token": token, "account_id": accountID},
	}

	var output bytes.Buffer
	logger := slog.New(logredact.NewHandler(slog.NewTextHandler(&output, nil))).With("account", account)
	logger.Error("Account switch failed", "err", fmt.Errorf("wrapped: refresh_token=%s", wrapped))

	logged := output.String()
	assertAbsent(t, logged, password, token, wrapped)
	for _, public := range []string{accountID, username} {
		if !strings.Contains(logged, public) {
			t.Fatalf("public identifier %q was unexpectedly removed: %s", public, logged)
		}
	}
}

func assertAbsent(t *testing.T, output string, values ...string) {
	t.Helper()
	for _, value := range values {
		if strings.Contains(output, value) {
			t.Fatalf("secret sentinel %q leaked in %q", value, output)
		}
	}
}
