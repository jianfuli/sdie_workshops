// Copyright 2026 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

package sender

import (
	"bytes"
	"testing"
	"time"

	"code.gitea.io/gitea/modules/setting"
	"code.gitea.io/gitea/modules/test"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestMessageEncoding(t *testing.T) {
	mailService := &setting.Mailer{
		FromName:      "Gitea",
		FromEmail:     "gitea@example.com",
		SubjectPrefix: "[Gitea]",
	}
	defer test.MockVariableValue(&setting.MailService, mailService)()
	defer test.MockVariableValue(&setting.Domain, "example.com")()

	date := time.Date(2026, time.July, 12, 1, 2, 3, 0, time.UTC)
	msg := NewMessageFrom("user@example.com", "Gitea", "gitea@example.com", "Subject", "<p>Hello</p>")
	msg.Date = date
	msg.ReplyTo = "reply@example.com"
	msg.SetHeader("X-Test", "value")

	encoded := msg.toMessage()
	assert.Equal(t, []string{"user@example.com"}, encoded.GetHeader("To"))
	assert.Equal(t, []string{"reply@example.com"}, encoded.GetHeader("Reply-To"))
	assert.Equal(t, []string{"[Gitea] Subject"}, encoded.GetHeader("Subject"))
	assert.Equal(t, []string{"value"}, encoded.GetHeader("X-Test"))
	assert.Equal(t, []string{"All"}, encoded.GetHeader("X-Auto-Response-Suppress"))
	assert.NotEmpty(t, encoded.GetHeader("Message-ID"))

	var buf bytes.Buffer
	_, err := encoded.WriteTo(&buf)
	require.NoError(t, err)
	assert.Contains(t, buf.String(), "multipart/alternative")
	assert.Contains(t, buf.String(), "text/plain")
	assert.Contains(t, buf.String(), "text/html")
}

func TestMessageEncodingPlainText(t *testing.T) {
	mailService := &setting.Mailer{SendAsPlainText: true}
	defer test.MockVariableValue(&setting.MailService, mailService)()

	var buf bytes.Buffer
	_, err := NewMessageFrom("user@example.com", "Gitea", "gitea@example.com", "Subject", "<p>Hello</p>").toMessage().WriteTo(&buf)
	require.NoError(t, err)
	assert.NotContains(t, buf.String(), "multipart/alternative")
	assert.Contains(t, buf.String(), "text/plain")
}

func TestGenerateMessageID(t *testing.T) {
	defer test.MockVariableValue(&setting.MailService, &setting.Mailer{})()
	defer test.MockVariableValue(&setting.Domain, "localhost")()

	date := time.Date(2000, 1, 2, 3, 4, 5, 6, time.UTC)
	msg := NewMessageFrom("", "display-name", "from-address", "subject", "body")
	msg.Date = date
	assert.Equal(t, "<autogen-946782245000-41e8fc54a8ad3a3f@localhost>", msg.toMessage().GetHeader("Message-ID")[0])

	msg = NewMessageFrom("a@b.com", "display-name", "from-address", "subject", "body")
	msg.Date = date
	assert.Equal(t, "<autogen-946782245000-cc88ce3cfe9bd04f@localhost>", msg.toMessage().GetHeader("Message-ID")[0])

	msg.SetHeader("Message-ID", "<msg-d@domain.com>")
	assert.Equal(t, "<msg-d@domain.com>", msg.toMessage().GetHeader("Message-ID")[0])
}
