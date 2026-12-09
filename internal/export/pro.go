package export

import "net/url"

const (
	FeatureLargePaper = "pdf_large"
	FeatureLookahead  = "lookahead"
	FeatureCompare    = "compare"
	FeatureReport     = "report"
)

const (
	MsgLargePaperIsPro = "A3 and Tabloid are part of Pro"
	MsgLookaheadIsPro  = "the lookahead export is part of Pro"
	MsgReportIsPro     = "the Excel report is part of Pro"
)

func WantsLookahead(query url.Values) bool {
	return query.Has("lookahead_from") || query.Has("lookahead_weeks")
}
