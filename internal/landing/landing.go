package landing

type Page struct {
	Slug        string
	Label       string
	Group       Group
	Tool        bool
	Description string
}

type Group string

const (
	GroupConvert Group = "convert"
	GroupView    Group = "view"
	GroupFormat  Group = "format"
	GroupTools   Group = "tools"
	GroupProduct Group = "product"
	GroupLegal   Group = "legal"
)

var groupOrder = []Group{GroupConvert, GroupView, GroupTools, GroupFormat, GroupProduct}

var pages = []Page{
	{
		Slug:        "/",
		Label:       "Home",
		Tool:        true,
		Description: "Open an .mpp or Project .xml file in your browser and read the Gantt chart at once - tasks, dates, dependencies, critical path. No install, no signup.",
	},
	{
		Slug:        "/examples",
		Label:       "Examples",
		Group:       GroupProduct,
		Description: "Open a sample MS Project plan in your browser - Gantt chart, task table and dependencies, with no file of your own and no signup.",
	},
	{
		Slug:        "/mpp-to-excel",
		Group:       GroupConvert,
		Label:       "MPP to Excel",
		Tool:        true,
		Description: "Convert a Microsoft Project .mpp file to an Excel .xlsx in your browser: tasks, dates, durations, resources and predecessors. Free, no signup.",
	},
	{
		Slug:        "/mpp-to-pdf",
		Group:       GroupConvert,
		Label:       "MPP to PDF",
		Tool:        true,
		Description: "Convert a Microsoft Project .mpp file to a PDF Gantt chart in your browser: task table and bars on landscape A4, A3, Letter or Tabloid. Free, no signup.",
	},
	{
		Slug:        "/pricing",
		Group:       GroupProduct,
		Label:       "Pricing",
		Description: "What the free tier gives you and what Pro adds: unlimited saved plans and share links, password-protected links, 50 MB uploads. Reading stays free.",
	},
	{
		Slug:        "/share-a-project-plan",
		Group:       GroupProduct,
		Label:       "Share a plan",
		Description: "Your team has no Microsoft Project licences and a PDF freezes the schedule. Send a link instead - the plan stays readable, foldable and searchable.",
	},
	{
		Slug:        "/open-mpp-file-without-ms-project",
		Group:       GroupView,
		Label:       "Open .mpp without MS Project",
		Tool:        true,
		Description: "Sent an .mpp file and have no Microsoft Project? What is inside that file, why a text editor cannot show it, and how to read it in your browser.",
	},
	{
		Slug:        "/open-mpp-file-on-mac",
		Group:       GroupView,
		Label:       "Open .mpp on a Mac",
		Tool:        true,
		Description: "Microsoft Project has no macOS version at all. What that leaves you with, what a virtual machine really costs, and how to read .mpp on a Mac instead.",
	},
	{
		Slug:        "/open-xer-file-without-primavera",
		Group:       GroupView,
		Label:       "Open .xer without P6",
		Tool:        true,
		Description: "Sent a Primavera P6 schedule as an .xer file and have no P6? What is inside it, why a text editor cannot help, and how to read it in your browser.",
	},
	{
		Slug:        "/open-microsoft-project-xml",
		Group:       GroupView,
		Label:       "Open Project .xml",
		Tool:        true,
		Description: "A Project .xml holds the whole schedule as text - and still cannot be read in a text editor. What is inside it, and how to see the chart in your browser.",
	},
	{
		Slug:        "/schedule-comparison",
		Group:       GroupTools,
		Label:       "Schedule comparison",
		Tool:        true,
		Description: "Compare two versions of an MS Project .mpp or Primavera .xer schedule in your browser: what moved, what was added or removed, which links and critical tasks changed.",
	},
	{
		Slug:        "/lookahead-schedule",
		Group:       GroupTools,
		Label:       "Lookahead schedule",
		Tool:        true,
		Description: "Turn an MS Project or Primavera P6 schedule into a 2, 3 or 6-week lookahead in your browser, counted from the file's data date and exported to Excel by resource.",
	},
	{
		Slug:        "/cookies",
		Label:       "Cookies",
		Group:       GroupLegal,
		Description: "How View MPP uses cookies and local storage for sign-in, form security and preferences, how long they last, and how to clear them.",
	},
	{
		Slug:        "/privacy",
		Label:       "Privacy",
		Group:       GroupLegal,
		Description: "What View MPP stores, what it does not, and how long anything is kept. Uploaded files are never written to disk.",
	},
	{
		Slug:        "/terms",
		Label:       "Terms",
		Group:       GroupLegal,
		Description: "The terms for using View MPP: what the service does, what you may upload, how sharing works and what the limits are.",
	},
	{
		Slug:        "/refunds",
		Label:       "Refunds",
		Group:       GroupLegal,
		Description: "How to cancel a View MPP Pro subscription and get a refund: a full refund within 14 days of the first payment, handled by Paddle, our reseller.",
	},
}

func All() []Page {
	return pages
}

func Footer() []Page {
	out := make([]Page, 0, len(pages))

	for _, group := range groupOrder {
		for _, p := range pages {
			if p.Group == group && p.Label != "" {
				out = append(out, p)
			}
		}
	}

	return out
}

func BySlug(slug string) Page {
	for _, p := range pages {
		if p.Slug == slug {
			return p
		}
	}
	return Page{}
}
