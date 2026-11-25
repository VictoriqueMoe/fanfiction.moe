package wikidata

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestCommonsName_ReadsTheFileNameOutOfAPictureLink(t *testing.T) {
	// when
	got, err := commonsName("http://commons.wikimedia.org/wiki/Special:FilePath/Daniel%20Radcliffe%20as%20Harry%20Potter.jpg")

	// then
	require.NoError(t, err)
	assert.Equal(t, "Daniel Radcliffe as Harry Potter.jpg", got)
}

func TestCommonsName_NoPictureIsNoName(t *testing.T) {
	// when
	got, err := commonsName("")

	// then
	require.NoError(t, err)
	assert.Empty(t, got)
}

func TestCommonsReply_GivesEachAskedForFileItsPictureCreditAndPage(t *testing.T) {
	// given Commons renamed one title, credits its artist with a link, and has no file for the other
	var reply commonsReply
	require.NoError(t, json.Unmarshal([]byte(`{"query":{
		"normalized":[{"from":"File:Daniel_Radcliffe_as_Harry_Potter.jpg","to":"File:Daniel Radcliffe as Harry Potter.jpg"}],
		"pages":[
			{"title":"File:Daniel Radcliffe as Harry Potter.jpg","imageinfo":[{
				"thumburl":"https://upload.wikimedia.org/thumb/radcliffe.jpg",
				"descriptionurl":"https://commons.wikimedia.org/wiki/File:Daniel_Radcliffe_as_Harry_Potter.jpg",
				"extmetadata":{"Artist":{"value":"<a href=\"//commons.wikimedia.org/wiki/User:Joella\">Joella Marano</a>"},"LicenseShortName":{"value":"CC BY-SA 2.0"}}
			}]},
			{"title":"File:Gone.jpg","missing":true}
		]}}`), &reply))

	// when
	got := reply.files([]string{"Daniel_Radcliffe_as_Harry_Potter.jpg", "Gone.jpg"})

	// then
	assert.Equal(t, map[string]commonsFile{
		"Daniel_Radcliffe_as_Harry_Potter.jpg": {
			URL:       "https://upload.wikimedia.org/thumb/radcliffe.jpg",
			Credit:    "Joella Marano, CC BY-SA 2.0",
			SourceURL: "https://commons.wikimedia.org/wiki/File:Daniel_Radcliffe_as_Harry_Potter.jpg",
		},
	}, got)
}

func TestCommonsImageInfo_CreditsTheLicenceAloneWhenNoArtistIsNamed(t *testing.T) {
	// given
	var info commonsImageInfo
	info.ExtMetadata.LicenseShortName.Value = "Public domain"

	// when
	got := info.credit()

	// then
	assert.Equal(t, "Public domain", got)
}
