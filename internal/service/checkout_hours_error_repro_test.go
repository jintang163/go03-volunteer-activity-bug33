package service

import (
	"context"
	"errors"
	"go03-volunteer-activity/internal/auth"
	"go03-volunteer-activity/internal/model"
	"go03-volunteer-activity/internal/store"
	"testing"
	"time"
)

type checkoutHourFailureStore struct {
	store.Store
	err error
}

func (s checkoutHourFailureStore) CreateHour(context.Context, model.HourRecord) (model.HourRecord, error) {
	return model.HourRecord{}, s.err
}

func TestCheckOutReportsAutoHourCreationFailure(t *testing.T) {
	now := time.Date(2026, 8, 29, 10, 0, 0, 0, time.UTC)
	base := store.NewMemoryStore(nil, nil)
	h := auth.NewPasswordHasher()
	org := mustUser(t, base, h, "org-co", "org123x", model.RoleOrganizer)
	vol := mustUser(t, base, h, "vol-co", "pass123", model.RoleVolunteer)
	act, err := base.CreateActivity(context.Background(), model.Activity{ID: "act-co", OrganizerID: org.ID, Title: "活动", Content: "内容", Status: model.ActivityPublished, Capacity: 2, StartAt: now.Add(-time.Hour), EndAt: now.Add(2 * time.Hour), SignupOpenAt: now.Add(-3 * time.Hour), SignupCloseAt: now.Add(-2 * time.Hour), CheckOutGrace: 60, PlannedMinutes: 60, CheckInOpenBefore: 30})
	if err != nil {
		t.Fatal(err)
	}
	sg, err := base.CreateSignup(context.Background(), model.Signup{ID: "sg-co", ActivityID: act.ID, VolunteerID: vol.ID, Status: model.SignupApproved})
	if err != nil {
		t.Fatal(err)
	}
	ci, err := base.CreateCheckIn(context.Background(), model.CheckIn{ID: "ci-co", ActivityID: act.ID, VolunteerID: vol.ID, SignupID: sg.ID, CheckInAt: now.Add(-30 * time.Minute)})
	if err != nil {
		t.Fatal(err)
	}
	want := errors.New("forced auto hour creation failure")
	svc := NewCheckInService(checkoutHourFailureStore{Store: base, err: want}, NewNotifyService(base, fakeClock{t: now.Add(30 * time.Minute)}), NewAuditService(base, fakeClock{t: now.Add(30 * time.Minute)}), fakeClock{t: now.Add(30 * time.Minute)})
	_, err = svc.CheckOut(context.Background(), vol, act.ID)
	if !errors.Is(err, want) {
		t.Fatalf("CheckOut error=%v want=%v (checkin=%s)", err, want, ci.ID)
	}
}
