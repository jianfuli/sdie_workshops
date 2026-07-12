// Copyright 2026 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

package sender

import (
	"bytes"
	"io"
	"testing"

	"code.gitea.io/gitea/modules/setting"
	"code.gitea.io/gitea/modules/test"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type recordingSender struct {
	from string
	to   []string
	body string
}

func (s *recordingSender) Send(from string, to []string, msg io.WriterTo) error {
	s.from = from
	s.to = to
	var buf bytes.Buffer
	_, err := msg.WriteTo(&buf)
	s.body = buf.String()
	return err
}

func TestSendUsesMessageEnvelope(t *testing.T) {
	defer test.MockVariableValue(&setting.MailService, &setting.Mailer{})()

	recorder := &recordingSender{}
	err := Send(recorder, NewMessageFrom("to@example.com", "From", "from@example.com", "Subject", "Body"))
	require.NoError(t, err)
	assert.Equal(t, "from@example.com", recorder.from)
	assert.Equal(t, []string{"to@example.com"}, recorder.to)
	assert.Contains(t, recorder.body, "Subject: Subject")
}

func TestNewSelectsConfiguredTransport(t *testing.T) {
	tests := []struct {
		protocol string
		expected any
	}{
		{"sendmail", &sendmailSender{}},
		{"dummy", &dummySender{}},
		{"smtp", &smtpSender{}},
		{"smtps", &smtpSender{}},
	}

	for _, tt := range tests {
		t.Run(tt.protocol, func(t *testing.T) {
			defer test.MockVariableValue(&setting.MailService, &setting.Mailer{Protocol: tt.protocol})()
			assert.IsType(t, tt.expected, New())
		})
	}
}

func TestLoginAuth(t *testing.T) {
	auth := LoginAuth("user", "pass")
	mechanism, initial, err := auth.Start(nil)
	require.NoError(t, err)
	assert.Equal(t, "LOGIN", mechanism)
	assert.Empty(t, initial)

	response, err := auth.Next([]byte("Username:"), true)
	require.NoError(t, err)
	assert.Equal(t, []byte("user"), response)
	response, err = auth.Next([]byte("Password:"), true)
	require.NoError(t, err)
	assert.Equal(t, []byte("pass"), response)
	_, err = auth.Next([]byte("Unexpected:"), true)
	assert.Error(t, err)
}

func TestNtlmAuthRejectsEmptyChallenge(t *testing.T) {
	auth := NtlmAuth("domain\\user", "pass")
	_, err := auth.Next(nil, true)
	assert.Error(t, err)
}
