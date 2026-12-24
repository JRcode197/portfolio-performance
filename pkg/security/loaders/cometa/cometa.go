package cometa

import (
	"fmt"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/enrichman/portfolio-perfomance/pkg/security"
	"github.com/gocolly/colly/v2"
)

const baseURL = "https://www.cometafondo.it/andamenti/"

var comparti = map[string]string{
	"FP-Cometa-Crescita": "crescita/",
	// Cometa's official compartment is "Crescita"; this requested identifier is an alias.
	"FP-Cometa-Dinamico": "crescita/",
	"FP-Cometa-Reddito":  "reddito/",
}

type Cometa struct {
	name string
	isin string
	url  string
}

func New(name, isin string) *Cometa {
	c := &Cometa{name: name, isin: isin}
	if path, ok := comparti[isin]; ok {
		c.url = baseURL + path
	}
	return c
}

func (c *Cometa) Name() string { return c.name }

func (c *Cometa) ISIN() string { return c.isin }

func (c *Cometa) LoadQuotes() ([]security.Quote, error) {
	if c.url == "" {
		return nil, fmt.Errorf("unknown Cometa comparto: %s", c.isin)
	}

	quotes := []security.Quote{}
	var parseErr error

	collector := colly.NewCollector()
	collector.OnHTML("table", func(table *colly.HTMLElement) {
		// The page has several tables: keep only the one with the unit values
		// (DATA | QUOTA | ANDP), not the yearly returns.
		if !strings.EqualFold(strings.TrimSpace(table.DOM.Find("thead th").Eq(1).Text()), "QUOTA") {
			return
		}

		table.ForEach("tbody tr", func(_ int, row *colly.HTMLElement) {
			cells := row.DOM.Find("td")
			if cells.Length() < 2 || parseErr != nil {
				return
			}

			quote, err := parseQuote(cells.Eq(0).Text(), cells.Eq(1).Text())
			if err != nil {
				parseErr = err
				return
			}
			quotes = append(quotes, quote)
		})
	})

	if err := collector.Visit(c.url); err != nil {
		return nil, fmt.Errorf("visiting %s: %w", c.url, err)
	}
	if parseErr != nil {
		return nil, parseErr
	}
	if len(quotes) == 0 {
		return nil, fmt.Errorf("no quotes table found at %s", c.url)
	}

	sort.Slice(quotes, func(i, j int) bool {
		return quotes[i].Date.Before(quotes[j].Date)
	})

	return quotes, nil
}

// parseQuote converts a "MM/YYYY" period and an Italian decimal value.
// The date is set to the last day of the month.
func parseQuote(period, value string) (security.Quote, error) {
	date, err := time.Parse("01/2006", strings.TrimSpace(period))
	if err != nil {
		return security.Quote{}, fmt.Errorf("invalid period %q: %w", period, err)
	}

	closeQuote, err := strconv.ParseFloat(strings.ReplaceAll(strings.TrimSpace(value), ",", "."), 32)
	if err != nil {
		return security.Quote{}, fmt.Errorf("invalid value %q: %w", value, err)
	}

	return security.Quote{Date: date.AddDate(0, 1, -1), Close: float32(closeQuote)}, nil
}
