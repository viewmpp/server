package htmlutil

import (
	"fmt"
	"html/template"
	"server/internal/landing"
	"server/ui"
)

type Templates struct {
	*Pages
	*Emails
}

type Pages struct {
	App            *template.Template
	Signin         *template.Template
	Signup         *template.Template
	Verify         *template.Template
	Projects       *template.Template
	Unlock         *template.Template
	Examples       *template.Template
	Example        *template.Template
	Convert        *template.Template
	PDF            *template.Template
	Forgot         *template.Template
	Reset          *template.Template
	Cookies        *template.Template
	Privacy        *template.Template
	Terms          *template.Template
	WithoutProject *template.Template
	Account        *template.Template
	Pricing        *template.Template
	Share          *template.Template
	Mac            *template.Template
	XER            *template.Template
	XML            *template.Template
	Comparison     *template.Template
	Lookahead      *template.Template
	Refunds        *template.Template
	Pay            *template.Template
}

type Emails struct {
	Verification  *template.Template
	AccountExists *template.Template
	PasswordReset *template.Template
	TrialEnding   *template.Template
}

type Errors struct {
	ServerError *template.Template
	BadRequest  *template.Template
	NotFound    *template.Template
}

func NewTemplates() (*Templates, error) {
	pages, err := NewPages()
	if err != nil {
		return nil, err
	}

	emails, err := NewEmails()
	if err != nil {
		return nil, err
	}

	return &Templates{
		Pages:  pages,
		Emails: emails,
	}, nil
}

func NewPages() (*Pages, error) {
	app, err := parsePage("app.tmpl")
	if err != nil {
		return nil, err
	}

	signup, err := parsePage("signup.tmpl")
	if err != nil {
		return nil, err
	}

	signin, err := parsePage("signin.tmpl")
	if err != nil {
		return nil, err
	}

	verify, err := parsePage("verify.tmpl")
	if err != nil {
		return nil, err
	}

	projects, err := parsePage("projects.tmpl")
	if err != nil {
		return nil, err
	}

	unlock, err := parsePage("unlock.tmpl")
	if err != nil {
		return nil, err
	}

	examples, err := parsePage("examples.tmpl")
	if err != nil {
		return nil, err
	}

	example, err := parsePage("example.tmpl")
	if err != nil {
		return nil, err
	}

	convert, err := parsePage("convert.tmpl")
	if err != nil {
		return nil, err
	}

	pdf, err := parsePage("mpp-to-pdf.tmpl")
	if err != nil {
		return nil, err
	}

	forgot, err := parsePage("forgot.tmpl")
	if err != nil {
		return nil, err
	}

	reset, err := parsePage("reset.tmpl")
	if err != nil {
		return nil, err
	}

	cookies, err := parsePage("cookies.tmpl")
	if err != nil {
		return nil, err
	}

	privacy, err := parsePage("privacy.tmpl")
	if err != nil {
		return nil, err
	}

	terms, err := parsePage("terms.tmpl")
	if err != nil {
		return nil, err
	}

	withoutProject, err := parsePage("without-project.tmpl")
	if err != nil {
		return nil, err
	}

	mac, err := parsePage("mac.tmpl")
	if err != nil {
		return nil, err
	}

	xer, err := parsePage("xer.tmpl")
	if err != nil {
		return nil, err
	}

	xml, err := parsePage("xml.tmpl")
	if err != nil {
		return nil, err
	}

	comparison, err := parsePage("schedule-comparison.tmpl")
	if err != nil {
		return nil, err
	}

	lookahead, err := parsePage("lookahead.tmpl")
	if err != nil {
		return nil, err
	}

	refunds, err := parsePage("refunds.tmpl")
	if err != nil {
		return nil, err
	}

	pay, err := parsePage("pay.tmpl")
	if err != nil {
		return nil, err
	}

	account, err := parsePage("account.tmpl")
	if err != nil {
		return nil, err
	}

	pricing, err := parsePage("pricing.tmpl")
	if err != nil {
		return nil, err
	}

	share, err := parsePage("share.tmpl")
	if err != nil {
		return nil, err
	}

	return &Pages{
		App:            app,
		Signin:         signin,
		Signup:         signup,
		Verify:         verify,
		Projects:       projects,
		Unlock:         unlock,
		Examples:       examples,
		Example:        example,
		Convert:        convert,
		PDF:            pdf,
		Forgot:         forgot,
		Reset:          reset,
		Cookies:        cookies,
		Privacy:        privacy,
		Terms:          terms,
		WithoutProject: withoutProject,
		Mac:            mac,
		XER:            xer,
		XML:            xml,
		Comparison:     comparison,
		Lookahead:      lookahead,
		Refunds:        refunds,
		Pay:            pay,
		Account:        account,
		Pricing:        pricing,
		Share:          share,
	}, nil
}

func NewEmails() (*Emails, error) {
	verification, err := parseEmail("email_verification.tmpl")
	if err != nil {
		return nil, err
	}

	accExists, err := parseEmail("email_account_exists.tmpl")
	if err != nil {
		return nil, err
	}

	passwordReset, err := parseEmail("email_password_reset.tmpl")
	if err != nil {
		return nil, err
	}

	trialEnding, err := parseEmail("email_trial_ending.tmpl")
	if err != nil {
		return nil, err
	}

	return &Emails{
		Verification:  verification,
		AccountExists: accExists,
		PasswordReset: passwordReset,
		TrialEnding:   trialEnding,
	}, nil
}

var funcs = template.FuncMap{
	"footerLinks": landing.Footer,
	"percent":     percent,
	"quotaState":  quotaState,
}

func percent(used, limit int) int {
	if limit <= 0 || used <= 0 {
		return 0
	}
	if used >= limit {
		return 100
	}
	return used * 100 / limit
}

func quotaState(used, limit int) string {
	switch {
	case limit <= 0:
		return ""
	case used >= limit:
		return "is-full"
	case used*100/limit >= 75:
		return "is-warning"
	default:
		return ""
	}
}

func parsePage(name string) (*template.Template, error) {
	return template.New(name).Funcs(funcs).ParseFS(ui.Files,
		"templates/base.tmpl",
		"templates/partials/viewer.tmpl",
		"templates/partials/billing.tmpl",
		"templates/partials/footer.tmpl",
		"templates/partials/crumbs.tmpl",
		"templates/partials/auth.tmpl",
		fmt.Sprintf("templates/pages/%s", name))
}

func parseEmail(name string) (*template.Template, error) {
	return template.ParseFS(ui.Files, fmt.Sprintf("templates/emails/%s", name))
}
