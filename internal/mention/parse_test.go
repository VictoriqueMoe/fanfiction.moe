package mention

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestUsernames_ReadsMentionsFromTheWordsOfAFormattedBody(t *testing.T) {
	// when
	got := Usernames(`<p><strong>@lanternglass</strong> and @victoria, again @lanternglass</p><p><a href="mailto:someone@example.com">mail me</a></p>`)

	// then
	assert.Equal(t, []string{"lanternglass", "victoria"}, got)
}
