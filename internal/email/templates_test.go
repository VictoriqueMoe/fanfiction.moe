package email

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const (
	templateSite = "Custom Archive"
	templateLink = "https://fanfiction.test/reset-password#token=abc"
)

func TestPasswordResetEmail_RendersSiteAndLink(t *testing.T) {
	// when
	subject, body, err := PasswordResetEmail(templateSite, templateLink)

	// then
	require.NoError(t, err)
	assert.Equal(t, "Reset your Custom Archive password", subject)
	assert.Contains(t, body, templateSite)
	assert.Contains(t, body, `href="https://fanfiction.test/reset-password#token=abc"`)
}

func TestEmailChangedEmail_NamesTheRequestedAddress(t *testing.T) {
	// when
	subject, body, err := EmailChangedEmail(templateSite, "new@example.com", templateLink)

	// then
	require.NoError(t, err)
	assert.Equal(t, "A new email address was requested for your Custom Archive account", subject)
	assert.Contains(t, body, "new@example.com")
	assert.Contains(t, body, "only happens once the new address is confirmed")
}

func TestEmailChangedEmail_EscapesTheAddress(t *testing.T) {
	// when
	_, body, err := EmailChangedEmail(templateSite, `<script>x</script>@example.com`, templateLink)

	// then
	require.NoError(t, err)
	assert.NotContains(t, body, "<script>")
	assert.Contains(t, body, "&lt;script&gt;")
}

func TestTestEmail_NamesTheSite(t *testing.T) {
	// when
	subject, body, err := TestEmail(templateSite)

	// then
	require.NoError(t, err)
	assert.Equal(t, "Test email from "+templateSite, subject)
	assert.Contains(t, body, "<bdi>"+templateSite+"</bdi>")
}

func TestVerificationEmail(t *testing.T) {
	tests := []struct {
		name        string
		change      bool
		wantSubject string
		wantHeading string
	}{
		{name: "a new account confirms its address", change: false, wantSubject: "Confirm your Custom Archive email address", wantHeading: "Confirm your email address"},
		{name: "a change confirms the new address", change: true, wantSubject: "Confirm your new Custom Archive email address", wantHeading: "Confirm your new email address"},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			// when
			subject, body, err := VerificationEmail(VerificationEmailData{SiteName: templateSite, LinkURL: templateLink, Change: tc.change})

			// then
			require.NoError(t, err)
			assert.Equal(t, tc.wantSubject, subject)
			assert.Contains(t, body, tc.wantHeading)
			assert.Contains(t, body, templateLink)
		})
	}
}

func TestNotificationEmail_QuotesTheCommentParagraphByParagraphAndEscapesIt(t *testing.T) {
	// when
	_, body, err := NotificationEmail(NotificationEmailData{
		ActorName: "Farla",
		Action:    "replied to your comment",
		Quote:     []string{"First thought", "<script>alert(1)</script>"},
		SiteName:  templateSite,
	})

	// then
	require.NoError(t, err)
	assert.Contains(t, body, ">First thought</p>")
	assert.Contains(t, body, "&lt;script&gt;alert(1)&lt;/script&gt;")
	assert.NotContains(t, body, "<script>")
}

func TestNotificationEmail_LeavesTheQuoteOutWhenThereIsNone(t *testing.T) {
	// when
	_, body, err := NotificationEmail(NotificationEmailData{ActorName: "Farla", Action: "liked your comment", SiteName: templateSite})

	// then
	require.NoError(t, err)
	assert.NotContains(t, body, "<blockquote")
}
