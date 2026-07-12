// Copyright 2026 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

package sender

import (
	"bufio"
	"bytes"
	"fmt"
	"io"
	"net"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"code.gitea.io/gitea/modules/setting"
	"code.gitea.io/gitea/modules/test"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestSMTPSenderEnvelopeAndBody(t *testing.T) {
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	require.NoError(t, err)
	defer listener.Close()

	commands := make(chan []string, 1)
	serverErr := make(chan error, 1)
	go func() {
		conn, err := listener.Accept()
		if err != nil {
			serverErr <- err
			return
		}
		defer conn.Close()
		_ = conn.SetDeadline(time.Now().Add(5 * time.Second))
		reader := bufio.NewReader(conn)
		writer := bufio.NewWriter(conn)
		_, _ = writer.WriteString("220 localhost ESMTP\r\n")
		_ = writer.Flush()

		var observed []string
		for {
			line, err := reader.ReadString('\n')
			if err != nil {
				serverErr <- err
				return
			}
			line = strings.TrimRight(line, "\r\n")
			observed = append(observed, line)
			switch {
			case strings.HasPrefix(line, "EHLO") || strings.HasPrefix(line, "HELO"):
				_, _ = writer.WriteString("250-localhost\r\n250 OK\r\n")
			case strings.HasPrefix(line, "MAIL FROM:") || strings.HasPrefix(line, "RCPT TO:"):
				_, _ = writer.WriteString("250 OK\r\n")
			case line == "DATA":
				_, _ = writer.WriteString("354 End data\r\n")
				_ = writer.Flush()
				for {
					dataLine, err := reader.ReadString('\n')
					if err != nil {
						serverErr <- err
						return
					}
					if dataLine == ".\r\n" {
						break
					}
					observed = append(observed, strings.TrimRight(dataLine, "\r\n"))
				}
				_, _ = writer.WriteString("250 queued\r\n")
			case line == "QUIT":
				_, _ = writer.WriteString("221 bye\r\n")
				_ = writer.Flush()
				commands <- observed
				serverErr <- nil
				return
			}
			_ = writer.Flush()
		}
	}()

	host, port, err := net.SplitHostPort(listener.Addr().String())
	require.NoError(t, err)
	mailService := &setting.Mailer{
		Protocol:             "smtp",
		SMTPAddr:             host,
		SMTPPort:             port,
		OverrideEnvelopeFrom: true,
		EnvelopeFrom:         "envelope@example.com",
	}
	defer test.MockVariableValue(&setting.MailService, mailService)()

	err = (&smtpSender{}).Send("header@example.com", []string{"to@example.com"}, bytes.NewBufferString("Subject: test\r\n\r\nbody\r\n"))
	require.NoError(t, err)
	require.NoError(t, <-serverErr)
	observed := strings.Join(<-commands, "\n")
	assert.Contains(t, observed, "MAIL FROM:<envelope@example.com>")
	assert.Contains(t, observed, "RCPT TO:<to@example.com>")
	assert.Contains(t, observed, "Subject: test")
	assert.Contains(t, observed, "body")
}

func TestSendmailSenderArgumentsAndCRLF(t *testing.T) {
	tempDir := t.TempDir()
	capture := filepath.Join(tempDir, "capture")
	script := filepath.Join(tempDir, "sendmail")
	scriptBody := "#!/bin/sh\nprintf '%s\\n' \"$@\" > \"$CAPTURE.args\"\ncat > \"$CAPTURE.body\"\n"
	require.NoError(t, os.WriteFile(script, []byte(scriptBody), 0o700))
	t.Setenv("CAPTURE", capture)

	mailService := &setting.Mailer{
		SendmailPath:         script,
		SendmailArgs:         []string{"--extra"},
		SendmailTimeout:      5 * time.Second,
		SendmailConvertCRLF:  true,
		OverrideEnvelopeFrom: true,
		EnvelopeFrom:         "envelope@example.com",
	}
	defer test.MockVariableValue(&setting.MailService, mailService)()

	err := (&sendmailSender{}).Send("header@example.com", []string{"to@example.com"}, bytes.NewBufferString("line1\r\nline2\r\n"))
	require.NoError(t, err)

	args, err := os.ReadFile(capture + ".args")
	require.NoError(t, err)
	assert.Equal(t, "-f\nenvelope@example.com\n-i\n--extra\nto@example.com\n", string(args))
	body, err := os.ReadFile(capture + ".body")
	require.NoError(t, err)
	assert.Equal(t, "line1\nline2\n", string(body))
}

func TestDummySenderPropagatesWriterError(t *testing.T) {
	expected := fmt.Errorf("write failed")
	err := (&dummySender{}).Send("from@example.com", []string{"to@example.com"}, errorWriterTo{err: expected})
	assert.ErrorIs(t, err, expected)
}

type errorWriterTo struct {
	err error
}

func (w errorWriterTo) WriteTo(_ io.Writer) (int64, error) {
	return 0, w.err
}
