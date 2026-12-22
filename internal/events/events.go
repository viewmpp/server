package events

import (
	"context"
	"errors"
	"log/slog"
	"sync"
	"time"
)

type Name string

const (
	UploadOK          Name = "upload_ok"
	UploadRejected    Name = "upload_rejected"
	UploadTooLarge    Name = "upload_too_large"
	UploadInterrupted Name = "upload_interrupted"

	ExportXLSX          Name = "export_xlsx"
	ExportLookahead     Name = "export_lookahead"
	ExportReport        Name = "export_report"
	ExportReportExample Name = "export_report_example"
	ReportSample        Name = "report_sample"
	ReportSampleOpen    Name = "report_sample_open"
	ReportSampleClick   Name = "report_sample_click"
	ReportCard          Name = "report_card"
	ReportLine          Name = "report_line"
	ConverterXLSX       Name = "export_xlsx:converter"
	ExportSaved         Name = "export_saved"
	ExportTooLarge      Name = "export_too_large"
	SaveTooLarge        Name = "save_too_large"
	SaveLimit           Name = "save_limit"

	ShareCreated      Name = "share_created"
	ShareOpen         Name = "share_open"
	ShareLimit        Name = "share_limit"
	SharePageFromLink Name = "share_page_from_link"
	SharedOpenOwn     Name = "shared_open_own"
	FeedbackSent      Name = "feedback_sent"

	ExampleOpen Name = "example_open"

	CompareRun       Name = "compare_run"
	CompareExport    Name = "compare_export"
	CompareLocked    Name = "compare_export_locked"
	CompareOpen      Name = "compare_open"
	CompareFrom      Name = "compare_from"
	CompareExample   Name = "compare_example"
	UploadForCompare Name = "upload_for_compare"

	VersionUploaded    Name = "version_uploaded"
	VersionChangesOpen Name = "version_changes_open"
	UploadForVersion   Name = "upload_for_version"

	LookaheadOn Name = "lookahead_on"

	PassPurchased     Name = "pass_purchased"
	LivePassPurchased Name = "live:pass_purchased"
	PassBuyers        Name = "live:pass_buyers"
	PassRecipients    Name = "live:pass_report_recipients"

	PaywallShown  Name = "paywall_shown"
	PaywallClick  Name = "paywall_click"
	TrialReminder Name = "trial_reminder_sent"

	WishPDF        Name = "wish_pdf"
	WishXLSXReport Name = "wish_xlsx_report"
	ExportAsked    Name = "export_asked"
	ExportPurpose  Name = "export_purpose"

	Visitors             Name = "visitors"
	VisitorsUpload       Name = "visitors_upload"
	VisitorsExport       Name = "visitors_export"
	VisitorsReportLine   Name = "visitors_report_line"
	VisitorsReportOffer  Name = "visitors_report_offer"
	VisitorsReportClick  Name = "visitors_report_click"
	VisitorsReportSample Name = "visitors_report_sample"
	VisitorsReportLive   Name = "visitors_report_live"
)

const OtherPage = "other"

func External(name Name) Name {
	return "external:" + name
}

func UploadFrom(page string) Name {
	return Name("upload_from:" + page)
}

func UploadFormat(format string) Name {
	return Name("upload_format:" + format)
}

func CheckoutStart(plan string) Name {
	return Name("checkout_start:" + plan)
}

func Ref(source string) Name {
	return Name("ref:" + source)
}

func VisitorsUploadFrom(source string) Name {
	return VisitorsUpload + Name(":"+source)
}

func ExportPDF(paper string) Name {
	return Name("export_pdf:" + paper)
}

func Billing(event string) Name {
	return Name("billing:" + event)
}

var (
	perViewer    = []Name{WishPDF, WishXLSXReport, CompareOpen, CompareLocked, VersionChangesOpen}
	viewers      = []string{"owner", "shared", "file", "example"}
	purposes     = []string{"share", "import", "analyze", "print", "other"}
	compareFroms = []string{"file", "project", "page"}
	lookaheads   = []string{"2", "3", "6"}
)

var paidFeatures = []string{"pdf_large", "lookahead", "compare", "report"}

var fromViewer = allowedFromViewer()

func allowedFromViewer() map[string]Name {
	allowed := map[string]Name{
		string(ReportCard):        ReportCard,
		string(ReportLine):        ReportLine,
		string(ReportSampleOpen):  ReportSampleOpen,
		string(ReportSampleClick): ReportSampleClick,
		string(ExportAsked):       ExportAsked,
		string(SharedOpenOwn):     SharedOpenOwn,
	}

	for _, event := range perViewer {
		for _, viewer := range viewers {
			name := event + Name(":"+viewer)
			allowed[string(name)] = name
		}
	}

	for _, purpose := range purposes {
		name := ExportPurpose + Name(":"+purpose)
		allowed[string(name)] = name
	}

	for _, from := range compareFroms {
		name := CompareFrom + Name(":"+from)
		allowed[string(name)] = name
	}

	for _, weeks := range lookaheads {
		name := LookaheadOn + Name(":"+weeks)
		allowed[string(name)] = name
	}

	for _, feature := range paidFeatures {
		for _, event := range []Name{PaywallShown, PaywallClick} {
			name := event + Name(":"+feature)
			allowed[string(name)] = name
		}
	}

	return allowed
}

func FromViewer(raw string) (Name, bool) {
	name, ok := fromViewer[raw]
	return name, ok
}

const (
	FlushInterval = time.Minute
	flushTimeout  = 5 * time.Second
)

type store interface {
	Add(ctx context.Context, day string, name Name, total int64) error
}

type key struct {
	day  string
	name Name
}

type Recorder struct {
	mu      sync.Mutex
	pending map[key]int64
	store   store
	now     func() time.Time
	logger  *slog.Logger
}

func NewRecorder(store store, logger *slog.Logger) *Recorder {
	return &Recorder{
		pending: make(map[key]int64),
		store:   store,
		now:     time.Now,
		logger:  logger,
	}
}

func (r *Recorder) Count(name Name) {
	k := key{day: r.now().UTC().Format(time.DateOnly), name: name}

	r.mu.Lock()
	r.pending[k]++
	r.mu.Unlock()
}

func (r *Recorder) Flush(ctx context.Context) error {
	r.mu.Lock()
	batch := r.pending
	r.pending = make(map[key]int64)
	r.mu.Unlock()

	failed := make(map[key]int64)
	var errs []error

	for k, total := range batch {
		if err := r.store.Add(ctx, k.day, k.name, total); err != nil {
			failed[k] = total
			errs = append(errs, err)
		}
	}

	if len(failed) == 0 {
		return nil
	}

	r.mu.Lock()
	for k, total := range failed {
		r.pending[k] += total
	}
	r.mu.Unlock()

	return errors.Join(errs...)
}

func (r *Recorder) Start(stop <-chan struct{}) {
	go func() {
		ticker := time.NewTicker(FlushInterval)
		defer ticker.Stop()

		for {
			select {
			case <-stop:
				return
			case <-ticker.C:
				r.flushLogged("event counts kept in memory, will retry")
			}
		}
	}()
}

func (r *Recorder) Close() {
	r.flushLogged("event counts lost on shutdown")
}

func (r *Recorder) flushLogged(message string) {
	ctx, cancel := context.WithTimeout(context.Background(), flushTimeout)
	defer cancel()

	if err := r.Flush(ctx); err != nil {
		r.logger.Warn(message, "err", err)
	}
}
