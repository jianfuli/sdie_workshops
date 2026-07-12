// Copyright 2017 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

package sender

import (
	"io"

	"code.gitea.io/gitea/modules/setting"

	"gopkg.in/gomail.v2"
)

// Sender is the transport contract used by outbound mail.
type Sender interface {
	Send(from string, to []string, msg io.WriterTo) error
}

// New selects the transport configured for the mail service.
func New() Sender {
	switch setting.MailService.Protocol {
	case "sendmail":
		return &sendmailSender{}
	case "dummy":
		return &dummySender{}
	default:
		return &smtpSender{}
	}
}

// Send encodes and sends a message through sender.
func Send(sender Sender, msg *Message) error {
	return gomail.Send(sender, msg.toMessage())
}
