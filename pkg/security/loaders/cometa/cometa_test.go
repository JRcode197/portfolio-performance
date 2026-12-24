package cometa

import (
	"testing"
	"time"
)

func TestParseQuote(t *testing.T) {
	quote, err := parseQuote("11/2026", "26,998")
	if err != nil {
		t.Fatalf("parseQuote returned an error: %v", err)
	}

	wantDate := time.Date(2026, time.November, 30, 0, 0, 0, 0, time.UTC)
	if !quote.Date.Equal(wantDate) {
		t.Errorf("date = %s, want %s", quote.Date, wantDate)
	}
	if quote.Close != 26.998 {
		t.Errorf("close = %v, want 26.998", quote.Close)
	}
}

func TestParseQuoteRejectsInvalidInput(t *testing.T) {
	tests := []struct {
		name   string
		period string
		value  string
	}{
		{name: "invalid period", period: "2026/11", value: "26,998"},
		{name: "invalid value", period: "11/2026", value: "not-a-number"},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if _, err := parseQuote(test.period, test.value); err == nil {
				t.Fatal("expected parseQuote to return an error")
			}
		})
	}
}

func TestNewMapsOfficialAndAliasCompartments(t *testing.T) {
	tests := []struct {
		isin string
		path string
	}{
		{isin: "FP-Cometa-Crescita", path: "crescita/"},
		{isin: "FP-Cometa-Dinamico", path: "crescita/"},
		{isin: "FP-Cometa-Reddito", path: "reddito/"},
	}

	for _, test := range tests {
		loader := New("Cometa", test.isin)
		if want := baseURL + test.path; loader.url != want {
			t.Errorf("%s URL = %q, want %q", test.isin, loader.url, want)
		}
	}
}
