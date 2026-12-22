// Package consent owns credits, sharing changes and removal requests
// (module M4, features F15, F16, F17; decisions D5, D7, D8).
package consent

import (
	"context"
	"encoding/json"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"hambaa/internal/archive"
	"hambaa/internal/audit"
	"hambaa/internal/catalog"
	"hambaa/internal/consent/consentdb"
	"hambaa/internal/events"
	"hambaa/internal/identity"
	"hambaa/internal/platform/apperr"
	"hambaa/internal/platform/db"
)

const (
	LicenceCC       = "cc-by-nc-sa-4.0"
	LicenceReserved = "all-rights-reserved"
)

func ValidLicence(l string) bool { return l == LicenceCC || l == LicenceReserved }

// Attribution is how a contributor wants to be credited (F16).
type Attribution struct {
	Mode string  `json:"mode"` // named | chosen_name | anonymous
	Name *string `json:"name,omitempty"`
}

func (a *Attribution) Validate() error {
	switch a.Mode {
	case "named", "anonymous":
		a.Name = nil
	case "chosen_name":
		if a.Name == nil || !validName(*a.Name) {
			return apperr.Invalidf("invalid_attribution_name", "chosen name must be 1 to 80 characters")
		}
		name := strings.TrimSpace(*a.Name)
		a.Name = &name
	default:
		return apperr.Invalidf("invalid_attribution", "attribution must be named, chosen_name or anonymous")
	}
	return nil
}

// Resolve gives the name to show, or nil for anonymous.
func (a Attribution) Resolve(accountName string) *string {
	switch a.Mode {
	case "named":
		return &accountName
	case "chosen_name":
		return a.Name
	}
	return nil
}

// Holder is the person the knowledge comes from when someone submits on
// their behalf (D7). Their choices apply, not the submitter's.
type Holder struct {
	Name          *string `json:"name,omitempty"`
	Attribution   string  `json:"attribution"`    // named | anonymous
	Relationship  string  `json:"relationship"`   // e.g. grandmother, neighbour
	ConsentMethod string  `json:"consent_method"` // spoken | written | recorded
	ConsentDate   string  `json:"consent_date"`   // YYYY-MM-DD
}

func (h *Holder) Validate() error {
	if h.Attribution != "named" && h.Attribution != "anonymous" {
		return apperr.Invalidf("invalid_holder_attribution", "knowledge holder attribution must be named or anonymous")
	}
	if h.Attribution == "named" && (h.Name == nil || !validName(*h.Name)) {
		return apperr.Invalidf("invalid_holder_name", "knowledge holder name must be 1 to 80 characters")
	}
	if h.Name != nil {
		name := strings.TrimSpace(*h.Name)
		h.Name = &name
	}
	h.Relationship = strings.TrimSpace(h.Relationship)
	if n := utf8.RuneCountInString(h.Relationship); n < 1 || n > 80 {
		return apperr.Invalidf("invalid_holder_relationship", "relationship must be 1 to 80 characters")
	}
	switch h.ConsentMethod {
	case "spoken", "written", "recorded":
	default:
		return apperr.Invalidf("invalid_consent_method", "consent method must be spoken, written or recorded")
	}
	d, err := time.Parse(time.DateOnly, h.ConsentDate)
	if err != nil || d.After(time.Now()) {
		return apperr.Invalidf("invalid_consent_date", "consent date must be a date that is not in the future")
	}
	return nil
}

// DisplayName is the holder's name to show, or nil if they stay anonymous.
func (h Holder) DisplayName() *string {
	if h.Attribution == "named" {
		return h.Name
	}
	return nil
}

func validName(s string) bool {
	n := utf8.RuneCountInString(strings.TrimSpace(s))
	return n >= 1 && n <= 80
}

type Service struct {
	pool    *pgxpool.Pool
	q       *consentdb.Queries
	catalog *catalog.Service
	archive *archive.Service
	audit   *audit.Service
	bus     *events.Bus
}

func NewService(pool *pgxpool.Pool, cat *catalog.Service, arch *archive.Service, aud *audit.Service, bus *events.Bus) *Service {
	return &Service{pool: pool, q: consentdb.New(pool), catalog: cat, archive: arch, audit: aud, bus: bus}
}

type CreditInput struct {
	ItemType      string
	ItemID        uuid.UUID
	ContributorID uuid.UUID
	DisplayName   *string
	Holder        *Holder
	Licence       string
	SubmissionID  *uuid.UUID
}

func (s *Service) AddCreditTx(ctx context.Context, tx pgx.Tx, in CreditInput) error {
	id, err := uuid.NewV7()
	if err != nil {
		return err
	}
	p := consentdb.InsertCreditParams{
		ID: id, ItemType: in.ItemType, ItemID: in.ItemID, ContributorID: in.ContributorID,
		DisplayName: in.DisplayName, Licence: in.Licence, SubmissionID: in.SubmissionID,
	}
	if in.Holder != nil {
		p.HasHolder, p.HolderName = true, in.Holder.DisplayName()
		if p.Holder, err = json.Marshal(in.Holder); err != nil {
			return err
		}
	}
	return s.q.WithTx(tx).InsertCredit(ctx, p)
}

type Credit struct {
	Name *string `json:"name"` // nil: anonymous
	Role string  `json:"role"` // contributor | knowledge_holder
	Mine bool    `json:"mine,omitempty"`
}

type Credits struct {
	Credits []Credit `json:"credits"`
	// Licence is the most protective licence among the item's contributions.
	Licence string `json:"licence"`
	// Original is true when the viewer made the first contribution; only they
	// may make the item visible to more people (D5).
	Original bool `json:"original,omitempty"`
}

func (s *Service) Credits(ctx context.Context, viewer *identity.User, itemType string, itemID uuid.UUID) (Credits, error) {
	visible, err := s.catalog.IsVisible(ctx, viewer, itemType, itemID)
	if err != nil {
		return Credits{}, err
	}
	if !visible {
		return Credits{}, apperr.NotFoundf("not found")
	}
	rows, err := s.q.ListCredits(ctx, consentdb.ListCreditsParams{ItemType: itemType, ItemID: itemID})
	if err != nil {
		return Credits{}, err
	}

	out := Credits{Credits: []Credit{}, Licence: LicenceCC}
	seen := map[string]bool{}
	add := func(c Credit) {
		key := c.Role + "|" + deref(c.Name)
		if c.Mine {
			key += "|mine"
		}
		if !seen[key] {
			seen[key] = true
			out.Credits = append(out.Credits, c)
		}
	}
	for i, r := range rows {
		mine := viewer != nil && r.ContributorID == viewer.ID
		if i == 0 && mine {
			out.Original = true
		}
		if r.HasHolder {
			add(Credit{Name: r.HolderName, Role: "knowledge_holder"})
		}
		add(Credit{Name: r.DisplayName, Role: "contributor", Mine: mine})
		if r.Licence == LicenceReserved {
			out.Licence = LicenceReserved
		}
	}
	return out, nil
}

func deref(s *string) string {
	if s == nil {
		return ""
	}
	return *s
}

func (s *Service) isCredited(ctx context.Context, itemType string, itemID, userID uuid.UUID) (bool, error) {
	return s.q.IsCredited(ctx, consentdb.IsCreditedParams{ItemType: itemType, ItemID: itemID, ContributorID: userID})
}

// ChangeSharing applies D5: anyone credited, or a reviewer, may make an item
// more restricted; only its original contributor or an admin may open it up.
func (s *Service) ChangeSharing(ctx context.Context, user *identity.User, itemType string, itemID uuid.UUID, to catalog.Sharing) error {
	if !to.Valid() {
		return apperr.Invalidf("invalid_sharing", "sharing must be public, community or restricted")
	}
	entry, err := s.catalog.Info(ctx, itemType, itemID)
	if err != nil {
		return err
	}
	if entry.Status != "published" {
		return apperr.New(apperr.Conflict, "entry_unavailable", "this item is hidden or removed")
	}
	if entry.Sharing == to {
		return nil
	}

	credited, err := s.isCredited(ctx, itemType, itemID, user.ID)
	if err != nil {
		return err
	}
	if !credited && !user.Role.AtLeast(identity.RoleReviewer) {
		return apperr.NotFoundf("not found")
	}
	first, err := s.q.FirstContributor(ctx, consentdb.FirstContributorParams{ItemType: itemType, ItemID: itemID})
	if err != nil && !db.IsNoRows(err) {
		return err
	}
	original := err == nil && first == user.ID

	role := ""
	switch {
	case user.Role == identity.RoleAdmin:
		role = "admin"
	case to.MoreRestrictiveThan(entry.Sharing) && credited:
		role = "contributor"
	case to.MoreRestrictiveThan(entry.Sharing) && user.Role.AtLeast(identity.RoleReviewer):
		role = "reviewer"
	case original:
		role = "contributor"
	default:
		return apperr.New(apperr.Forbidden, "needs_contributor_agreement",
			"only the original contributor can make this visible to more people")
	}

	return pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		from, err := s.catalog.SetSharingTx(ctx, tx, itemType, itemID, to)
		if err != nil {
			return err
		}
		id, err := uuid.NewV7()
		if err != nil {
			return err
		}
		err = s.q.WithTx(tx).InsertSharingLog(ctx, consentdb.InsertSharingLogParams{
			ID: id, ItemType: itemType, ItemID: itemID, FromSharing: string(from), ToSharing: string(to),
			ChangedBy: user.ID, ActorRole: role,
		})
		if err != nil || role == "contributor" {
			return err
		}
		return s.audit.Record(ctx, tx, user.Actor(), "sharing.changed", itemType, &itemID, map[string]any{"from": string(from), "to": string(to)})
	})
}

// Version is one public line of an item's history (F14): when it changed
// and who is credited for the change. Earlier text is not shown publicly,
// since a correction may have taken out something that should not be seen;
// reviewers read full snapshots through the review history.
type Version struct {
	Version   int32     `json:"version"`
	CreatedAt time.Time `json:"created_at"`
	By        *string   `json:"by,omitempty"`
}

func (s *Service) History(ctx context.Context, viewer *identity.User, itemType string, itemID uuid.UUID) ([]Version, error) {
	visible, err := s.catalog.IsVisible(ctx, viewer, itemType, itemID)
	if err != nil {
		return nil, err
	}
	if !visible {
		return nil, apperr.NotFoundf("not found")
	}
	revisions, err := s.archive.List(ctx, itemType, itemID)
	if err != nil {
		return nil, err
	}
	credits, err := s.q.ListCredits(ctx, consentdb.ListCreditsParams{ItemType: itemType, ItemID: itemID})
	if err != nil {
		return nil, err
	}
	names := map[uuid.UUID]*string{}
	for _, c := range credits {
		if _, ok := names[c.ContributorID]; !ok {
			names[c.ContributorID] = c.DisplayName
		}
	}
	out := make([]Version, len(revisions))
	for i, r := range revisions {
		out[i] = Version{Version: r.Version, CreatedAt: r.CreatedAt}
		if r.ChangedBy != nil {
			out[i].By = names[*r.ChangedBy]
		}
	}
	return out, nil
}
