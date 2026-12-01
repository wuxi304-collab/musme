package main

import (
	"encoding/json"
	"strings"
	"testing"
)

// A credit is an exact name or an exact alias; two namesakes stay separate.
func TestExactArtistMatchesUsesNameAndAlias(t *testing.T) {
	candidates := []mbArtist{
		{ID: "one", Name: "鄧麗君", Aliases: []mbAlias{{Name: "邓丽君"}}},
		{ID: "two", Name: "Teresa Teng"},
		{ID: "three", Name: "邓丽君", Score: 72},
	}
	got := exactArtistMatches("邓丽君", candidates)
	if len(got) != 2 || got[0].ID != "one" || got[1].ID != "three" {
		t.Fatalf("matched %v, want the alias and the exact namesake", got)
	}
	if got := exactArtistMatches("Nobody", candidates); len(got) != 0 {
		t.Fatalf("matched %v for a name no candidate carries", got)
	}
}

// The same letters in another case are a different stage name when an exact
// case match exists; only a sole case-insensitive match may be used.
func TestExactArtistMatchesKeepsCaseFirst(t *testing.T) {
	candidates := []mbArtist{{ID: "right", Name: "AViVA"}, {ID: "other", Name: "Aviva"}}
	got := exactArtistMatches("AViVA", candidates)
	if len(got) != 1 || got[0].ID != "right" {
		t.Fatalf("matched %v, want only the case-exact name", got)
	}
	if got := exactArtistMatches("aviva", []mbArtist{{ID: "only", Name: "Aviva"}}); len(got) != 1 || got[0].ID != "only" {
		t.Fatalf("matched %v for a sole case-insensitive candidate", got)
	}
}

// The app's separator list is the one used here; a comma stays inside a band
// name and an ampersand does not split a credit.
func TestSplitArtistCreditUsesAppSeparators(t *testing.T) {
	for _, credit := range []string{"A / B", "A; B", "A、B", "A feat. B", "A ft. B"} {
		if got := splitArtistCredit(credit); len(got) != 2 {
			t.Errorf("%q split into %v", credit, got)
		}
	}
	for _, credit := range []string{"Earth, Wind & Fire", "ZxKAI&SLXUGHTER", "邓丽君, 王菲"} {
		if got := splitArtistCredit(credit); len(got) != 1 {
			t.Errorf("%q split into %v", credit, got)
		}
	}
}

// Wikidata facts are read only when stated; a missing claim leaves the field
// empty rather than guessing.
func TestWikidataProfileReadsOnlyStatedFacts(t *testing.T) {
	var entity wikidataEntity
	raw := `{
		"id": "Q1",
		"labels": {"zh": {"language": "zh", "value": "邓丽君"}},
		"descriptions": {"en": {"language": "en", "value": "Taiwanese singer"}},
		"claims": {
			"P569": [{"mainsnak": {"snaktype": "value", "datavalue": {"type": "time", "value": {"time": "+1953-01-29T00:00:00Z"}}}}],
			"P27": [{"mainsnak": {"snaktype": "value", "datavalue": {"type": "wikibase-entityid", "value": {"id": "Q865"}}}}]
		}
	}`
	if err := json.Unmarshal([]byte(raw), &entity); err != nil {
		t.Fatal(err)
	}
	if got := wikidataBirthDate(entity); got != "1953-01-29" {
		t.Fatalf("birth date %q", got)
	}
	if got := wikidataCountryIDs(entity); len(got) != 1 || got[0] != "Q865" {
		t.Fatalf("country ids %v", got)
	}
	if got := localizedWikidataText(entity.Descriptions, "zh", "en"); got != "Taiwanese singer" {
		t.Fatalf("description %q", got)
	}

	var empty wikidataEntity
	if got := wikidataBirthDate(empty); got != "" {
		t.Fatalf("empty entity produced a birth date %q", got)
	}
	if got := wikidataCountryIDs(empty); len(got) != 0 {
		t.Fatalf("empty entity produced countries %v", got)
	}
}

// The file the app reads keeps exactly the agreed field names and writes an
// empty string for a fact that was not found.
func TestArtistProfilesFileKeepsContractFields(t *testing.T) {
	raw, err := json.Marshal(artistProfilesFile{Version: 1, Profiles: []artistProfile{{Name: "Westlife"}}})
	if err != nil {
		t.Fatal(err)
	}
	text := string(raw)
	for _, field := range []string{`"version":1`, `"profiles"`, `"name":"Westlife"`, `"ambiguous":false`, `"biography":""`, `"born":""`, `"country":""`, `"sourceUrl":""`, `"fetchedAt":""`} {
		if !strings.Contains(text, field) {
			t.Errorf("profile JSON is missing %s: %s", field, text)
		}
	}
}
