package dao

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"fanfiction.moe/internal/bounds"
	"fanfiction.moe/internal/dao/sqlcgen"
	"fanfiction.moe/internal/model"
	"fanfiction.moe/internal/model/spec"
)

type (
	ReportDAO interface {
		Create(ctx context.Context, s spec.NewReport, tx ...*sql.Tx) (bool, error)
		List(ctx context.Context, q spec.ReportFilter, tx ...*sql.Tx) ([]model.Report, int, error)
		GetByID(ctx context.Context, id int64, tx ...*sql.Tx) (*model.ReportRef, error)
		Resolve(ctx context.Context, s spec.ReportResolution, tx ...*sql.Tx) (bool, error)
		DeleteResolvedBefore(ctx context.Context, cutoff time.Time, tx ...*sql.Tx) (int, error)
	}

	reportDAO struct {
		db *sql.DB
	}
)

func (r *reportDAO) Create(ctx context.Context, s spec.NewReport, tx ...*sql.Tx) (bool, error) {
	inserted, err := genQueries(r.db, tx).CreateReport(ctx, sqlcgen.CreateReportParams{
		ReporterID: s.ReporterID,
		TargetType: s.TargetType,
		TargetID:   s.TargetID,
		ContextID:  s.ContextID,
		SubjectID:  s.SubjectID,
		Excerpt:    s.Excerpt,
		Reason:     s.Reason,
	})
	if err != nil {
		return false, fmt.Errorf("create report: %w", err)
	}

	return inserted > 0, nil
}

func (r *reportDAO) List(ctx context.Context, q spec.ReportFilter, tx ...*sql.Tx) ([]model.Report, int, error) {
	page := bounds.NewPage(q.Limit, q.Offset)

	rows, err := genQueries(r.db, tx).ListReports(ctx, sqlcgen.ListReportsParams{
		Status:    sql.NullString{String: q.Status, Valid: q.Status != ""},
		RowLimit:  int32(page.Limit()),
		RowOffset: int32(page.Offset()),
	})
	if err != nil {
		return nil, 0, fmt.Errorf("list reports: %w", err)
	}

	total, err := genQueries(r.db, tx).CountReports(ctx, sql.NullString{String: q.Status, Valid: q.Status != ""})
	if err != nil {
		return nil, 0, fmt.Errorf("count reports: %w", err)
	}

	reports := make([]model.Report, 0, len(rows))
	for _, row := range rows {
		report := model.Report{
			ID:                 row.ID,
			Reporter:           model.UserSummary{ID: row.ReporterID, Username: row.ReporterUsername, DisplayName: row.ReporterDisplayName},
			TargetType:         row.TargetType,
			TargetID:           row.TargetID,
			ContextID:          row.ContextID,
			Excerpt:            row.Excerpt,
			Reason:             row.Reason,
			Status:             row.Status,
			ResolvedByName:     row.ResolvedByName,
			ResolvedByUsername: row.ResolvedByUsername,
			ResolutionComment:  row.ResolutionComment,
			CreatedAt:          row.CreatedAt.UTC().Format(time.RFC3339),
		}
		if row.SubjectID != nil {
			report.Subject = &model.UserSummary{ID: *row.SubjectID, Username: row.SubjectUsername, DisplayName: row.SubjectDisplayName}
		}
		if row.ResolvedAt.Valid {
			report.ResolvedAt = row.ResolvedAt.Time.UTC().Format(time.RFC3339)
		}
		reports = append(reports, report)
	}

	return reports, int(total), nil
}

func (r *reportDAO) GetByID(ctx context.Context, id int64, tx ...*sql.Tx) (*model.ReportRef, error) {
	row, err := genQueries(r.db, tx).GetReportByID(ctx, id)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("get report: %w", err)
	}

	return &model.ReportRef{ID: row.ID, ReporterID: row.ReporterID, TargetType: row.TargetType, TargetID: row.TargetID, Status: row.Status}, nil
}

func (r *reportDAO) Resolve(ctx context.Context, s spec.ReportResolution, tx ...*sql.Tx) (bool, error) {
	resolved, err := genQueries(r.db, tx).ResolveReport(ctx, sqlcgen.ResolveReportParams{
		ResolvedBy:        &s.ResolvedBy,
		ResolutionComment: s.Comment,
		ID:                s.ID,
	})
	if err != nil {
		return false, fmt.Errorf("resolve report: %w", err)
	}

	return resolved > 0, nil
}

func (r *reportDAO) DeleteResolvedBefore(ctx context.Context, cutoff time.Time, tx ...*sql.Tx) (int, error) {
	deleted, err := genQueries(r.db, tx).DeleteResolvedReportsBefore(ctx, cutoff)
	if err != nil {
		return 0, fmt.Errorf("delete reports resolved before %s: %w", cutoff.Format(time.RFC3339), err)
	}

	return int(deleted), nil
}
