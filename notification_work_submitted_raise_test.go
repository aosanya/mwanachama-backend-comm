package mwanachamacomm_test

import (
	"context"
	"testing"

	"github.com/aosanya/mwanachama-backend-comm/models"
)

func TestAWorkSubmittedNoticeIsRaisedForOnePerson(t *testing.T) {
	m := newPushManager(t)
	m.UseRaisable(func(e models.NotificationEvent) bool { return e == "work_submitted" })
	n := models.Notification{Category: "practice", Event: "work_submitted", SubjectKind: "send", SubjectID: "send-1", Names: map[string]string{"child": "Amina", "page": "Fractions"}}
	if _, err := m.RaiseNotificationFor(context.Background(), "child-1", "guardian-1", n.Category, n.Event, n.SubjectKind, n.SubjectID, n.Names); err != nil {
		t.Fatalf("raise: %v", err)
	}
	got, err := m.NotificationStore.List(context.Background(), "guardian-1", 0)
	if err != nil || len(got) != 1 || got[0].Event != "work_submitted" || got[0].SubjectKind != "send" || got[0].Names["page"] != "Fractions" {
		t.Fatalf("recipient list: %+v %v", got, err)
	}
}
