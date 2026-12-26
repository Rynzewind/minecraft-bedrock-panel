package migration

import (
	"context"
	"errors"
	"nethernet-multi-server/internal/supervisor"
	"testing"
)

type emptyOnlySupervisor struct {
	fakeSupervisor
	unsafeStops int
	emptyStops  int
	reject      bool
}

func (s *emptyOnlySupervisor) Stop(context.Context, string) error {
	s.unsafeStops++
	return errors.New("unsafe stop called")
}
func (s *emptyOnlySupervisor) StopIfEmpty(ctx context.Context, id string) error {
	s.emptyStops++
	if s.reject {
		return errors.New("player joined")
	}
	return s.fakeSupervisor.Stop(ctx, id)
}
func TestEmptySnapshotAdmissionAndRecovery(t *testing.T) {
	for _, reject := range []bool{false, true} {
		t.Run(map[bool]string{false: "success", true: "joined"}[reject], func(t *testing.T) {
			s := &emptyOnlySupervisor{fakeSupervisor: fakeSupervisor{states: []supervisor.Status{{ID: "creative", State: supervisor.Running}}}, reject: reject}
			held, released := false, false
			m := NewManager(fixture(t), s, func() ([]byte, error) {
				if !held {
					t.Error("admission reopened before capture")
				}
				return emptyExport()
			})
			m.SetEmptyReservation(func(states []supervisor.Status) (func(), error) {
				held = true
				return func() {
					if s.Statuses()[0].State != supervisor.Running {
						t.Error("gate released before recovery")
					}
					held = false
					released = true
				}, nil
			})
			id, err := m.StartWithOptions(context.Background(), t.TempDir(), SnapshotOptions{IncludeAddons: true, EmptyOnly: true})
			if err != nil {
				t.Fatal(err)
			}
			j := waitJob(t, m, id)
			if s.unsafeStops != 0 || s.emptyStops != 1 || held || !released {
				t.Fatal("unsafe stop or reservation leak", s.unsafeStops, s.emptyStops, held, released)
			}
			if reject && j.Phase != "failed" || !reject && !j.Validated {
				t.Fatal(j)
			}
		})
	}
}
func TestEmptySnapshotRefusesOccupiedWorld(t *testing.T) {
	s := &emptyOnlySupervisor{fakeSupervisor: fakeSupervisor{states: []supervisor.Status{{ID: "creative", State: supervisor.Running, Players: 1}}}}
	m := NewManager(fixture(t), s, emptyExport)
	id, err := m.StartWithOptions(context.Background(), t.TempDir(), SnapshotOptions{IncludeAddons: true, EmptyOnly: true})
	if err != nil {
		t.Fatal(err)
	}
	j := waitJob(t, m, id)
	if j.Phase != "failed" || s.emptyStops != 0 || s.unsafeStops != 0 {
		t.Fatal(j)
	}
}
