package mwanachamacomm

import (
	"errors"
	"testing"

	"github.com/aosanya/mwanachama-backend-comm/models"
)

func workSubmittedNotice() models.Notification {
	return models.Notification{
		ActorID:     "guardian-1",
		Category:    "practice",
		Event:       "work_submitted",
		SubjectKind: "send",
		SubjectID:   "send-1",
		Names:       map[string]string{"child": "Amina", "page": "Fractions"},
	}
}

func TestAWorkSubmittedNoticeIsDeclaredByTheCivicSpec(t *testing.T) {
	if err := Check(testSpec(t), roleNotification, workSubmittedNotice()); err != nil {
		t.Fatalf("civic refused work_submitted: %v", err)
	}
}

func TestAWorkSubmittedNoticeIsNotTheSchoolsVocabulary(t *testing.T) {
	school := shippedSpecs(t)["school"]
	if err := Check(school, roleNotification, workSubmittedNotice()); !errors.Is(err, models.ErrNotificationInvalid) {
		t.Fatalf("school accepted work_submitted: %v", err)
	}
}

func TestWorkSubmittedPairsWithThePracticeCategory(t *testing.T) {
	c, ok := models.NotificationCategoryOf("work_submitted")
	if !ok || c != "practice" {
		t.Fatalf("work_submitted pairs with %q (%v), want practice", c, ok)
	}
	if !models.IsNotificationCategory("practice") {
		t.Fatal("practice is not a notification category")
	}
}

func TestTheSendSubjectKindIsDeclared(t *testing.T) {
	for _, k := range models.NotificationSubjectKinds() {
		if k == "send" {
			return
		}
	}
	t.Fatal("send is not a notification subject kind")
}

func TestAPracticeCategoryCanBeMuted(t *testing.T) {
	if models.IsNotificationCategoryExempt("practice") {
		t.Fatal("practice must be mutable")
	}
	if err := Check(testSpec(t), roleNotificationPreference, models.NotificationPreference{ActorID: "guardian-1", Category: "practice", Muted: true}); err != nil {
		t.Fatalf("civic refused a practice preference: %v", err)
	}
}
