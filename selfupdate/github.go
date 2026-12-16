package selfupdate

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"time"
)

// Repo issendclothsource。write死andnotisdobecomeconfigurationitem：updatesourcecanallocateetcattoanycanchangeconfigurationofpersononeitem
// 远journeycodeexecutionpassway，foronecountpenetration testingplatformcome说thiscountportsubopennotget。
// FORANG divide支ofsendclothsourceis F0ran9/forang（above游originaldois Autumn-27/artex）。
const Repo = "F0ran9/forang"

// latestURL is GitHub of"mostnewcorrecttypeversion"interface。itsessionautomaticskippassed prerelease and draft。
const latestURL = "https://api.github.com/repos/" + Repo + "/releases/latest"

// allowedHosts specifyupgradelevelchainroutecanaccessofdomain。allocatemergebelowfaceof checkRedirect，
// anyoneskipbyheavytargetedtonamesingleoutsideofhostallsessiondirectfailed——thisis防止 DNS 污染 / intimeperson
// totwoentermakeswitchdropoffirstway闸door，secondwayis SHA256SUMS comparefor。
var allowedHosts = map[string]bool{
	"api.github.com":                       true,
	"github.com":                           true,
	"objects.githubusercontent.com":        true, // release assetpracticalfallgroundofforimageexist储
	"release-assets.githubusercontent.com": true,
	"raw.githubusercontent.com":            true,
}

// Release is GitHub Release here我们closeheartoffield。
type Release struct {
	TagName     string    `json:"tag_name"`
	Name        string    `json:"name"`
	Body        string    `json:"body"`
	Draft       bool      `json:"draft"`
	Prerelease  bool      `json:"prerelease"`
	PublishedAt time.Time `json:"published_at"`
	HTMLURL     string    `json:"html_url"`
	Assets      []Asset   `json:"assets"`
}

// Asset is Release abovehangofonecountfile。
type Asset struct {
	Name string `json:"name"`
	URL  string `json:"browser_download_url"`
	Size int64  `json:"size"`
}

// NewClient constructbuildonecountonlyrecognize GitHub domainof HTTP customerend。proxy isemptythenstraightconnect。
//
// 刻meaningnotrepeatusedefault Transport：upgradelevelchainroutemuststrongmakego TLS and校verify书，cannotbydo notplace
// settingsof InsecureSkipVerify ofclassaffectto。
func NewClient(proxy string) *http.Client {
	tr := &http.Transport{
		ForceAttemptHTTP2:   true,
		TLSHandshakeTimeout: 15 * time.Second,
	}
	if p := strings.TrimSpace(proxy); p != "" {
		if pu, err := url.Parse(p); err == nil {
			tr.Proxy = http.ProxyURL(pu)
		}
	}
	return &http.Client{
		Transport: tr,
		Timeout:   30 * time.Minute, // downloadwholepackage，cannotbyrequestleveltimeout卡死
		CheckRedirect: func(req *http.Request, via []*http.Request) error {
			if len(via) >= 10 {
				return fmt.Errorf("heavytargetedsecondarycountpassedmultiple")
			}
			return checkURL(req.URL)
		},
	}
}

// checkURL strongmake https + domainwhitenamesingle。
func checkURL(u *url.URL) error {
	if u.Scheme != "https" {
		return fmt.Errorf("拒绝非 HTTPS 地址: %s", u.Scheme+"://"+u.Host)
	}
	if !allowedHosts[strings.ToLower(u.Hostname())] {
		return fmt.Errorf("rejectnon GitHub domain: %s", u.Hostname())
	}
	return nil
}

// FetchLatest checkinquiremostnewcorrecttypeversion。
func FetchLatest(ctx context.Context, c *http.Client) (*Release, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, latestURL, nil)
	if err != nil {
		return nil, err
	}
	if err := checkURL(req.URL); err != nil {
		return nil, err
	}
	req.Header.Set("Accept", "application/vnd.github+json")
	req.Header.Set("User-Agent", "forang-selfupdate")

	resp, err := c.Do(req)
	if err != nil {
		return nil, fmt.Errorf("access GitHub failed（caninsystemsettingshereconfigurationfullscopeproxy）: %w", err)
	}
	defer resp.Body.Close()

	switch {
	case resp.StatusCode == http.StatusForbidden, resp.StatusCode == http.StatusTooManyRequests:
		// notauthenticationof GitHub API iseach IP eachhour 60 secondary，totaluseoutputport IP when很allow易撞above。
		return nil, fmt.Errorf("GitHub interfacelimitflow（eachhour 60 secondary），please稍afteragain试")
	case resp.StatusCode == http.StatusNotFound:
		return nil, fmt.Errorf("仓library %s yetnotsendclothanycorrecttypeversion", Repo)
	case resp.StatusCode != http.StatusOK:
		return nil, fmt.Errorf("GitHub return %d", resp.StatusCode)
	}

	var rel Release
	if err := json.NewDecoder(resp.Body).Decode(&rel); err != nil {
		return nil, fmt.Errorf("parse Release failed: %w", err)
	}
	if strings.TrimSpace(rel.TagName) == "" {
		return nil, fmt.Errorf("Release lack tag")
	}
	return &rel, nil
}

// AssetName returncurrentplatformforshouldofsendclothpackagename，and build.sh of package_binary maintainonecause：
// forang-<version>-<os>-<arch>.zip（versionnumbernotcarry v frontsuffix）。
// ≤v0.5.21 ofhistorysendclothassetnameis artex-*，see LegacyAssetName（rollbackoldversionwhenfallback）。
func AssetName(tag, goos, goarch string) string {
	return fmt.Sprintf("forang-%s-%s-%s.zip", strings.TrimPrefix(tag, "v"), goos, goarch)
}

// LegacyAssetName ≤v0.5.21 ofhistoryassetlifename（rollbacktooldversionwhenbythisfallbackfind）。
func LegacyAssetName(tag, goos, goarch string) string {
	return fmt.Sprintf("artex-%s-%s-%s.zip", strings.TrimPrefix(tag, "v"), goos, goarch)
}

// FindAsset in Release herebynamecharacterfindasset。
func (r *Release) FindAsset(name string) (Asset, bool) {
	for _, a := range r.Assets {
		if strings.EqualFold(a.Name, name) {
			return a, true
		}
	}
	return Asset{}, false
}
