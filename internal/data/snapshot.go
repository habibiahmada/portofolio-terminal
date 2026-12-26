package data

import (
	"bytes"
	"context"
	"embed"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"sync"
)

// The offline fallback is a copy of the website's own API responses, so it
// cannot drift the way hand-written lists did. Refresh it with `make sync-data`.
//
//go:embed snapshot/*.json
var snapshotFS embed.FS

const (
	projectsFile     = "projects.json"
	caseStudiesFile  = "case-studies.json"
	certificatesFile = "certificates.json"
	openSourceFile   = "open-source.json"
)

var snapshotFiles = []string{projectsFile, caseStudiesFile, certificatesFile, openSourceFile}

var (
	bundledProjects     = sync.OnceValue(func() []Project { return mapAPIProjects(readSnapshot[apiProject](projectsFile)) })
	bundledCaseStudies  = sync.OnceValue(func() []CaseStudy { return mapAPICaseStudies(readSnapshot[apiCaseStudy](caseStudiesFile)) })
	bundledCertificates = sync.OnceValue(func() []Certificate { return mapAPICertificates(readSnapshot[apiCertificate](certificatesFile)) })
	bundledOpenSource   = sync.OnceValue(func() []OpenSourceProject { return mapAPIOpenSource(readSnapshot[apiOpenSource](openSourceFile)) })
)

// readSnapshot panics on a broken file: it is compiled in, so the tests catch
// it before a release and no user input can cause it.
func readSnapshot[T any](name string) []T {
	raw, err := snapshotFS.ReadFile("snapshot/" + name)
	if err != nil {
		panic(err)
	}
	var rows []T
	if err := json.Unmarshal(raw, &rows); err != nil {
		panic(fmt.Errorf("snapshot %s: %w", name, err))
	}
	return rows
}

// GetProjects returns the live projects, or the bundled copy when offline.
func GetProjects() []Project {
	if live, ok := liveProjectsCopy(); ok {
		return live
	}
	return slices.Clone(bundledProjects())
}

// GetFeaturedProjects returns the projects the website features, in its order.
func GetFeaturedProjects() []Project {
	var featured []Project
	for _, p := range GetProjects() {
		if p.Featured {
			featured = append(featured, p)
		}
	}
	return featured
}

// GetCaseStudy returns the case study for a project slug, or nil.
func GetCaseStudy(slug string) *CaseStudy {
	if cs, ok := liveCaseStudy(slug); ok {
		return cs
	}
	for _, cs := range bundledCaseStudies() {
		if cs.Slug == slug {
			return &cs
		}
	}
	return nil
}

// GetCertificates returns the live certificates, or the bundled copy when offline.
func GetCertificates() []Certificate {
	if live, ok := liveCertificatesCopy(); ok {
		return live
	}
	return slices.Clone(bundledCertificates())
}

// GetPinnedCertificates returns the featured certificates.
func GetPinnedCertificates() []Certificate {
	var pinned []Certificate
	for _, c := range GetCertificates() {
		if c.Pinned {
			pinned = append(pinned, c)
		}
	}
	return pinned
}

// GetOpenSourceProjects returns the live repositories, or the bundled copy when offline.
func GetOpenSourceProjects() []OpenSourceProject {
	if live, ok := liveOpenSourceCopy(); ok {
		return live
	}
	return slices.Clone(bundledOpenSource())
}

// WriteSnapshot fetches every list from the website and writes the snapshot
// files into dir. It writes nothing unless all four lists arrive with content.
func WriteSnapshot(dir string) error {
	ctx, cancel := context.WithTimeout(context.Background(), fetchTimeout)
	defer cancel()

	files := make(map[string][]byte, len(snapshotFiles))
	for _, fetch := range []func() error{
		func() error { return snapshotList[apiProject](ctx, files, projectsFile, terminalProjectsPath) },
		func() error { return snapshotList[apiCaseStudy](ctx, files, caseStudiesFile, caseStudiesPath) },
		func() error { return snapshotList[apiCertificate](ctx, files, certificatesFile, certificatesPath) },
		func() error { return snapshotList[apiOpenSource](ctx, files, openSourceFile, openSourcePath) },
	} {
		if err := fetch(); err != nil {
			return err
		}
	}

	for _, name := range snapshotFiles {
		if err := os.WriteFile(filepath.Join(dir, name), files[name], 0o644); err != nil {
			return err
		}
	}
	return nil
}

func snapshotList[T any](ctx context.Context, files map[string][]byte, name, path string) error {
	var rows []T
	if err := getJSON(ctx, path, &rows); err != nil {
		return fmt.Errorf("%s: %w", name, err)
	}
	if len(rows) == 0 {
		return fmt.Errorf("%s: the website returned an empty list", name)
	}
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	enc.SetIndent("", "  ")
	if err := enc.Encode(rows); err != nil {
		return err
	}
	files[name] = buf.Bytes()
	return nil
}
