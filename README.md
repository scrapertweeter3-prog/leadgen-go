# leadgen-go

Fully loaded cost per signed client for paid freelance lead generation, in Go.
The library re-implements the model from ["Freelance Lead Generation With Paid
Ads, Priced Per Client"](https://extrahustles.com/freelancing/freelance-lead-generation-paid-ads/)
on [ExtraHustles](https://extrahustles.com/): rank ad networks by what one
signed client really costs once your own setup and qualification hours are
priced at your rate, not by the click price the ads dashboard shows.

The same math powers the [Flat Rate Dev](https://poketdev.com/) cost-per-use
tools.

## Usage

```go
row := leadgen.Inputs{
    AdSpend: 500, SetupHours: 8, QualificationHours: 1,
    HourlyRate: 75, Leads: 10, Clients: 1,
}
cost, _ := row.FullyLoadedCostPerClient() // 1850

funnel := leadgen.Funnel{Clicks: 100, ConvertPct: 10, ReplyPct: 50, BookPct: 60, CloseDivisor: 3}
clients, _ := funnel.ExpectedClients() // 1
```

## API

- `Inputs.FullyLoadedCostPerClient()` — (ad spend + setup hours x rate + leads x qualification hours x rate) / clients signed
- `Inputs.CashCostPerLead()` — ad spend / leads
- `Funnel.ExpectedClients()` — click -> lead -> reply -> call -> signed waterfall
- `Inputs.MinViableClientValue(multiple)` — the 2x-3x client-value test line from the article

## Article numbers, verified

| Channel | Effective CPC | Signed per $500 | Fully loaded per client |
| --- | --- | --- | --- |
| Microsoft Ads | $2.50 | 2 | $1,300 |
| Google Search | $5.00 | 1 | $1,850 |
| Meta | $1.00 | 1 | $2,225 |
| LinkedIn | $8.00 | 0.5 | $2,950 |
| Pinterest | $0.50 | 0.5 | $3,700 |

MIT (c) Poket Dev LLC. Part of the Flat Rate Dev tool family.
