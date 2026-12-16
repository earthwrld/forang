package notify

// Snapshot is notification_events.snapshot thisone JSONB columnof契约。writewayis db layerof
// vulnerabilityfalllibrarytransaction，readwayis server layerofdeliveryengineandpassedfiltermatch。defineputinthispackageisbecauseisitis
// 「passknowfield」ofpayload：db only负责sequencecolumntransform，notunderstandfieldcontainmeaning。
//
// iswhat冗remainingexistvulnerabilityfieldandnotinrenderwhenbackcheck：vulnerability事aftersessionbychangename、changeleveldo not、changestatus，
// andpushcontentshouldwhenreverse映**事sendwhenwhen**ofconclusion——backchecksessiongetto「事afterbychangebecome low」of
// dangermislead。otheroutside fan-out andrenderthereforenotmust JOIN findings/tasks/assets three张table。
type Snapshot struct {
	// eventtype：finding_created / finding_status_changed
	Kind      string  `json:"kind"`
	FindingID int64   `json:"finding_id"`
	TaskID    int64   `json:"task_id"`
	VulnClass string  `json:"vulnclass"`
	Name      string  `json:"name"`
	Severity  string  `json:"severity"`
	Summary   string  `json:"summary"`
	AssetIDs  []int64 `json:"asset_ids"`
	// only kind=finding_status_changed whennonempty。
	FromStatus string `json:"from_status,omitempty"`
	ToStatus   string `json:"to_status,omitempty"`
}

// Item isoneitemwaitpushofvulnerability，supplychannelrender。
type Item struct {
	FindingID int64
	Name      string
	VulnClass string
	Severity  string
	Summary   string
	// Assets isparseafterofassetshowname（such asdomain/IP）。by server layerfill——
	// thispackagenot碰database，getnottonamecharacter。
	Assets []string
	// DetailURL isvulnerabilitydetailsbackchain；isemptytableshownotallocate public_base_url，renderwhenomit。
	DetailURL string
	// statuschangeevent专use；twoitemequalnonemptywhenrenderbecome「pending → alreadyfixed」。
	FromStatus string
	ToStatus   string
	// Kind eventtype（approval_pending etc）；emptytableshow finding classevent，
	// renderbyvulnerabilityprocess（compatiblehistory）。
	Kind string
}

// IsStatusChange reportthisentryiselseisstatuschangeevent。
func (i Item) IsStatusChange() bool { return i.FromStatus != "" || i.ToStatus != "" }

// Title returnentryofshowtitle：excellentfirstmanuallifenameof name，backexitvulnerabilitytype vulnclass，
// twooneallemptywhenuseonecountoccupybit符——absolutelynotoutputemptytitle。
func (i Item) Title() string {
	if i.Kind == EventApprovalPending {
		return "⏸ operationwaitapproval"
	}
	if i.Name != "" {
		return i.Name
	}
	if i.VulnClass != "" {
		return i.VulnClass
	}
	return "(notlifenamevulnerability)"
}

// Message isonesecondarychannelsendofcompletecontent。
type Message struct {
	// singleitempushwhenlengthis 1；summarypush（digest）whenisonewholebatch。
	// emptysliceisnonwayof，callway须保proof至少oneitem。
	Items []Item
	// Batch=true whenbysummarymessagerender（switchtitle、carryabovewhentime窗anditemcount）。
	Batch bool
	// WindowMinutes issummarycycle（minute），only Batch=true whenuseattext案「near N minute」。
	// 刻meaningbyconfigurationexplicitpassenterandnotisrenderwhencalculate time.Since：rendermaintainconfirmability，just好test。
	WindowMinutes int
	// HomeURL isplatformfaceboardaddress（fullscope public_base_url）；emptythennotcarryfaceboardenterport。
	HomeURL string
}
