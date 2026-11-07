package dao

import (
	"context"
	"database/sql"
	"fmt"

	"fanfiction.moe/internal/dao/sqlcgen"
	"fanfiction.moe/internal/model/spec"
)

type (
	ExternalDAO interface {
		UpsertListings(ctx context.Context, s spec.ExternalListings, tx ...*sql.Tx) (int, error)
	}

	externalDAO struct {
		db *sql.DB
	}
)

func (r *externalDAO) UpsertListings(ctx context.Context, s spec.ExternalListings, tx ...*sql.Tx) (int, error) {
	params := sqlcgen.UpsertExternalListingsParams{MediaType: s.MediaType}
	for _, listing := range s.Listings {
		params.Kinds = append(params.Kinds, string(listing.Kind))
		params.ExternalIds = append(params.ExternalIds, listing.ExternalID)
		params.Titles = append(params.Titles, listing.Title)
		params.TitlesEn = append(params.TitlesEn, listing.TitleEn)
		params.TitlesJa = append(params.TitlesJa, listing.TitleJa)
		params.Popularities = append(params.Popularities, int32(listing.Popularity))
		params.StartYears = append(params.StartYears, int32(listing.StartYear))
		params.Airings = append(params.Airings, listing.Airing)
	}

	changed, err := genQueries(r.db, tx).UpsertExternalListings(ctx, params)
	if err != nil {
		return 0, fmt.Errorf("upsert external listings: %w", err)
	}

	return int(changed), nil
}
