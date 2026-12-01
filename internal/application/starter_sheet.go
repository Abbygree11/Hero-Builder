package application

import (
	"context"

	"github.com/Abbygree11/Hero-Builder/internal/character"
)

// LoadStarterSheetForVerification is owner-scoped and read-only. It does
// not register a public gameplay route or enable a planned ruleset.
func (s *Service) LoadStarterSheetForVerification(ctx context.Context, owner, id string) (character.StarterSheet, error) {
	r, err := s.LoadStarterForVerification(ctx, owner, id)
	if err != nil {
		return character.StarterSheet{}, err
	}
	return character.ProjectStarterSheet(r.Document, r.Revision)
}
