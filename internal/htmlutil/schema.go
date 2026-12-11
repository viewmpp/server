package htmlutil

import (
	"encoding/json"
	"html/template"
	"server/internal/examples"
	"server/internal/landing"
	"strings"
)

const (
	siteName      = "View MPP"
	siteAltName   = "MPP viewer"
	schemaContext = "https://schema.org"
	homeCrumb     = "Home"
)

type schemaRef struct {
	ID string `json:"@id"`
}

type schemaImage struct {
	Type   string `json:"@type"`
	URL    string `json:"url"`
	Width  int    `json:"width"`
	Height int    `json:"height"`
}

type schemaOrganization struct {
	Type string       `json:"@type"`
	ID   string       `json:"@id"`
	Name string       `json:"name"`
	URL  string       `json:"url"`
	Logo *schemaImage `json:"logo,omitempty"`
}

type schemaWebsite struct {
	Type          string    `json:"@type"`
	ID            string    `json:"@id"`
	URL           string    `json:"url"`
	Name          string    `json:"name"`
	AlternateName string    `json:"alternateName"`
	Publisher     schemaRef `json:"publisher"`
}

type schemaOffer struct {
	Type          string `json:"@type"`
	Name          string `json:"name,omitempty"`
	Description   string `json:"description,omitempty"`
	Price         string `json:"price"`
	PriceCurrency string `json:"priceCurrency"`
}

type schemaApplication struct {
	Type                string        `json:"@type"`
	ID                  string        `json:"@id"`
	Name                string        `json:"name"`
	URL                 string        `json:"url"`
	ApplicationCategory string        `json:"applicationCategory"`
	OperatingSystem     string        `json:"operatingSystem"`
	BrowserRequirements string        `json:"browserRequirements"`
	IsAccessibleForFree bool          `json:"isAccessibleForFree"`
	FeatureList         []string      `json:"featureList"`
	Offers              []schemaOffer `json:"offers"`
	Publisher           schemaRef     `json:"publisher"`
}

type schemaAnswer struct {
	Type string `json:"@type"`
	Text string `json:"text"`
}

type schemaQuestion struct {
	Type           string       `json:"@type"`
	Name           string       `json:"name"`
	AcceptedAnswer schemaAnswer `json:"acceptedAnswer"`
}

type schemaFAQ struct {
	Type       string           `json:"@type"`
	MainEntity []schemaQuestion `json:"mainEntity"`
}

type schemaListItem struct {
	Type     string `json:"@type"`
	Position int    `json:"position"`
	Name     string `json:"name"`
	Item     string `json:"item,omitempty"`
}

type schemaBreadcrumbs struct {
	Type  string           `json:"@type"`
	Items []schemaListItem `json:"itemListElement"`
}

type schemaDocument struct {
	Context string `json:"@context"`
	Graph   []any  `json:"@graph"`
}

type Crumb struct {
	Name string
	URL  string
}

const examplePrefix = "/example/"

func (p Page) Crumbs() []Crumb {
	return p.trail()
}

func (p Page) Schema() template.JS {
	if baseURL == "" || p.Slug == "" {
		return ""
	}

	if strings.HasPrefix(p.Slug, examplePrefix) {
		trail := p.trail()
		if trail == nil {
			return ""
		}
		return encode(breadcrumbs(trail))
	}

	page := landing.BySlug(p.Slug)
	if page.Slug == "" {
		return ""
	}

	if page.Slug == "/" {
		return encode(website(), organization(true), application(p.PassOffered))
	}

	nodes := make([]any, 0, 4)

	if page.Tool || page.Slug == "/pricing" {
		nodes = append(nodes, organization(false), application(p.PassOffered))
	}

	if page.Slug == "/pricing" {
		nodes = append(nodes, pricingFAQ(p.PassOffered))
	}

	return encode(append(nodes, breadcrumbs(p.trail()))...)
}

func (p Page) trail() []Crumb {
	if name, isExample := strings.CutPrefix(p.Slug, examplePrefix); isExample {
		e, exists := examples.ByName(name)
		if !exists {
			return nil
		}

		return []Crumb{
			{Name: homeCrumb, URL: "/"},
			{Name: landing.BySlug("/examples").Label, URL: "/examples"},
			{Name: e.Label},
		}
	}

	page := landing.BySlug(p.Slug)
	if page.Slug == "" || page.Slug == "/" {
		return nil
	}

	return []Crumb{
		{Name: homeCrumb, URL: "/"},
		{Name: page.Label},
	}
}

func website() schemaWebsite {
	return schemaWebsite{
		Type:          "WebSite",
		ID:            baseURL + "/#website",
		URL:           baseURL + "/",
		Name:          siteName,
		AlternateName: siteAltName,
		Publisher:     schemaRef{ID: baseURL + "/#organization"},
	}
}

func organization(withLogo bool) schemaOrganization {
	node := schemaOrganization{
		Type: "Organization",
		ID:   baseURL + "/#organization",
		Name: siteName,
		URL:  baseURL + "/",
	}

	if withLogo {
		node.Logo = &schemaImage{
			Type:   "ImageObject",
			URL:    baseURL + "/static/icons/icon-192.png",
			Width:  192,
			Height: 192,
		}
	}

	return node
}

func application(passOffered bool) schemaApplication {
	offers := []schemaOffer{
		{
			Type:          "Offer",
			Name:          "Free",
			Description:   "Read plans, export to Excel, print A4 or Letter PDFs, compare versions and filter lookaheads on screen; up to 20 saved plans and 2 share links with a free account.",
			Price:         "0",
			PriceCurrency: "USD",
		},
	}

	if passOffered {
		offers = append(offers, schemaOffer{
			Type:          "Offer",
			Name:          "7-Day Pass",
			Description:   "One-time 7-day Pro access with no renewal.",
			Price:         "12",
			PriceCurrency: "USD",
		})
	}

	offers = append(offers,
		schemaOffer{
			Type:          "Offer",
			Name:          "Pro Monthly",
			Description:   "A3 and Tabloid unbranded PDFs, Excel report with timeline in cells, lookahead and change-report workbooks, unlimited saved plans and password-protected links, 50 MB uploads.",
			Price:         "19",
			PriceCurrency: "USD",
		},
		schemaOffer{
			Type:          "Offer",
			Name:          "Pro Yearly",
			Description:   "Annual Pro subscription with all Pro exports, unlimited saved plans and password-protected links.",
			Price:         "149",
			PriceCurrency: "USD",
		},
	)

	return schemaApplication{
		Type:                "SoftwareApplication",
		ID:                  baseURL + "/#app",
		Name:                siteName,
		URL:                 baseURL + "/",
		ApplicationCategory: "BusinessApplication",
		OperatingSystem:     "Any (web browser)",
		BrowserRequirements: "Requires JavaScript",
		IsAccessibleForFree: true,
		FeatureList: []string{
			"Opens .mpp, Microsoft Project .xml, .mpx, .mpd and Primavera .xer files",
			"Interactive Gantt chart with dependencies, critical path and non-working days",
			"Task table with search, Activity IDs and collapsible hierarchy",
			"Task detail panel with dates, duration, progress, resources and notes",
			"Export to Excel (.xlsx) and Excel report with timeline drawn in cells",
			"Export to PDF on A4, A3, Letter or Tabloid",
			"Compare two schedule versions and export the change report workbook",
			"2, 3 and 6-week lookahead filter and workbook export",
			"Living read-only and password-protected share links",
		},
		Offers:    offers,
		Publisher: schemaRef{ID: baseURL + "/#organization"},
	}
}

func pricingFAQ(passOffered bool) schemaFAQ {
	items := []schemaQuestion{
		{
			Type: "Question",
			Name: "Do I have to pay to read a file someone sent me?",
			AcceptedAnswer: schemaAnswer{
				Type: "Answer",
				Text: "No, and you do not need an account either. Drop the file, read the chart, and download the spreadsheet if you want one. Nothing is stored and nothing is charged.",
			},
		},
		{
			Type: "Question",
			Name: "What happens to my plans if I stay on the free tier?",
			AcceptedAnswer: schemaAnswer{
				Type: "Answer",
				Text: "They stay. The free tier keeps up to 20 saved plans and 2 live share links; going over the cap stops new saves, it never deletes an old one.",
			},
		},
		{
			Type: "Question",
			Name: "What happens when Pro ends?",
			AcceptedAnswer: schemaAnswer{
				Type: "Answer",
				Text: "You drop back to the free tier. No plan is deleted and public links keep working, but sharing returns to 2 links at a time, saving stops above 20 plans, and password-protected links become private.",
			},
		},
	}

	if passOffered {
		items = append(items, schemaQuestion{
			Type: "Question",
			Name: "Can I pay for just one week?",
			AcceptedAnswer: schemaAnswer{
				Type: "Answer",
				Text: "Yes. The 7-day pass is $12, charged once, and it does not renew, so there is nothing to cancel.",
			},
		})
	}

	items = append(items,
		schemaQuestion{
			Type: "Question",
			Name: "Can I get a refund?",
			AcceptedAnswer: schemaAnswer{
				Type: "Answer",
				Text: "Yes, within 14 days of your first payment, in full - write to support@viewmpp.com.",
			},
		},
		schemaQuestion{
			Type: "Question",
			Name: "Who handles the payment?",
			AcceptedAnswer: schemaAnswer{
				Type: "Answer",
				Text: "Paddle.com is our reseller and merchant of record. Paddle takes the payment, adds sales tax or VAT where it applies and sends the receipt.",
			},
		},
	)

	return schemaFAQ{Type: "FAQPage", MainEntity: items}
}

func breadcrumbs(trail []Crumb) schemaBreadcrumbs {
	items := make([]schemaListItem, 0, len(trail))

	for i, c := range trail {
		item := schemaListItem{
			Type:     "ListItem",
			Position: i + 1,
			Name:     c.Name,
		}

		if c.URL != "" {
			item.Item = baseURL + c.URL
		}

		items = append(items, item)
	}

	return schemaBreadcrumbs{Type: "BreadcrumbList", Items: items}
}

func encode(nodes ...any) template.JS {
	body, err := json.Marshal(schemaDocument{Context: schemaContext, Graph: nodes})
	if err != nil {
		return ""
	}

	return template.JS(body)
}
