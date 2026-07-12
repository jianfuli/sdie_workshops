// Copyright 2014 The Gogs Authors. All rights reserved.
// Copyright 2017 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

package mailer

import (
	"net/smtp"

	"code.gitea.io/gitea/services/mailer/sender"
)

// Message is the transport-neutral outbound message owned by the sender package.
type Message = sender.Message

// NewMessageFrom creates a message with a custom From header.
func NewMessageFrom(to, fromDisplayName, fromAddress, subject, body string) *Message {
	return sender.NewMessageFrom(to, fromDisplayName, fromAddress, subject, body)
}

// NewMessage creates a message with the configured From header.
func NewMessage(to, subject, body string) *Message {
	return sender.NewMessage(to, subject, body)
}

// LoginAuth returns an SMTP AUTH LOGIN handler.
func LoginAuth(username, password string) smtp.Auth {
	return sender.LoginAuth(username, password)
}

// NtlmAuth returns an SMTP AUTH NTLM handler.
func NtlmAuth(username, password string) smtp.Auth {
	return sender.NtlmAuth(username, password)
}
