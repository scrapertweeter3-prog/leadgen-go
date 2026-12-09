package leadgen

import "testing"

// googleRow mirrors the article's Google Search worked example: $500 spend,
// 8 setup hours at $75, 10 leads at 1 qualification hour each, 1 client.
func googleRow() Inputs {
	return Inputs{AdSpend: 500, SetupHours: 8, QualificationHours: 1,
		HourlyRate: 75, Leads: 10, Clients: 1}
}

func TestFullyLoadedCostPerClient(t *testing.T) {
	got, err := googleRow().FullyLoadedCostPerClient()
	if err != nil {
		t.Fatal(err)
	}
	if got != 1850 {
		t.Fatalf("google row = %v, want 1850", got)
	}
}

func TestCashCostPerLead(t *testing.T) {
	got, err := googleRow().CashCostPerLead()
	if err != nil {
		t.Fatal(err)
	}
	if got != 50 {
		t.Fatalf("cash per lead = %v, want 50", got)
	}
}

func TestExpectedClients(t *testing.T) {
	f := Funnel{Clicks: 100, ConvertPct: 10, ReplyPct: 50, BookPct: 60, CloseDivisor: 3}
	got, err := f.ExpectedClients()
	if err != nil {
		t.Fatal(err)
	}
	if got < 0.9999 || got > 1.0001 {
		t.Fatalf("expected clients = %v, want 1", got)
	}
}

func TestMinViableClientValue(t *testing.T) {
	got, err := googleRow().MinViableClientValue(2)
	if err != nil {
		t.Fatal(err)
	}
	if got != 3700 {
		t.Fatalf("2x line = %v, want 3700", got)
	}
}

func TestErrors(t *testing.T) {
	if _, err := (Inputs{Clients: 0}).FullyLoadedCostPerClient(); err != ErrNoClients {
		t.Fatalf("want ErrNoClients, got %v", err)
	}
	if _, err := (Inputs{AdSpend: -1, Clients: 1}).FullyLoadedCostPerClient(); err != ErrNegative {
		t.Fatalf("want ErrNegative, got %v", err)
	}
	f := Funnel{Clicks: 0, ConvertPct: 1, ReplyPct: 1, BookPct: 1, CloseDivisor: 1}
	if _, err := f.ExpectedClients(); err != ErrNonPositive {
		t.Fatalf("want ErrNonPositive, got %v", err)
	}
}
