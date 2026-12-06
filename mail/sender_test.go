package mail

import (
	"testing"

	"github.com/gustionusamba24/simple-bank/util"
	"github.com/stretchr/testify/require"
)

func TestSendEmailWithGmail(t *testing.T) {
	// skip test if the short flag is set
	if testing.Short() {
		t.Skip()
	}

	config, err := util.LoadConfig("..")
	require.NoError(t, err)

	sender := NewGmailSender(config.EmailSenderName, config.EmailSenderAddress, config.EmailSenderPassword)

	subject := "A test email"
	content := `
<h1>Hello world</h1>
<p>This is a message from <a href="https://gustionusamba.vercel.app/">Gustio Nusamba</a></p>
`
	to := []string{"gusti2480@gmail.com"}
	attachFiles := []string{"../README.md"}

	err = sender.SendEmail(subject, content, to, nil, nil, attachFiles)
	require.NoError(t, err)
}
