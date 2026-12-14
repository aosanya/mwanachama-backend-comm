package models

import (
	"fmt"
	"regexp"
)

var declaredName = regexp.MustCompile(`^[a-z][a-z0-9_]{0,39}$`)

func ValidDeclaredName(name string) bool { return declaredName.MatchString(name) }

func CheckDeclaredVocabulary(category NotificationCategory, event NotificationEvent, subjectKind NotificationSubjectKind) error {
	for label, name := range map[string]string{"category": string(category), "event": string(event), "subject kind": string(subjectKind)} {
		if !ValidDeclaredName(name) {
			return fmt.Errorf("%w: a declared %s is a small letter followed by small letters, digits or underscores, not %q", ErrNotificationInvalid, label, name)
		}
	}
	if _, owned := NotificationCategoryOf(event); owned {
		return fmt.Errorf("%w: %q is an event this product already raises", ErrNotificationInvalid, event)
	}
	if notificationExempt(category) {
		return fmt.Errorf("%w: %q is a category nobody may mute, so no declared event joins it", ErrNotificationInvalid, category)
	}
	return nil
}

func (n Notification) ValidateDeclared() error {
	if err := CheckDeclaredVocabulary(n.Category, n.Event, n.SubjectKind); err != nil {
		return err
	}
	if (n.SeatRoleKindID == "") != (n.SeatStructureID == "") {
		return fmt.Errorf("%w: a seat address is both halves or neither", ErrNotificationInvalid)
	}
	return nil
}
