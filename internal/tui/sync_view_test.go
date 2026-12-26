package tui

import (
	"fmt"
	"strings"
	"testing"

	"github.com/charmbracelet/lipgloss"

	"github.com/habibiahmada/habibiahmada-terminal/internal/data"
)

func TestHomeShowsEveryFeaturedProject(t *testing.T) {
	m := newTestApp()
	if got := len(m.featuredProjects()); got != 6 {
		t.Fatalf("home shows %d featured projects, the website shows 6", got)
	}
}

func TestCertificateWithoutYearHasNoEmptyBrackets(t *testing.T) {
	m := newTestApp()
	m.certificates = []data.Certificate{
		{Name: "Pinned", Issuer: "Intel", Pinned: true},
		{Name: "Plain", Issuer: "AWS"},
		{Name: "Dated", Issuer: "AWS", Date: "2024"},
	}
	view := m.renderCertificatesContent()
	if strings.Contains(view, "[]") {
		t.Error("undated certificate renders empty brackets")
	}
	if strings.Contains(view, "Intel · ") {
		t.Error("undated pinned certificate renders a trailing separator")
	}
	if !strings.Contains(view, "[2024]") {
		t.Error("dated certificate lost its year")
	}
}

func TestSkillsCountIsReal(t *testing.T) {
	n := 0
	for _, c := range data.GetSkillCategories() {
		n += len(c.Skills)
	}
	if want := fmt.Sprintf("%d technologies", n); !strings.Contains(newTestApp().renderSkillsContent(), want) {
		t.Errorf("skills screen does not say %q", want)
	}
}

func TestHomeCardsUseShortNamesAndLineUp(t *testing.T) {
	a := data.Project{Name: "MIRU: integrated waste-bank system", Year: "2026", Tags: []string{"Next.js", "TypeScript", "Flutter", "Dart", "Python", "Django", "PostgreSQL"}}
	const inner = 34
	lines := buildCardLines(a, inner, false)
	card := applyCardBorder(strings.Join(lines, "\n"), inner, false)
	if strings.Contains(card, "waste-bank") {
		t.Error("home card must show the short name, like the website")
	}
	if got, want := lipgloss.Height(card), len(lines)+2; got != want {
		t.Errorf("card is %d rows high, want %d: its text was wrapped twice", got, want)
	}
	if got, want := lipgloss.Width(card), inner+4; got != want {
		t.Errorf("card is %d columns wide, want %d", got, want)
	}
}
