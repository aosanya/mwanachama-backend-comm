package mwanachamacomm_test

import (
	"context"
	"errors"
	"testing"

	mwanachamacomm "github.com/aosanya/mwanachama-backend-comm"
	"github.com/aosanya/mwanachama-backend-comm/models"
)

func loanNotice() models.Notification {
	return models.Notification{
		ActorID:     "m-1",
		Category:    "lending",
		Event:       "loan_returned",
		SubjectKind: "loan",
		SubjectID:   "loan-1",
		Names:       map[string]string{"title": "Atlas"},
	}
}

func TestADeclaredNoticeIsRaisedAndListed(t *testing.T) {
	s := newNotificationStore(t)
	ctx := context.Background()
	if _, err := s.RaiseDeclared(ctx, loanNotice()); err != nil {
		t.Fatalf("RaiseDeclared: %v", err)
	}
	got, err := s.List(ctx, "m-1", 0)
	if err != nil || len(got) != 1 || got[0].Event != "loan_returned" || got[0].Category != "lending" || got[0].Names["title"] != "Atlas" {
		t.Fatalf("list: %+v %v", got, err)
	}
}

func TestADeclaredNoticeRefusesWhatTheModuleAlreadyOwns(t *testing.T) {
	s := newNotificationStore(t)
	cases := map[string]func(*models.Notification){
		"a built-in event":      func(n *models.Notification) { n.Event = mwanachamacomm.EventResultsPublished },
		"an exempt category":    func(n *models.Notification) { n.Category = mwanachamacomm.CategorySecurity },
		"a capitalised event":   func(n *models.Notification) { n.Event = "Loan Returned" },
		"a spaced category":     func(n *models.Notification) { n.Category = "lend ing" },
		"an empty subject kind": func(n *models.Notification) { n.SubjectKind = "" },
	}
	for name, change := range cases {
		n := loanNotice()
		change(&n)
		if _, err := s.RaiseDeclared(context.Background(), n); !errors.Is(err, mwanachamacomm.ErrNotificationInvalid) {
			t.Fatalf("%s: expected ErrNotificationInvalid, got %v", name, err)
		}
	}
}

func TestADeclaredCategoryCanBeMuted(t *testing.T) {
	s := newNotificationStore(t)
	s.UseDeclaredCategories(func(context.Context) []models.NotificationCategory { return []models.NotificationCategory{"lending"} })
	ctx := context.Background()
	if _, err := s.SetPreference(ctx, "m-1", "lending", true); err != nil {
		t.Fatalf("SetPreference: %v", err)
	}
	if _, err := s.RaiseDeclared(ctx, loanNotice()); !errors.Is(err, mwanachamacomm.ErrNotificationMuted) {
		t.Fatalf("expected ErrNotificationMuted, got %v", err)
	}
}

func TestAPreferenceRefusesACategoryNobodyDeclared(t *testing.T) {
	s := newNotificationStore(t)
	s.UseDeclaredCategories(func(context.Context) []models.NotificationCategory { return []models.NotificationCategory{"lending"} })
	if _, err := s.SetPreference(context.Background(), "m-1", "reading", true); !errors.Is(err, mwanachamacomm.ErrNotificationInvalid) {
		t.Fatalf("expected ErrNotificationInvalid, got %v", err)
	}
	if _, err := s.SetPreference(context.Background(), "m-1", mwanachamacomm.CategorySecurity, true); !errors.Is(err, mwanachamacomm.ErrNotificationCategoryExempt) {
		t.Fatalf("expected ErrNotificationCategoryExempt, got %v", err)
	}
}

func TestAnUndeclaredEventIsStillRefusedByRaise(t *testing.T) {
	s := newNotificationStore(t)
	if _, err := s.Raise(context.Background(), loanNotice()); !errors.Is(err, mwanachamacomm.ErrNotificationInvalid) {
		t.Fatalf("expected ErrNotificationInvalid, got %v", err)
	}
}
