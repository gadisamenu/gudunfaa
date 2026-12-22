package consent

import (
	"context"
	"encoding/json"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"hambaa/internal/consent/consentdb"
)

// Export and import of consent records (F25). A full export keeps every
// credit (with the knowledge holder's consent details, D7) and the removal
// requests still in progress, so a moved archive keeps its promises.

type ItemExport struct {
	Credits  []CreditRecord  `json:"credits"`
	Removals []RemovalRecord `json:"removals,omitempty"`
}

type CreditRecord struct {
	ID            uuid.UUID       `json:"id"`
	ItemType      string          `json:"item_type"`
	ItemID        uuid.UUID       `json:"item_id"`
	ContributorID uuid.UUID       `json:"contributor_id"`
	DisplayName   *string         `json:"display_name"`
	HasHolder     bool            `json:"has_holder"`
	HolderName    *string         `json:"holder_name"`
	Holder        json.RawMessage `json:"holder,omitempty"`
	Licence       string          `json:"licence"`
	SubmissionID  *uuid.UUID      `json:"submission_id"`
	CreatedAt     time.Time       `json:"created_at"`
}

type RemovalRecord struct {
	ID           uuid.UUID  `json:"id"`
	ItemType     string     `json:"item_type"`
	ItemID       uuid.UUID  `json:"item_id"`
	RequestedBy  uuid.UUID  `json:"requested_by"`
	Relation     string     `json:"relation"`
	Reason       string     `json:"reason"`
	Details      *string    `json:"details"`
	Status       string     `json:"status"`
	ItemHidden   bool       `json:"item_hidden"`
	DecidedBy    *uuid.UUID `json:"decided_by"`
	DecisionNote *string    `json:"decision_note"`
	CreatedAt    time.Time  `json:"created_at"`
	DecidedAt    *time.Time `json:"decided_at"`
	HiddenAt     *time.Time `json:"hidden_at"`
	PurgeAfter   *time.Time `json:"purge_after"`
}

func (s *Service) ExportItem(ctx context.Context, itemType string, itemID uuid.UUID) (ItemExport, error) {
	credits, err := s.q.ListCreditsForExport(ctx, consentdb.ListCreditsForExportParams{ItemType: itemType, ItemID: itemID})
	if err != nil {
		return ItemExport{}, err
	}
	removals, err := s.q.ListActiveRemovalsForExport(ctx, consentdb.ListActiveRemovalsForExportParams{ItemType: itemType, ItemID: itemID})
	if err != nil {
		return ItemExport{}, err
	}
	out := ItemExport{Credits: make([]CreditRecord, len(credits)), Removals: make([]RemovalRecord, len(removals))}
	for i, c := range credits {
		out.Credits[i] = CreditRecord{ID: c.ID, ItemType: c.ItemType, ItemID: c.ItemID, ContributorID: c.ContributorID, DisplayName: c.DisplayName,
			HasHolder: c.HasHolder, HolderName: c.HolderName, Holder: c.Holder, Licence: c.Licence, SubmissionID: c.SubmissionID, CreatedAt: c.CreatedAt}
	}
	for i, r := range removals {
		out.Removals[i] = RemovalRecord{ID: r.ID, ItemType: r.ItemType, ItemID: r.ItemID, RequestedBy: r.RequestedBy, Relation: r.Relation, Reason: r.Reason,
			Details: r.Details, Status: r.Status, ItemHidden: r.ItemHidden, DecidedBy: r.DecidedBy, DecisionNote: r.DecisionNote,
			CreatedAt: r.CreatedAt, DecidedAt: r.DecidedAt, HiddenAt: r.HiddenAt, PurgeAfter: r.PurgeAfter}
	}
	return out, nil
}

// PublicCredit is what an open-data export says about who to credit.
type PublicCredit struct {
	Name    *string `json:"name,omitempty"`
	Role    string  `json:"role"`
	Licence string  `json:"licence"`
}

func (s *Service) PublicCredits(ctx context.Context, itemType string, itemID uuid.UUID) ([]PublicCredit, error) {
	rows, err := s.q.ListCreditsForExport(ctx, consentdb.ListCreditsForExportParams{ItemType: itemType, ItemID: itemID})
	if err != nil {
		return nil, err
	}
	out := []PublicCredit{}
	for _, r := range rows {
		if r.HasHolder {
			out = append(out, PublicCredit{Name: r.HolderName, Role: "knowledge_holder", Licence: r.Licence})
		}
		out = append(out, PublicCredit{Name: r.DisplayName, Role: "contributor", Licence: r.Licence})
	}
	return out, nil
}

func (s *Service) ImportItemTx(ctx context.Context, tx pgx.Tx, in ItemExport) error {
	q := s.q.WithTx(tx)
	for _, c := range in.Credits {
		err := q.ImportCredit(ctx, consentdb.ImportCreditParams{
			ID: c.ID, ItemType: c.ItemType, ItemID: c.ItemID, ContributorID: c.ContributorID, DisplayName: c.DisplayName,
			HasHolder: c.HasHolder, HolderName: c.HolderName, Holder: c.Holder, Licence: c.Licence, SubmissionID: c.SubmissionID, CreatedAt: c.CreatedAt,
		})
		if err != nil {
			return err
		}
	}
	for _, r := range in.Removals {
		err := q.ImportRemoval(ctx, consentdb.ImportRemovalParams{
			ID: r.ID, ItemType: r.ItemType, ItemID: r.ItemID, RequestedBy: r.RequestedBy, Relation: r.Relation, Reason: r.Reason,
			Details: r.Details, Status: r.Status, ItemHidden: r.ItemHidden, DecidedBy: r.DecidedBy, DecisionNote: r.DecisionNote,
			CreatedAt: r.CreatedAt, DecidedAt: r.DecidedAt, HiddenAt: r.HiddenAt, PurgeAfter: r.PurgeAfter,
		})
		if err != nil {
			return err
		}
	}
	return nil
}
