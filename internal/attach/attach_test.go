package attach

import "testing"

func TestTheExtensionReplacesTheOriginalOne(t *testing.T) {
	cases := []struct{ in, ext, want string }{
		{"plan.mpp", ".pdf", `attachment; filename="plan.pdf"; filename*=UTF-8''plan.pdf`},
		{"plan.mpp", ".xlsx", `attachment; filename="plan.xlsx"; filename*=UTF-8''plan.xlsx`},
		{"виадук.xer", ".pdf", `attachment; filename="______.pdf"; filename*=UTF-8''%D0%B2%D0%B8%D0%B0%D0%B4%D1%83%D0%BA.pdf`},
		{"", ".pdf", `attachment; filename="project.pdf"; filename*=UTF-8''project.pdf`},
	}

	for _, c := range cases {
		if got := Disposition(c.in, c.ext); got != c.want {
			t.Errorf("Disposition(%q, %q)\n got  %s\n want %s", c.in, c.ext, got, c.want)
		}
	}
}
