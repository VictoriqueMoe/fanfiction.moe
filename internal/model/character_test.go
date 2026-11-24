package model

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestPairing_Title_JoinsTheNamesWithTheMarkOfItsKind(t *testing.T) {
	tests := []struct {
		kind PairingKind
		want string
	}{
		{kind: PairingRomantic, want: "Victorique de Blois × Kazuya Kujou"},
		{kind: PairingPlatonic, want: "Victorique de Blois & Kazuya Kujou"},
		{kind: PairingOther, want: "Victorique de Blois + Kazuya Kujou"},
	}

	for _, tt := range tests {
		t.Run(string(tt.kind), func(t *testing.T) {
			// given
			pairing := Pairing{Kind: tt.kind, First: PairingMember{Name: "Victorique de Blois"}, Second: PairingMember{Name: "Kazuya Kujou"}}

			// when
			got := pairing.Title()

			// then
			assert.True(t, tt.kind.Known())
			assert.Equal(t, tt.want, got)
		})
	}
}
