package slurs

import (
	"context"
	"testing"

	"fanfiction.moe/internal/contentfilter"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestRule_LegitimateWordsDoNotTrigger(t *testing.T) {
	// given
	rule := New()
	safeInputs := []string{
		"She is not niggardly with her praise.",
		"Scunthorpe is a town in Lincolnshire.",
		"Homogeneous mixture of isotopes.",
		"Homo sapiens is the genus and species.",
		"Specific, spectacular, species.",
		"Pakistan is a country in South Asia.",
		"Classical assassination plot.",
		"He has a niggling doubt.",
		"Raccoons and other wildlife.",
		"Bombs, bombardier, bombshell.",
		"Analyse this paragraph carefully.",
		"You absolute slut.",
		"slutty behaviour",
		"queer community",
		"queerness",
		"genderqueer",
		"fag",
		"retard",
		"retarded behaviour",
		"chink",
		"gook",
		"jap",
		"kike",
		"yid",
		"heeb",
		"redskin",
		"injun",
		"gyp",
		"gypped",
	}

	for _, text := range safeInputs {
		// when
		rej, err := rule.Check(context.Background(), []string{text})

		// then
		require.NoError(t, err, "input: %q", text)
		assert.Nil(t, rej, "should not flag %q but did", text)
	}
}

func TestRule_SlurVariantsTrigger(t *testing.T) {
	// given
	rule := New()
	badInputs := []string{
		"nigger",
		"niggers",
		"NIGGER",
		"NiGgEr",
		"n1gger",
		"n!gger",
		"n|gger",
		"n1gg3r",
		"n1gg4",
		"nigga",
		"niggas",
		"N1GG@",
		"niggaaaa you",
		"hey n1gg3rs",
		"go away nigger",

		"coon",
		"coons",
		"COON",
		"call me a Coon",

		"porch monkey",
		"porchmonkey",
		"porch-monkey",
		"Porch Monkeys",
		"jungle bunny",
		"junglebunny",
		"jungle-bunnies",

		"spic",
		"spics",
		"sp1c",
		"SP!C",
		"beaner",
		"beaners",
		"be@ner",
		"BE4NERS",
		"wetback",
		"wet-back",
		"wet back",
		"wetbacks",

		"raghead",
		"rag-head",
		"rag head",
		"r@gheads",
		"R4GHEAD",
		"towelhead",
		"towlhead",
		"towel-head",
		"towel head",
		"sandnigger",
		"sand-nigger",
		"s@ndn1gg3r",

		"paki",
		"pakis",
		"p@k1",
		"P4KI",

		"faggot",
		"faggots",
		"fagot",
		"f@gg0t",
		"F4GGOT",
		"fagg0ts",
		"you are a f@ggot",
		"tranny",
		"trannies",
		"tr@nny",
		"tr4nny joke",
		"TR4NN!ES",
		"troon",
		"troons",
		"TROON",
		"tr00n",
		"troooons",
		"dyke",
		"dykes",
		"d1ke",
		"d!ke",
		"DYKES",
	}

	for _, text := range badInputs {
		// when
		rej, err := rule.Check(context.Background(), []string{text})

		// then
		require.NoError(t, err, "input: %q", text)
		require.NotNil(t, rej, "should flag %q but did not", text)
		assert.Equal(t, contentfilter.RuleSlurs, rej.Rule)
	}
}

func TestRule_InvisibleCharBypassFails(t *testing.T) {
	// given
	rule := New()
	badInputs := []string{
		"n\U000000ADigger",
		"nig\U0000200Bger",
		"n\U0000200Cigger",
		"nig\U0000200Dger",
		"\U0000FEFFnigger",
		"nig\U00002060ger",
		"ｆａｇｇｏｔ",
		"ＮＩＧＧＥＲ",
	}

	for _, text := range badInputs {
		// when
		rej, err := rule.Check(context.Background(), []string{text})

		// then
		require.NoError(t, err, "input: %q", text)
		require.NotNil(t, rej, "should flag %q but did not", text)
		assert.Equal(t, contentfilter.RuleSlurs, rej.Rule)
	}
}

func TestRule_EmptyInput(t *testing.T) {
	// given
	rule := New()

	// when
	rej, err := rule.Check(context.Background(), []string{""})

	// then
	require.NoError(t, err)
	assert.Nil(t, rej)
}
