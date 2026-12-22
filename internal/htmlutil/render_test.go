package htmlutil

import (
	"bytes"
	"html/template"
	"server/internal/assert"
	"server/internal/examples"
	"server/internal/landing"
	"server/internal/session"
	"strings"
	"testing"
	"time"
)

type stubProject struct {
	PublicID  string
	FileName  string
	Access    string
	CreatedAt time.Time
	Preview   any
}

type stubForm struct {
	Token       string
	Email       string
	Next        string
	SentTo      string
	LinkLife    string
	EmailTaken  bool
	FileName    string
	FieldErrors map[string]string
}

type stubMove struct {
	Name string
	Days int64
}

type stubComparison struct {
	PreviousName, CurrentName     string
	Pair, FinishOld, FinishNew    string
	FinishDays                    int64
	Added, Removed, Entered, Left []string
	Edited, Links, MovedCount     int
	Overlap                       int
	Moved                         []stubMove
}

func projects() []stubProject {
	return []stubProject{{PublicID: "abc123", FileName: "plan.mpp", Access: "public", CreatedAt: time.Now()}}
}

func TestEveryPageTemplateRenders(t *testing.T) {
	pages, err := NewPages()
	assert.NilError(t, err)

	form := stubForm{Token: "tok", Email: "a@b.c", EmailTaken: true, FileName: "plan.mpp", FieldErrors: map[string]string{"email": "bad", "password": "bad", "current": "bad", "confirm": "bad"}}

	states := []struct {
		name string
		page Page
	}{
		{"anonymous", Page{}},
		{"free unverified", Page{UserEmail: "a@b.c"}},
		{"free verified", Page{UserEmail: "a@b.c", Verified: true, CanShare: true}},
		{"pro", Page{UserEmail: "a@b.c", Verified: true, Pro: true, CanShare: true}},
		{"owner, private", Page{UserEmail: "a@b.c", Verified: true, ProjectID: "abc123", IsOwner: true, Access: "private", CanShare: true}},
		{"owner, shared", Page{UserEmail: "a@b.c", Verified: true, ProjectID: "abc123", IsOwner: true, Access: "public"}},
		{"updated link", Page{ProjectID: "abc123", Access: "public", PreviousFileName: "plan rev13.mpp", UpdatedOn: "12 Nov 2026", UpdatedAt: "2026-11-12T21:20:59Z"}},
		{"example page", Page{ExampleName: "viaduct", ExampleLabel: "Viaduct", FileName: "виадук.mpp"}},
		{"with flash", Page{UserEmail: "a@b.c", Flash: "done", SavedNote: "20 of 20"}},
		{"billing, anonymous", Page{Billing: true, PassOffered: true}},
		{"billing, free", Page{UserEmail: "a@b.c", Verified: true, Billing: true, PassOffered: true}},
		{"billing, unverified", Page{UserEmail: "a@b.c", Billing: true, PassOffered: true}},
		{"billing, on a pass", Page{UserEmail: "a@b.c", Verified: true, Pro: true, Billing: true, PassOffered: true, PaidStatus: "pass", PaidDate: "16 Dec 2026", ProWarning: "ends in 7 days"}},
		{"billing, early access", Page{UserEmail: "a@b.c", Verified: true, Pro: true, Billing: true, ProUntil: "20 Nov 2026", ProWarning: "ends in 7 days"}},
		{"billing, paid", Page{UserEmail: "a@b.c", Verified: true, Pro: true, Billing: true, PaidStatus: "active", PaidDate: "13 Dec 2026", CheckoutDone: true}},
		{"billing, cancelled", Page{UserEmail: "a@b.c", Verified: true, Pro: true, Billing: true, PaidStatus: "cancelled", PaidYearly: true, PaidDate: "13 Nov 2027"}},
		{"billing, past due", Page{UserEmail: "a@b.c", Verified: true, Pro: true, Billing: true, PaidStatus: "past_due"}},
	}

	templates := map[string]*template.Template{
		"app": pages.App, "convert": pages.Convert, "examples": pages.Examples,
		"projects": pages.Projects, "account": pages.Account, "pricing": pages.Pricing,
		"share":   pages.Share,
		"cookies": pages.Cookies,
		"privacy": pages.Privacy, "terms": pages.Terms, "refunds": pages.Refunds, "signin": pages.Signin,
		"signup": pages.Signup, "verify": pages.Verify, "forgot": pages.Forgot,
		"reset": pages.Reset, "unlock": pages.Unlock, "mac": pages.Mac,
		"without-project": pages.WithoutProject,
		"comparison":      pages.Comparison,
		"lookahead":       pages.Lookahead,
	}

	for name, tmpl := range templates {
		for _, state := range states {
			t.Run(name+"/"+state.name, func(t *testing.T) {
				page := state.page
				page.Examples = examples.All()

				switch name {
				case "app", "examples":
					page.Form = examples.All()
				case "convert", "projects":
					page.Form = projects()
				case "comparison":
					page.Form = stubComparison{
						PreviousName: "v1.mpp", CurrentName: "v2.mpp", Overlap: 96,
						Pair: `{"previous":{}}`, FinishOld: "12 Jun 2026", FinishNew: "19 Jun 2026", FinishDays: 7,
						Added: []string{"Asbestos re-inspection"}, Removed: []string{"Temporary hoardings"},
						Entered: []string{"Mechanical first fix"}, Left: []string{"Measured survey"},
						Moved: []stubMove{{Name: "Snagging", Days: 7}},
					}
				default:
					page.Form = form
				}

				var buf bytes.Buffer
				if err := tmpl.ExecuteTemplate(&buf, "base", page); err != nil {
					t.Fatalf("%s: %v", name, err)
				}
				if buf.Len() == 0 {
					t.Fatal("rendered nothing")
				}
			})
		}
	}
}

func TestTheResetPageDropsTheFormOnceTheLinkIsSent(t *testing.T) {
	pages, err := NewPages()
	assert.NilError(t, err)

	sent := Page{Form: stubForm{SentTo: "a@b.c", LinkLife: "one hour"}}

	var buf bytes.Buffer
	assert.NilError(t, pages.Forgot.ExecuteTemplate(&buf, "base", sent))

	body := buf.String()

	if !strings.Contains(body, "a@b.c") {
		t.Error("the address the link went to is not shown: it is the one thing worth checking on this screen")
	}

	if !strings.Contains(body, "one hour") {
		t.Error("the link lifetime is not shown")
	}

	if strings.Contains(body, `action="/reset"`) {
		t.Error("the email form is still on the page: it invites a second submission that the rate limit will refuse")
	}
}

func TestOnlyPagesWithoutAFormAreCachedPublicly(t *testing.T) {
	plain := &session.Session{}

	if got := cacheControl(Page{Public: true}, plain); got != "public, max-age=300" {
		t.Errorf("a public page without a form is %q, want it cacheable", got)
	}

	withForm := &session.Session{}
	withForm.CSRF()

	if got := cacheControl(Page{Public: true}, withForm); got != "no-store" {
		t.Errorf("cache-control = %q for a page carrying a csrf token: a shared cache would hand one token to every visitor", got)
	}
}

func renderState(t *testing.T, tmpl *template.Template, page Page) string {
	t.Helper()
	page.sess = &session.Session{}
	if page.Form == nil {
		page.Form = stubForm{}
	}
	var buf bytes.Buffer
	assert.NilError(t, tmpl.ExecuteTemplate(&buf, "base", page))
	return buf.String()
}

func TestAuthPagesDescribeOnlyKnownCheckoutPlans(t *testing.T) {
	pages, err := NewPages()
	assert.NilError(t, err)

	for _, page := range []struct {
		name  string
		tmpl  *template.Template
		intro string
	}{
		{"signup", pages.Signup, "Free, no card needed."},
		{"signin", pages.Signin, "Access your saved schedules and links."},
	} {
		for _, tc := range []struct {
			next string
			plan string
		}{
			{"/billing/pay?plan=pass", "7-day Pro pass. Pay $12 once, no renewal."},
			{"/billing/pay?plan=monthly", "renews monthly at $19."},
			{"/billing/pay?plan=yearly", "renews yearly at $149."},
			{"/billing/pay?plan=pass&other=1", ""},
			{"/billing/pay?plan=unknown", ""},
			{"/projects", ""},
			{"", ""},
		} {
			body := renderState(t, page.tmpl, Page{Form: stubForm{Next: tc.next}})
			if strings.Contains(body, "Continue to checkout") != (tc.plan != "") ||
				strings.Contains(body, page.intro) != (tc.plan == "") ||
				!strings.Contains(body, tc.plan) {
				t.Errorf("%s showed the wrong intro for next=%q", page.name, tc.next)
			}
		}
	}
}

func TestEachAccountStateOffersTheRightAction(t *testing.T) {
	pages, err := NewPages()
	assert.NilError(t, err)

	const (
		trial    = `action="/subscribe"`
		checkout = `href="/billing/pay?plan=`
		portal   = `href="/billing/portal"`
	)

	tests := []struct {
		name    string
		page    Page
		want    []string
		without []string
	}{
		{"before launch, free", Page{UserEmail: "a@b.c", Verified: true},
			[]string{trial, "Upgrade to Pro"}, []string{checkout, portal}},
		{"free, with the pass on sale", Page{UserEmail: "a@b.c", Verified: true, Billing: true, PassOffered: true},
			[]string{`plan=pass`, "$12 for 7 days", `plan=monthly`, "$19 / month", `plan=yearly`, "$149 / year"}, []string{trial, portal, "free trial"}},
		{"free, without the pass", Page{UserEmail: "a@b.c", Verified: true, Billing: true},
			[]string{`plan=monthly`, `plan=yearly`}, []string{`plan=pass`, trial, portal}},
		{"awaiting access", Page{UserEmail: "a@b.c", Billing: true, PassOffered: true, CheckoutDone: true},
			[]string{"data-checkout-pending", `href="/account?checkout=done"`, "View plan options"}, []string{checkout, "Payment received", "Pro is active"}},
		{"return with existing free Pro", Page{UserEmail: "a@b.c", Billing: true, Pro: true, CheckoutDone: true},
			[]string{"Billing details may take a moment", "View plan options"}, []string{checkout, "data-checkout-pending", "Payment received"}},
		{"return with pass", Page{UserEmail: "a@b.c", Billing: true, Pro: true, PaidStatus: "pass", CheckoutDone: true},
			[]string{"Pro is active", "return there to finish your export", "View plan options"}, []string{checkout, "data-checkout-pending", portal}},
		{"return with subscription", Page{UserEmail: "a@b.c", Billing: true, Pro: true, PaidStatus: "active", CheckoutDone: true},
			[]string{"Pro is active", portal}, []string{checkout, "data-checkout-pending"}},
		{"on a pass", Page{UserEmail: "a@b.c", Verified: true, Pro: true, Billing: true, PassOffered: true, PaidStatus: "pass", PaidDate: "16 Dec 2026"},
			[]string{"7-day pass, until 16 Dec 2026", checkout}, []string{trial, portal, "renews"}},
		{"end of early access", Page{UserEmail: "a@b.c", Verified: true, Pro: true, Billing: true, ProUntil: "20 Nov 2026"},
			[]string{checkout, "free until 20 Nov 2026"}, []string{trial, portal}},
		{"early access with months left", Page{UserEmail: "a@b.c", Verified: true, Pro: true, Billing: true, ProUntil: "16 Feb 2027", BuyClosed: true, BuyFrom: "9 Feb 2027"},
			[]string{"free until 16 Feb 2027", "Paid plans open on 9 Feb 2027"}, []string{checkout, trial, portal}},
		{"lifetime grant", Page{UserEmail: "a@b.c", Verified: true, Pro: true, Billing: true, BuyClosed: true},
			nil, []string{checkout, trial, portal, "Paid plans open"}},
		{"paying", Page{UserEmail: "a@b.c", Verified: true, Pro: true, Billing: true, PaidStatus: "active", PaidDate: "13 Dec 2026"},
			[]string{portal, "monthly, renews 13 Dec 2026"}, []string{trial, checkout}},
		{"cancelled", Page{UserEmail: "a@b.c", Verified: true, Pro: true, Billing: true, PaidStatus: "cancelled", PaidDate: "13 Dec 2026"},
			[]string{portal, "Pro stays until 13 Dec 2026"}, []string{checkout}},
		{"unconfirmed email", Page{UserEmail: "a@b.c", Billing: true, PassOffered: true},
			[]string{checkout, `plan=pass`}, []string{trial}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			body := renderState(t, pages.Account, tt.page)
			for _, s := range tt.want {
				if !strings.Contains(body, s) {
					t.Errorf("missing %s", s)
				}
			}
			for _, s := range tt.without {
				if strings.Contains(body, s) {
					t.Errorf("offers %s, which this state must not see", s)
				}
			}
		})
	}
}

func TestThePricingPageSellsOnlyOncePaymentsAreOffered(t *testing.T) {
	pages, err := NewPages()
	assert.NilError(t, err)

	before := renderState(t, pages.Pricing, Page{UserEmail: "a@b.c", Verified: true})
	if strings.Contains(before, `href="/billing/pay?plan=`) {
		t.Error("the pricing page sells Pro before payments are offered")
	}
	if strings.Contains(before, "plans__was") {
		t.Error("a struck-through price that was never charged is back on the page")
	}

	anonymous := renderState(t, pages.Pricing, Page{Billing: true, PassOffered: true})
	for _, want := range []string{
		`href="/billing/pay?plan=monthly"`,
		`href="/billing/pay?plan=yearly"`,
		`href="/billing/pay?plan=pass"`,
		"You'll create an account on the next step",
		"$12 for 7 days",
		"Can I pay for just one week?",
		"Handled by Paddle",
	} {
		if !strings.Contains(anonymous, want) {
			t.Errorf("pricing page missing %q for anonymous visitor", want)
		}
	}
	if strings.Contains(anonymous, "free trial") {
		t.Error("the pricing page still promises a free trial")
	}

	pro := renderState(t, pages.Pricing, Page{UserEmail: "a@b.c", Verified: true, Pro: true, Billing: true})
	if strings.Contains(pro, `href="/billing/pay?plan=`) {
		t.Error("a Pro user is offered a second purchase on the pricing page")
	}
}

func TestNoDialogLivesInsideTheHiddenViewer(t *testing.T) {
	pages, err := NewPages()
	assert.NilError(t, err)

	body := renderState(t, pages.Comparison, Page{Form: stubComparison{Pair: "{}"}})

	start := strings.Index(body, `id="app"`)
	if start < 0 {
		t.Fatal("no viewer on the page")
	}
	open := strings.LastIndex(body[:start], "<div")

	depth, end := 0, -1
	for i := open; i < len(body); i++ {
		switch {
		case strings.HasPrefix(body[i:], "<div"):
			depth++
		case strings.HasPrefix(body[i:], "</div>"):
			depth--
			if depth == 0 {
				end = i
			}
		}
		if end >= 0 {
			break
		}
	}
	if end < 0 {
		t.Fatal("the viewer is never closed")
	}

	if inside := strings.Count(body[open:end], "<dialog"); inside != 0 {
		t.Errorf("%d dialogs sit inside #app: while the viewer is hidden, a modal inside it opens and stays invisible", inside)
	}
	if strings.Count(body, "<dialog") < 4 {
		t.Error("the dialogs are gone from the page altogether")
	}
}

func TestEveryLandingPageIsLinkedFromTheFooter(t *testing.T) {
	pages, err := NewPages()
	assert.NilError(t, err)

	body := renderState(t, pages.Terms, Page{})
	start := strings.Index(body, `<footer class="foot"`)
	end := strings.Index(body, "</footer>")
	if start < 0 || end < start {
		t.Fatal("no site footer on the page")
	}
	footer := body[start:end]

	for _, page := range landing.All() {
		if page.Slug == "/" {
			continue
		}
		if !strings.Contains(footer, `href="`+page.Slug+`"`) {
			t.Errorf("%s is not in the footer: a page reached only through the sitemap looks like an orphan to a crawler", page.Slug)
		}
	}

	if !strings.Contains(footer, `<a href="/">MPP viewer</a>`) {
		t.Error("no footer link says that the home page is an MPP viewer: the logo alone does not tell a crawler what is behind it")
	}
}

func TestTheProOfferLeadsEachVisitorToTheirNextStep(t *testing.T) {
	pages, err := NewPages()
	assert.NilError(t, err)

	tests := []struct {
		name    string
		page    Page
		want    []string
		without []string
	}{
		{"visitor", Page{Billing: true, PassOffered: true},
			[]string{`href="/billing/pay?plan=pass" target="_blank"`, "Get a 7-day pass", "create an account on the next step", "data-pro-tag", `id="export-report"`},
			[]string{`data-pro="1"`, "data-offer-form", "wish-xlsx-report"}},
		{"visitor before launch", Page{},
			[]string{`href="/signup" target="_blank"`, "Create a free account", "Pro is free during early access"},
			[]string{"/billing/pay"}},
		{"free account, pass on sale", Page{UserEmail: "a@b.c", Billing: true, PassOffered: true},
			[]string{`href="/billing/pay?plan=pass" target="_blank"`, "Get a 7-day pass", "A 7-day pass is $12", "data-pro-tag"},
			[]string{"create an account on the next step", "data-offer-form"}},
		{"free account, no pass", Page{UserEmail: "a@b.c", Verified: true, Billing: true},
			[]string{`href="/billing/pay?plan=monthly" target="_blank"`, "Choose a plan", "$149 a year"},
			[]string{"plan=pass", "data-offer-form"}},
		{"before launch", Page{UserEmail: "a@b.c", Verified: true},
			[]string{`action="/subscribe" method="POST" target="_blank" data-offer-form`, "Pro is free during early access"},
			[]string{"/billing/pay"}},
		{"pro", Page{UserEmail: "a@b.c", Verified: true, Pro: true, Billing: true},
			[]string{`data-pro="1"`},
			[]string{"data-pro-tag"}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tt.page.Form = stubComparison{Pair: "{}"}
			body := renderState(t, pages.Comparison, tt.page)
			for _, s := range tt.want {
				if !strings.Contains(body, s) {
					t.Errorf("missing %s", s)
				}
			}
			for _, s := range tt.without {
				if strings.Contains(body, s) {
					t.Errorf("shows %s, which this state must not see", s)
				}
			}
		})
	}
}

func TestTheReportIsMarkedProEverywhereButOnASamplePlan(t *testing.T) {
	pages, err := NewPages()
	assert.NilError(t, err)

	const tagged = `Excel report <span class="pro-tag" data-pro-tag>Pro</span>`

	e, ok := examples.ByName("office-fit-out")
	if !ok {
		t.Fatal("the office fit-out sample is gone")
	}
	sample := renderState(t, pages.Example, Page{Form: e, ExampleName: e.Name, Billing: true, PassOffered: true})
	if !strings.Contains(sample, `id="export-report"`) || strings.Contains(sample, tagged) {
		t.Error("on a sample plan the report should be there and free")
	}

	own := renderState(t, pages.Comparison, Page{Form: stubComparison{Pair: "{}"}, Billing: true, PassOffered: true})
	if !strings.Contains(own, tagged) {
		t.Error("the report on a visitor's own plan is not marked Pro")
	}
}

func TestTheReportLineStandsOnlyOverYourOwnPlanWithoutPro(t *testing.T) {
	pages, err := NewPages()
	assert.NilError(t, err)

	for _, tt := range []struct {
		name  string
		page  Page
		price string
	}{
		{"visitor with a file", Page{Billing: true, PassOffered: true}, "$12 for 7 days, no renewal"},
		{"free account, saved plan", Page{UserEmail: "a@b.c", ProjectID: "abc123", IsOwner: true, Access: "private", Billing: true, PassOffered: true}, "$12 for 7 days, no renewal"},
		{"no pass on sale", Page{Billing: true}, "$19 a month"},
		{"before launch", Page{}, "Free during early access"},
		{"Pro with a file", Page{UserEmail: "a@b.c", Pro: true, Billing: true, PassOffered: true}, ""},
		{"Pro, saved plan", Page{UserEmail: "a@b.c", ProjectID: "abc123", IsOwner: true, Access: "public", Pro: true, Billing: true, PassOffered: true}, ""},
		{"plan shared by someone else", Page{ProjectID: "abc123", Billing: true, PassOffered: true}, ""},
		{"example plan", Page{ExampleName: "office-fit-out", Billing: true, PassOffered: true}, ""},
	} {
		t.Run(tt.name, func(t *testing.T) {
			tt.page.Form = examples.All()
			body := renderState(t, pages.App, tt.page)
			_, rest, found := strings.Cut(body, `<section class="report-line is-hidden" id="report-line"`)
			if found != (tt.price != "") {
				t.Fatalf("report line present: %t", found)
			}
			if !found {
				return
			}
			line, _, _ := strings.Cut(rest, "</section>")
			for _, want := range []string{`<span class="report-line__price">` + tt.price + `</span>`, "data-line-title", "data-line-note", "data-line-open", "data-line-close"} {
				if strings.Count(line, want) != 1 {
					t.Errorf("the line must have one %s", want)
				}
			}
		})
	}
}

func TestSignInKeepsUploadedPlansOpen(t *testing.T) {
	pages, err := NewPages()
	assert.NilError(t, err)

	for _, tt := range []struct {
		name   string
		tmpl   *template.Template
		page   Page
		newTab bool
	}{
		{"upload", pages.App, Page{Form: examples.All()}, true},
		{"converter", pages.Convert, Page{Form: []stubProject{}}, true},
		{"shared plan", pages.App, Page{ProjectID: "abc123", Form: examples.All()}, false},
		{"example", pages.App, Page{ExampleName: "office-fit-out", Form: examples.All()}, false},
	} {
		t.Run(tt.name, func(t *testing.T) {
			body := renderState(t, tt.tmpl, tt.page)
			_, rest, found := strings.Cut(body, `bar__signin"`)
			link, _, closed := strings.Cut(rest, ">")
			if !found || !closed || !strings.Contains(link, `href="/signin"`) {
				t.Fatal("missing viewer sign-in link")
			}
			if strings.Contains(link, `target="_blank"`) != tt.newTab || (tt.newTab && !strings.Contains(link, `rel="noopener"`)) {
				t.Errorf("unexpected sign-in attributes: %s", link)
			}
		})
	}
}

func TestReportPreviewAndWorkbookSample(t *testing.T) {
	pages, err := NewPages()
	assert.NilError(t, err)

	for page, form := range map[*template.Template]any{
		pages.App:       examples.All(),
		pages.Convert:   []stubProject{},
		pages.Lookahead: stubForm{},
	} {
		body := renderState(t, page, Page{Form: form, Billing: true, PassOffered: true})
		for _, id := range []string{"report-count", "report-preview", "past-due"} {
			if strings.Count(body, `id="`+id+`"`) != 1 {
				t.Errorf("%s must include one %s", page.Name(), id)
			}
		}
		report := strings.Index(body, "/static/js/report.js?")
		if report < 0 || report >= strings.Index(body, "/static/js/app.js?") {
			t.Errorf("%s must load the report preview before the viewer", page.Name())
		}
	}

	for _, email := range []string{"", "viewer@example.com"} {
		body := renderState(t, pages.Convert, Page{Form: []stubProject{}, UserEmail: email})
		_, sample, found := strings.Cut(body, `id="convert-sample"`)
		content, actions, closed := strings.Cut(sample, "</div>")
		if !found || !closed || !strings.Contains(content, `<a>Download sample</a>`) {
			t.Fatal("missing sample download in the converter")
		}
		if strings.Contains(body, "/api/v1/examples/office-fit-out/report") {
			t.Error("the initial converter HTML exposes the sample URL before a workbook was sent")
		}
		if strings.Count(body, `id="convert-preview"`) != 1 || !strings.Contains(actions, `id="convert-preview"`) {
			t.Error("the report preview must remain available when the sample is hidden after sign-in")
		}
	}
}

func TestSafeNextAcceptsOnlyRelativePaths(t *testing.T) {
	valid := []string{"/", "/projects", "/billing/pay?plan=pass", "/billing/pay?plan=monthly"}
	for _, raw := range valid {
		if got := SafeNext(raw); got != raw {
			t.Errorf("SafeNext(%q) = %q, want %q", raw, got, raw)
		}
	}

	invalid := []string{"", "https://evil.com", "//evil.com", `/\evil.com`, `\evil`, "/foo\nbar", "billing/pay"}
	for _, raw := range invalid {
		if got := SafeNext(raw); got != "" {
			t.Errorf("SafeNext(%q) = %q, want empty", raw, got)
		}
	}
}
