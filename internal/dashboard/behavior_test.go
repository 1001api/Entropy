package dashboard

import (
	"encoding/json"
	"net/url"
	"slices"
	"testing"
	"time"

	"entropy/internal/config"
	"entropy/internal/metrics"
	"entropy/internal/store"
)

func TestBehaviorBuildsFilteredChronologicalJourneys(t *testing.T) {
	db, err := store.OpenLocal(t.TempDir(), "behavior", true, false)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	c := &config.Config{Size: 1, Scale: 1, Zone: time.FixedZone("entropy", 7*60*60), Actions: map[string]config.Action{}}
	var user *store.LocalUser
	_, err = db.Prepare(t.Context(), c, store.World{}, func(u *store.LocalUser, _ *store.Intent) { user = u; user.User.Persona = "Buyer" })
	if err != nil {
		t.Fatal(err)
	}
	virtual := time.Date(2026, time.December, 21, 9, 0, 0, 0, c.Zone)
	for _, e := range []metrics.Event{
		{UserID: 1, SessionID: 4, Action: "shop.buy", Virtual: virtual.Add(time.Minute), Wall: time.Now(), Requests: []metrics.Request{{Method: "POST", Endpoint: "/orders", Outcome: "success", Duration: 100 * time.Millisecond}}},
		{UserID: 1, SessionID: 4, Action: "shop.view", Virtual: virtual, Wall: time.Now().Add(time.Second)},
	} {
		e.UserID, e.Generation = user.User.ID, user.Generation
		user.Generation++
		if err := db.Save(store.LocalResult{User: user, Event: e}); err != nil {
			t.Fatal(err)
		}
	}
	d := &dashboard{local: db}
	data, err := d.behavior(t.Context(), url.Values{"minutes": {"360"}})
	if err != nil {
		t.Fatal(err)
	}
	var got struct {
		Activity [][]row `json:"activity"`
		Sessions []struct {
			Actions []string `json:"actions"`
			Goal    bool     `json:"goal"`
			Persona string   `json:"persona"`
		} `json:"sessions"`
		Personas []row `json:"personas"`
	}
	if err := json.Unmarshal(data, &got); err != nil {
		t.Fatal(err)
	}
	if len(got.Activity) != 7 || len(got.Activity[0]) != 24 || got.Activity[0][9]["count"] != float64(2) {
		t.Fatalf("activity grid: %#v", got.Activity)
	}
	if len(got.Sessions) != 1 || len(got.Sessions[0].Actions) != 2 || got.Sessions[0].Actions[0] != "shop.view" || !got.Sessions[0].Goal || got.Sessions[0].Persona != "Buyer" {
		t.Fatalf("journey: %#v", got.Sessions)
	}
	preview, err := d.behavior(t.Context(), url.Values{"minutes": {"5"}, "preview": {"1"}, "step": {"shop.view", "shop.buy", "shop.buy"}})
	var result struct {
		Funnel struct {
			Counts []int
			Missed [][]row
		}
	}
	if err != nil || json.Unmarshal(preview, &result) != nil || !slices.Equal(result.Funnel.Counts, []int{1, 1, 0}) || len(result.Funnel.Missed[2]) != 1 {
		t.Fatalf("repeated steps: %s (%v)", preview, err)
	}
	filtered, err := d.behavior(t.Context(), url.Values{"minutes": {"360"}, "endpoint": {"POST /orders"}})
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(filtered, &got); err != nil {
		t.Fatal(err)
	}
	if len(got.Sessions) != 1 || len(got.Sessions[0].Actions) != 1 || got.Sessions[0].Actions[0] != "shop.buy" {
		t.Fatalf("endpoint filter: %#v", got.Sessions)
	}
}
