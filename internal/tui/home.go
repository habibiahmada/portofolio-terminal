package tui

import (
	"strings"

	"github.com/charmbracelet/lipgloss"

	"github.com/habibiahmada/habibiahmada-terminal/internal/components"
	"github.com/habibiahmada/habibiahmada-terminal/internal/data"
	"github.com/habibiahmada/habibiahmada-terminal/internal/styles"
)

// renderHomeContent — Home = concise welcome hero, clean featured project cards,
// trusted-by partners strip, and quick keyboard hints.
func (m *App) renderHomeContent() string {
	w := m.contentWidth()
	parts := []string{
		m.renderHomeHero(w),
		m.renderHomeFeatured(w),
		m.renderHomeTrusted(w),
		m.renderHomeShortcuts(w),
	}
	return strings.Join(parts, "\n")
}

// renderHomeHero — availability status badge, wordmark banner, and brief bio.
func (m *App) renderHomeHero(width int) string {
	badge := styles.SuccessStyle.Render(
		components.WrapTextLine(
			"● "+m.profile.Availability, width,
		),
	)

	word := strings.ToUpper(strings.Fields(m.profile.BoostName)[0])
	banner := components.HeroBanner(word, width)
	caption := components.CenterText(styles.PromptStyle.Render(">_ "+m.profile.Website), width)

	name := styles.HeroTitleStyle.Render(m.profile.Name)
	meta := styles.MutedStyle.Render(m.profile.Title + " · " + m.profile.Location)
	bio := styles.NormalStyle.Render(
		components.WrapTextLine(
			"Welcome - glad you stopped by. This is my interactive portfolio, built for the terminal. Browse projects, skills, experience, and more without leaving your shell. Use the arrow keys to explore, or jump straight to featured work below.",
			width-1,
		),
	)

	lines := []string{badge}
	if banner != "" {
		lines = append(lines, "", banner, caption)
	}
	lines = append(lines, "", name, meta, bio)
	return strings.Join(lines, "\n")
}

// maxFeatured matches the number of projects on the website home page.
const maxFeatured = 6

// featuredProjects returns the featured project slice (up to maxFeatured).
func (m *App) featuredProjects() []data.Project {
	out := make([]data.Project, 0, maxFeatured)
	for _, p := range m.projects {
		if p.Featured {
			out = append(out, p)
			if len(out) == maxFeatured {
				break
			}
		}
	}
	return out
}

// renderHomeFeatured — compact card grid (2-col on wide, stacked on narrow).
func (m *App) renderHomeFeatured(width int) string {
	heading := styles.SectionTitleStyle.Render("▸ Featured Work")
	sub := styles.MutedStyle.Render("Select a card with arrow keys, press Enter to read the full case study, or press P to browse all projects.")

	featured := m.featuredProjects()
	if len(featured) == 0 && m.portfolioSync != PortfolioSyncCached {
		return ""
	}

	twoCol := width >= 60
	inner := width - 4
	if twoCol {
		cardOuter := (width - 1) / 2
		inner = cardOuter - 4
	}
	if inner < 8 {
		inner = 8
	}

	type rawCard struct {
		lines    []string
		selected bool
	}
	raws := make([]rawCard, 0, len(featured))
	for i, p := range featured {
		sel := m.focus == FocusContent && m.currentScreen == ScreenHome && i == m.selectedFeatured
		raws = append(raws, rawCard{buildCardLines(p, inner, sel), sel})
	}

	rows := []string{}
	blank := strings.Repeat(" ", inner)

	if !twoCol {
		for _, cd := range raws {
			rows = append(rows, applyCardBorder(strings.Join(cd.lines, "\n"), inner, cd.selected))
		}
	} else {
		for i := 0; i < len(raws); i += 2 {
			if i+1 < len(raws) {
				a, b := raws[i], raws[i+1]
				for len(a.lines) < len(b.lines) {
					a.lines = append(a.lines, blank)
				}
				for len(b.lines) < len(a.lines) {
					b.lines = append(b.lines, blank)
				}
				cardA := applyCardBorder(strings.Join(a.lines, "\n"), inner, a.selected)
				cardB := applyCardBorder(strings.Join(b.lines, "\n"), inner, b.selected)
				rows = append(rows, lipgloss.JoinHorizontal(lipgloss.Top, cardA, " ", cardB))
			} else {
				cd := raws[i]
				rows = append(rows, applyCardBorder(strings.Join(cd.lines, "\n"), inner, cd.selected))
			}
		}
	}

	subLines := components.WrapText(sub, width)
	out := "\n" + heading + "\n" + strings.Join(subLines, "\n")
	if banner := m.renderPortfolioSyncBanner(width); banner != "" {
		out += "\n\n" + banner
	}
	if len(featured) == 0 {
		return out
	}
	return out + "\n\n" + strings.Join(rows, "\n")
}

// buildCardLines builds card content lines, wrapping to inner width.
func buildCardLines(p data.Project, inner int, selected bool) []string {
	prefix := "  "
	if selected {
		prefix = styles.PrimaryText.Render("▸ ")
	}
	// "MIRU: waste-bank system" is "MIRU" on a card, as on the website home page.
	name, _, _ := strings.Cut(p.Name, ":")
	rawTitle := prefix + styles.HomeCardTitleStyle.Render(name)
	titleLines := strings.Split(components.ReflowBlock(rawTitle, inner), "\n")

	tagsStr := p.Year + " · " + strings.Join(p.Tags, " · ")
	rawMeta := "  " + styles.HomeCardMetaStyle.Render(tagsStr)
	metaLines := strings.Split(components.ReflowBlock(rawMeta, inner), "\n")

	return append(titleLines, metaLines...)
}

// applyCardBorder wraps a pre-built body string with a rounded border.
// Width(inner) is applied exactly once here; body lines are already FitLine'd.
func applyCardBorder(body string, inner int, selected bool) string {
	borderColor := styles.ColorBorder
	if selected {
		borderColor = styles.ColorPrimary
	}
	return lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(borderColor).
		Padding(0, 1).
		Width(inner + 2). // Lip Gloss counts the padding in Width; the border adds 2 more
		Render(body)
}

// renderHomeTrusted — centered heading followed by the schools and teams strip.
func (m *App) renderHomeTrusted(width int) string {
	names := make([]string, 0, len(m.companies))
	for _, c := range m.companies {
		names = append(names, c.Name)
	}
	line := strings.Join(names, " · ")

	heading := components.CenterText(
		styles.SectionTitleStyle.Render("Where I have learned and worked"), width,
	)

	var centered []string
	for _, ln := range strings.Split(components.WrapTextLine(line, width), "\n") {
		centered = append(centered, components.CenterText(styles.MutedStyle.Render(ln), width))
	}

	return "\n" + heading + "\n" + strings.Join(centered, "\n")
}

// renderHomeShortcuts renders a concise bottom keyboard hint strip.
func (m *App) renderHomeShortcuts(width int) string {
	hints := styles.MutedStyle.Render("Quick Actions: [P] All Projects  ·  [C] Contact  ·  [V] View CV  ·  [?] Help")
	var centered []string
	for _, ln := range components.WrapText(hints, width) {
		centered = append(centered, components.CenterText(ln, width))
	}
	return "\n" + strings.Join(centered, "\n")
}
