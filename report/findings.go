package report

import (
	"bytes"
	"encoding/csv"
	"fmt"
	"path"
	"regexp"
	"sort"
	"strings"
	"time"

	"github.com/Autumn-27/artex/db"
)

// discoverypage「export」useofrender:toonebatch findings tablerowrenderbecomesummary Markdown、singleitem Markdown、
// or CSV。JSON by server layerdirectuse DTO sequencecolumntransform,notinthisplace。

// sortFindingsForExport bystrictheavyetclevellowersequence、againbywhentime倒sequencearrange,andsummaryreportofdividegrouponecause。
func sortFindingsForExport(fs []*db.DBFinding) {
	sort.SliceStable(fs, func(i, j int) bool {
		ri, rj := sevRank[fs[i].Severity], sevRank[fs[j].Severity]
		if ri != rj {
			return ri < rj // sevRank 越small越strictheavy
		}
		return fs[i].CreatedAt.After(fs[j].CreatedAt)
	})
}

// findingTitle getvulnerabilitycanreadtitle:name → category → 「notcategory」。
func findingTitle(f *db.DBFinding) string {
	return nz(f.Name, nz(f.VulnClass, "notcategory"))
}

// FindingsMarkdown toonebatch findings wholemergebecomeoneportionsummaryreport(summary + bystrictheavyetcleveldividegroup,
// eachcontaincategory/status/placebelongtask/evidence/detailedreport)。
func FindingsMarkdown(fs []*db.DBFinding, generatedAt time.Time) string {
	items := append([]*db.DBFinding(nil), fs...)
	sortFindingsForExport(items)

	var b strings.Builder
	b.WriteString("# vulnerabilitydiscoverysummaryreport\n\n")
	fmt.Fprintf(&b, "- **generatewhentime**：%s\n", generatedAt.Format("2006-01-02 15:04:05"))
	fmt.Fprintf(&b, "- **discoverytotalcount**：%d count\n\n", len(items))

	// summary:eachstrictheavyetclevelcountcount。
	counts := map[string]int{}
	for _, f := range items {
		counts[f.Severity]++
	}
	b.WriteString("## summary\n\n")
	b.WriteString("| strictheavyetclevel | countvolume |\n| --- | --- |\n")
	for _, s := range []struct{ key, label string }{
		{"critical", "strictheavy"}, {"high", "highdanger"}, {"medium", "indanger"}, {"low", "lowdanger"},
	} {
		fmt.Fprintf(&b, "| %s | %d |\n", s.label, counts[s.key])
	}
	b.WriteString("\n")

	if len(items) == 0 {
		b.WriteString("_nomatchofvulnerability。_\n")
		return b.String()
	}

	b.WriteString("## vulnerabilitydetails\n\n")
	for i, f := range items {
		fmt.Fprintf(&b, "### %d. [%s] %s\n\n", i+1, strings.ToUpper(nz(f.Severity, "info")), findingTitle(f))
		if f.VulnClass != "" {
			fmt.Fprintf(&b, "- **category**：%s\n", f.VulnClass)
		}
		fmt.Fprintf(&b, "- **status**：%s\n", nz(f.Status, "pending"))
		if desc := strings.TrimSpace(f.TaskDescription); desc != "" {
			fmt.Fprintf(&b, "- **placebelongtask**：%s\n", desc)
		}
		fmt.Fprintf(&b, "- **discoverywhentime**：%s\n\n", f.CreatedAt.Format("2006-01-02 15:04:05"))
		if s := strings.TrimSpace(f.Summary); s != "" {
			fmt.Fprintf(&b, "%s\n\n", s)
		}
		if e := strings.TrimSpace(f.Evidence); e != "" {
			fmt.Fprintf(&b, "**evidence：**\n\n```\n%s\n```\n\n", e)
		}
		if rep := strings.TrimSpace(f.Report); rep != "" {
			b.WriteString("**detailedreport：**\n\n")
			b.WriteString(rep)
			b.WriteString("\n\n")
		}
		b.WriteString(findingTrafficMarkdown(f, false))
		b.WriteString("---\n\n")
	}
	return b.String()
}

// SingleFindingMarkdown rendersingleitemvulnerabilityisoneportionstandalone Markdown(useat「onevulnerabilityonefile」hitpackage)。
func SingleFindingMarkdown(f *db.DBFinding, generatedAt time.Time) string {
	var b strings.Builder
	fmt.Fprintf(&b, "# [%s] %s\n\n", strings.ToUpper(nz(f.Severity, "info")), findingTitle(f))
	if f.VulnClass != "" {
		fmt.Fprintf(&b, "- **category**：%s\n", f.VulnClass)
	}
	fmt.Fprintf(&b, "- **strictheavyetclevel**：%s\n", nz(f.Severity, "info"))
	fmt.Fprintf(&b, "- **status**：%s\n", nz(f.Status, "pending"))
	if desc := strings.TrimSpace(f.TaskDescription); desc != "" {
		fmt.Fprintf(&b, "- **placebelongtask**：%s\n", desc)
	}
	fmt.Fprintf(&b, "- **discoverywhentime**：%s\n", f.CreatedAt.Format("2006-01-02 15:04:05"))
	fmt.Fprintf(&b, "- **generatewhentime**：%s\n\n", generatedAt.Format("2006-01-02 15:04:05"))
	if s := strings.TrimSpace(f.Summary); s != "" {
		fmt.Fprintf(&b, "## 概述\n\n%s\n\n", s)
	}
	if e := strings.TrimSpace(f.Evidence); e != "" {
		fmt.Fprintf(&b, "## evidence\n\n```\n%s\n```\n\n", e)
	}
	if rep := strings.TrimSpace(f.Report); rep != "" {
		b.WriteString("## detailedreport\n\n")
		b.WriteString(rep)
		b.WriteString("\n")
	}
	b.WriteString(findingTrafficMarkdown(f, true))
	return b.String()
}

var unsafeFilenameChars = regexp.MustCompile(`[^\p{Han}\p{L}\p{N}._-]+`)

// FindingFilename is「onevulnerabilityonefile」generatesafefullof .md filename,shapesuch as
// `critical_SQLinjection_#123.md`。removepathdivide隔符andcontrolcharacter,avoid zip insidenonwaypath。
func FindingFilename(f *db.DBFinding) string {
	sev := nz(f.Severity, "info")
	title := findingTitle(f)
	name := fmt.Sprintf("%s_%s_#%d", sev, title, f.ID)
	name = unsafeFilenameChars.ReplaceAllString(name, "_")
	name = strings.Trim(name, "._")
	if name == "" {
		name = fmt.Sprintf("finding_%d", f.ID)
	}
	// defenseability:again剥onelayerpath,杜absolutely zip slip。
	name = path.Base(name)
	if len(name) > 120 {
		name = name[:120]
	}
	return name + ".md"
}

// FindingsCSV toonebatch findings renderbecome CSV(carry UTF-8 BOM,便at Excel correctconfirmidentifyintext)。
// notcontainbigsegment report/evidence fulltext,onlyputsummaryclassfield;needneedfulltextuse Markdown/JSON export。
func FindingsCSV(fs []*db.DBFinding) []byte {
	items := append([]*db.DBFinding(nil), fs...)
	sortFindingsForExport(items)

	var buf bytes.Buffer
	buf.WriteString("\xEF\xBB\xBF") // UTF-8 BOM
	w := csv.NewWriter(&buf)
	_ = w.Write([]string{"ID", "name", "category", "strictheavyetclevel", "status", "placebelongtask", "discoverywhentime", "概述", "trafficevidencecountvolume", "trafficevidenceID"})
	for _, f := range items {
		_ = w.Write([]string{
			fmt.Sprintf("%d", f.ID),
			findingTitle(f),
			f.VulnClass,
			nz(f.Severity, "info"),
			nz(f.Status, "pending"),
			f.TaskDescription,
			f.CreatedAt.Format("2006-01-02 15:04:05"),
			strings.TrimSpace(f.Summary),
			fmt.Sprint(len(f.TrafficBindings)), findingTrafficIDs(f),
		})
	}
	w.Flush()
	return buf.Bytes()
}

func findingTrafficIDs(f *db.DBFinding) string {
	ids := make([]string, 0, len(f.TrafficBindings))
	for _, b := range f.TrafficBindings {
		ids = append(ids, fmt.Sprint(b.ID))
	}
	return strings.Join(ids, ",")
}

func findingTrafficMarkdown(f *db.DBFinding, attachments bool) string {
	stale := f.Report != "" && f.EvidenceVersion != f.ReportEvidenceVersion
	if len(f.TrafficBindings) == 0 && !stale {
		return ""
	}
	var out strings.Builder
	out.WriteString("\n## relationshiptrafficevidence\n\n")
	fmt.Fprintf(&out, "evidenceversion：%d；bindcountvolume：%d。\n\n", f.EvidenceVersion, len(f.TrafficBindings))
	if stale {
		out.WriteString("evidencealreadychange，detailedreportwaitupdate。\n\n")
	}
	for i, b := range f.TrafficBindings {
		fmt.Fprintf(&out, "%d. **evidence #%d · %s** — `%s %s`，statuscode %d\n", i+1, b.ID, b.Role, b.Snapshot.Method, strings.ReplaceAll(b.Snapshot.URL, "`", "%60"), b.Snapshot.Status)
		if b.Note != "" {
			fmt.Fprintf(&out, "   %s\n", strings.ReplaceAll(b.Note, "\n", "\n   "))
		}
		if attachments {
			fmt.Fprintf(&out, "   [requestreporttext](evidence/%d/%d/request.http) · [responsereporttext](evidence/%d/%d/response.http)\n", f.ID, b.ID, f.ID, b.ID)
		}
	}
	out.WriteString("\n")
	return out.String()
}
