package data

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func slugs(projects []Project) []string {
	out := make([]string, 0, len(projects))
	for _, p := range projects {
		out = append(out, p.Slug)
	}
	return out
}

func resetLiveData(t *testing.T) {
	t.Helper()
	t.Cleanup(func() {
		storeMu.Lock()
		defer storeMu.Unlock()
		liveProjects, liveCaseStudies, liveCertificates, liveOpenSource = nil, nil, nil, nil
		liveSource = SourceBundled
	})
}

func TestBundledFeaturedMatchesWebsiteOrder(t *testing.T) {
	want := []string{"miru", "hk-gold-vip", "e-vote", "jepangku", "culture-connect", "agrify"}
	if got := slugs(GetFeaturedProjects()); !slices.Equal(got, want) {
		t.Fatalf("featured = %v, want %v", got, want)
	}
}

func TestFeaturedProjectsFollowLiveData(t *testing.T) {
	resetLiveData(t)
	SetLiveData([]Project{{Slug: "new", Name: "New", Featured: true}, {Slug: "old", Name: "Old"}}, nil, nil)
	if got := slugs(GetFeaturedProjects()); !slices.Equal(got, []string{"new"}) {
		t.Fatalf("featured = %v, want [new]", got)
	}
}

func TestBundledListsCannotBeChangedByCallers(t *testing.T) {
	GetProjects()[0].Name = "changed"
	if GetProjects()[0].Name == "changed" {
		t.Error("GetProjects must return a copy")
	}
}

func TestProjectStatCountsProjects(t *testing.T) {
	resetLiveData(t)
	SetLiveData([]Project{{Slug: "a", Name: "A"}, {Slug: "b", Name: "B"}}, nil, nil)
	for _, s := range GetProfile().Stats {
		if s.Label == "Projects" {
			if s.Value != "2" {
				t.Errorf("project stat = %q, want 2", s.Value)
			}
			return
		}
	}
	t.Error("profile has no Projects stat")
}

func TestCertificateIssuerAndYear(t *testing.T) {
	got := mapAPICertificates([]apiCertificate{
		{Title: "AWS Certified AI Practitioner", Org: "aws", Description: "Passed on 28 November 2026. Valid until 28 November 2029."},
		{Title: "Best Capstone Project", Org: "coding-camp-best-capstone"},
		{Title: "Something new", Org: "New Issuer"},
	})
	if got[0].Issuer != "AWS" || got[0].Date != "2026" {
		t.Errorf("got %q %q, want AWS 2026", got[0].Issuer, got[0].Date)
	}
	if got[1].Issuer != "Coding Camp" || got[1].Date != "" {
		t.Errorf("got %q %q, want Coding Camp and no date", got[1].Issuer, got[1].Date)
	}
	if got[2].Issuer != "New Issuer" {
		t.Errorf("unknown issuer must pass through, got %q", got[2].Issuer)
	}
}

func TestBundledIssuersAreReadable(t *testing.T) {
	for _, c := range GetCertificates() {
		if c.Issuer == strings.ToLower(c.Issuer) {
			t.Errorf("certificate %q shows the raw issuer key %q", c.Name, c.Issuer)
		}
	}
}

func TestBundledOpenSourceMatchesWebsite(t *testing.T) {
	var got []string
	for _, p := range GetOpenSourceProjects() {
		got = append(got, p.Slug)
		if strings.Contains(p.Description, "SSH") {
			t.Errorf("%s still mentions the retired SSH server", p.Slug)
		}
	}
	want := []string{"wrapyourgit", "autumnnote-plus", "portofolio-terminal", "emoji-picker"}
	if !slices.Equal(got, want) {
		t.Fatalf("open source = %v, want %v", got, want)
	}
}

func TestStaticDataMatchesWebsite(t *testing.T) {
	for _, s := range GetSocials() {
		if s.Name == "LinkedIn" && s.URL != "https://www.linkedin.com/in/habibiahmada" {
			t.Errorf("LinkedIn = %q", s.URL)
		}
	}
	if got := strings.Join(GetWorkExperience()[0].Details, " "); !strings.Contains(got, "28 client projects") {
		t.Errorf("Webekspres entry is missing the client project count: %q", got)
	}
	for _, p := range GetPress() {
		if !strings.HasPrefix(p.URL, "https://") {
			t.Errorf("press %q has no URL", p.Title)
		}
	}
	known := map[string]bool{}
	for _, c := range GetSkillCategories() {
		for _, s := range c.Skills {
			known[s] = true
		}
	}
	for _, s := range GetSkills() {
		if !known[s.Name] {
			t.Errorf("skill %q is on the website but in no category", s.Name)
		}
	}
}

func snapshotServer(t *testing.T, certificates string) {
	t.Helper()
	bodies := map[string]string{
		terminalProjectsPath:       `[{"slug":"a","name":"A","year":"2026","description":"d","tags":["Go"],"featured":true}]`,
		caseStudiesPath:            `[{"slug":"a","hero":"h","sections":[{"label":"l","body":"b & c"}]}]`,
		"/api/public/certificates": certificates,
		openSourcePath:             `[{"slug":"o","name":"o","repo_url":"https://example.com"}]`,
	}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`{"success":true,"data":` + bodies[r.URL.Path] + `}`))
	}))
	t.Cleanup(srv.Close)
	t.Setenv("PORTFOLIO_API_URL", srv.URL)
}

func TestWriteSnapshot(t *testing.T) {
	snapshotServer(t, `[{"title":"C","org":"aws"}]`)
	dir := t.TempDir()
	if err := WriteSnapshot(dir); err != nil {
		t.Fatal(err)
	}
	for _, name := range snapshotFiles {
		if _, err := os.Stat(filepath.Join(dir, name)); err != nil {
			t.Errorf("missing %s: %v", name, err)
		}
	}
	raw, _ := os.ReadFile(filepath.Join(dir, caseStudiesFile))
	if !strings.Contains(string(raw), "b & c") {
		t.Errorf("text must stay readable in the snapshot, got %s", raw)
	}
}

func TestWriteSnapshotKeepsOldFilesWhenAListIsEmpty(t *testing.T) {
	snapshotServer(t, `[]`)
	dir := t.TempDir()
	if err := WriteSnapshot(dir); err == nil {
		t.Fatal("expected an error for an empty certificate list")
	}
	if entries, _ := os.ReadDir(dir); len(entries) != 0 {
		t.Errorf("nothing may be written after a failed fetch, got %d files", len(entries))
	}
}
