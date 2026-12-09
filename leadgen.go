// Package leadgen computes the fully loaded cost of one signed client from
// paid lead generation, following the "Freelance Lead Generation With Paid
// Ads, Priced Per Client" model: cash spend plus your own hours priced at
// your rate, divided by clients actually signed.
package leadgen

import "errors"

// Inputs models one paid-ads test in cash and hours.
type Inputs struct {
	AdSpend            float64 // cash paid to the ad network
	SetupHours         float64 // campaign, landing page, tracking build
	QualificationHours float64 // hours spent qualifying each lead
	HourlyRate         float64 // what an hour of your time bills for
	Leads              float64 // leads delivered by the campaign
	Clients            float64 // clients actually signed
}

var (
	ErrNegative      = errors.New("leadgen: inputs cannot be negative")
	ErrNoClients     = errors.New("leadgen: clients signed must be positive")
	ErrNonPositive   = errors.New("leadgen: clicks and conversion counts must be positive")
)

func (in Inputs) validate() error {
	if in.AdSpend < 0 || in.SetupHours < 0 || in.QualificationHours < 0 ||
		in.HourlyRate < 0 || in.Leads < 0 {
		return ErrNegative
	}
	if in.Clients <= 0 {
		return ErrNoClients
	}
	return nil
}

// FullyLoadedCostPerClient returns (ad spend + setup hours*rate +
// leads*qualification hours*rate) / clients signed.
func (in Inputs) FullyLoadedCostPerClient() (float64, error) {
	if err := in.validate(); err != nil {
		return 0, err
	}
	cash := in.AdSpend + in.SetupHours*in.HourlyRate + in.Leads*in.QualificationHours*in.HourlyRate
	return cash / in.Clients, nil
}

// CashCostPerLead returns the ad spend divided by leads delivered.
func (in Inputs) CashCostPerLead() (float64, error) {
	if err := in.validate(); err != nil {
		return 0, err
	}
	if in.Leads <= 0 {
		return 0, ErrNonPositive
	}
	return in.AdSpend / in.Leads, nil
}

// Funnel models the click-to-client waterfall: of Clicks, ConvertPct percent
// become leads, ReplyPct of leads reply, BookPct of replies book a call, and
// one in CloseDivisor calls signs.
type Funnel struct {
	Clicks     float64
	ConvertPct float64 // clicks -> leads
	ReplyPct   float64 // leads -> replies
	BookPct    float64 // replies -> calls
	CloseDivisor float64 // calls per signed client (3 = one in three signs)
}

// ExpectedClients returns the expected number of signed clients for the funnel.
func (f Funnel) ExpectedClients() (float64, error) {
	if f.Clicks <= 0 || f.ConvertPct <= 0 || f.ReplyPct <= 0 || f.BookPct <= 0 || f.CloseDivisor <= 0 {
		return 0, ErrNonPositive
	}
	leads := f.Clicks * f.ConvertPct / 100
	replies := leads * f.ReplyPct / 100
	calls := replies * f.BookPct / 100
	return calls / f.CloseDivisor, nil
}

// BreakevenClientValue returns the average client value at which paid ads
// exactly break even against the fully loaded cost.
func (in Inputs) BreakevenClientValue() (float64, error) {
	return in.FullyLoadedCostPerClient()
}

// MinViableClientValue applies the article's 2x-3x safety band: ads are only
// worth testing when the average client clears fully loaded cost by 2x-3x.
func (in Inputs) MinViableClientValue(multiple float64) (float64, error) {
	if multiple <= 0 {
		return 0, ErrNonPositive
	}
	c, err := in.FullyLoadedCostPerClient()
	if err != nil {
		return 0, err
	}
	return c * multiple, nil
}
