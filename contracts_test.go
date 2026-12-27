package contracts

import (
	"encoding/json"
	"os"
	"testing"
)

func TestFixturesUnmarshal(t *testing.T) {
	raw, err := os.ReadFile("fixtures/offers.json")
	if err != nil {
		t.Fatal(err)
	}
	var offers OfferRegistryDocument
	if err := json.Unmarshal(raw, &offers); err != nil {
		t.Fatal(err)
	}
	if offers.SchemaVersion != SchemaVersion || len(offers.Offers) == 0 {
		t.Fatalf("offers fixture: version=%q offers=%d", offers.SchemaVersion, len(offers.Offers))
	}
	raw, err = os.ReadFile("fixtures/probe-evidence.json")
	if err != nil {
		t.Fatal(err)
	}
	var probe ProbeEvidenceDocument
	if err := json.Unmarshal(raw, &probe); err != nil {
		t.Fatal(err)
	}
	if len(probe.Results) == 0 {
		t.Fatal("probe fixture empty")
	}
	raw, err = os.ReadFile("fixtures/lifecycle-event.json")
	if err != nil {
		t.Fatal(err)
	}
	var event LifecycleEvent
	if err := json.Unmarshal(raw, &event); err != nil {
		t.Fatal(err)
	}
	if event.Event == "" {
		t.Fatal("lifecycle fixture empty")
	}
}
