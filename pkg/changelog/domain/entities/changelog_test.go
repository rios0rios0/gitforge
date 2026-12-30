package entities_test

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	domain "github.com/rios0rios0/gitforge/v4/pkg/changelog/domain/entities"
)

func TestFindLatestVersion(t *testing.T) {
	t.Parallel()

	t.Run("should find latest version when multiple versions exist", func(t *testing.T) {
		t.Parallel()

		// given
		cl := domain.NewChangelog([]string{
			"# Changelog",
			"## [Unreleased]",
			"## [1.2.0] - 2024-01-01",
			"## [1.1.0] - 2023-12-01",
			"## [1.0.0] - 2023-11-01",
		})

		// when
		version, err := cl.FindLatestVersion()

		// then
		require.NoError(t, err)
		assert.Equal(t, "1.2.0", version.String())
	})

	t.Run("should return error when no version found", func(t *testing.T) {
		t.Parallel()

		// given
		cl := domain.NewChangelog([]string{
			"# Changelog",
			"## [Unreleased]",
		})

		// when
		_, err := cl.FindLatestVersion()

		// then
		require.Error(t, err)
	})
}

func TestIsChangelogUnreleasedEmpty(t *testing.T) {
	t.Parallel()

	t.Run("should return false when unreleased has content", func(t *testing.T) {
		t.Parallel()

		// given
		cl := domain.NewChangelog([]string{
			"# Changelog",
			"## [Unreleased]",
			"### Added",
			"- added new feature",
			"## [1.0.0] - 2024-01-01",
		})

		// when
		empty, err := cl.IsUnreleasedEmpty()

		// then
		require.NoError(t, err)
		assert.False(t, empty)
	})

	t.Run("should return true when unreleased is empty", func(t *testing.T) {
		t.Parallel()

		// given
		cl := domain.NewChangelog([]string{
			"# Changelog",
			"## [Unreleased]",
			"## [1.0.0] - 2024-01-01",
		})

		// when
		empty, err := cl.IsUnreleasedEmpty()

		// then
		require.NoError(t, err)
		assert.True(t, empty)
	})

	t.Run("should return true when unreleased is empty even if older entries mention [Unreleased]", func(t *testing.T) {
		t.Parallel()

		// given
		cl := domain.NewChangelog([]string{
			"# Changelog",
			"",
			"## [Unreleased]",
			"",
			"## [1.2.0] - 2025-01-15",
			"### Changed",
			"- added changelog validation verifying entries are under the `[Unreleased]` section",
			"",
			"## [1.1.0] - 2025-01-01",
			"### Added",
			"- added initial changelog support",
		})

		// when
		empty, err := cl.IsUnreleasedEmpty()

		// then
		require.NoError(t, err)
		assert.True(t, empty)
	})

	t.Run("should return false when unreleased has content and headings use four-segment versions", func(t *testing.T) {
		t.Parallel()

		// given
		cl := domain.NewChangelog([]string{
			"# Changelog",
			"## [Unreleased]",
			"### Fixed",
			"- fixed the retry backoff",
			"## [1.4.2.3] - 2026-01-10",
			"### Fixed",
			"- fixed the login redirect",
		})

		// when
		empty, err := cl.IsUnreleasedEmpty()

		// then
		require.NoError(t, err)
		assert.False(t, empty)
	})

	t.Run("should return true when unreleased is empty and headings use four-segment versions", func(t *testing.T) {
		t.Parallel()

		// given
		cl := domain.NewChangelog([]string{
			"# Changelog",
			"## [Unreleased]",
			"",
			"## [1.4.2.3] - 2026-01-10",
			"### Fixed",
			"- fixed the login redirect",
			"",
			"## [1.4.2.2] - 2026-01-02",
			"### Added",
			"- added the audit log",
		})

		// when
		empty, err := cl.IsUnreleasedEmpty()

		// then
		require.NoError(t, err)
		assert.True(t, empty)
	})

	t.Run("should return true when unreleased is empty and headings carry a v prefix", func(t *testing.T) {
		t.Parallel()

		// given
		cl := domain.NewChangelog([]string{
			"# Changelog",
			"## [Unreleased]",
			"",
			"## [v1.2.0] - 2026-01-10",
			"### Added",
			"- added the audit log",
		})

		// when
		empty, err := cl.IsUnreleasedEmpty()

		// then
		require.NoError(t, err)
		assert.True(t, empty)
	})
}

func TestDeduplicateEntries(t *testing.T) {
	t.Parallel()

	t.Run("should remove exact duplicates", func(t *testing.T) {
		t.Parallel()

		// given
		entries := []string{
			"- added user authentication with JWT tokens",
			"- added user authentication with JWT tokens",
			"- fixed database connection pooling for PostgreSQL",
		}

		// when
		result := domain.DeduplicateEntries(entries)

		// then
		assert.Len(t, result, 2)
	})

	t.Run("should return single entry unchanged", func(t *testing.T) {
		t.Parallel()

		// given
		entries := []string{"- added feature A"}

		// when
		result := domain.DeduplicateEntries(entries)

		// then
		assert.Len(t, result, 1)
	})

	t.Run("should return nil for empty input", func(t *testing.T) {
		t.Parallel()

		// given
		var entries []string

		// when
		result := domain.DeduplicateEntries(entries)

		// then
		assert.Empty(t, result)
	})
}

func TestInsertChangelogEntry(t *testing.T) {
	t.Parallel()

	t.Run("should insert entries under existing Changed section", func(t *testing.T) {
		t.Parallel()

		// given
		content := "# Changelog\n\n## [Unreleased]\n\n### Changed\n\n- existing entry\n\n## [1.0.0] - 2024-01-01\n"
		entries := []string{"- new entry"}

		// when
		result := domain.InsertChangelogEntry(content, entries)

		// then
		assert.Contains(t, result, "- new entry")
		assert.Contains(t, result, "- existing entry")
	})

	t.Run("should create Changed section when missing", func(t *testing.T) {
		t.Parallel()

		// given
		content := "# Changelog\n\n## [Unreleased]\n\n## [1.0.0] - 2024-01-01\n"
		entries := []string{"- new entry"}

		// when
		result := domain.InsertChangelogEntry(content, entries)

		// then
		assert.Contains(t, result, "### Changed")
		assert.Contains(t, result, "- new entry")
	})

	t.Run("should return content unchanged when no Unreleased section", func(t *testing.T) {
		t.Parallel()

		// given
		content := "# Changelog\n\n## [1.0.0] - 2024-01-01\n"
		entries := []string{"- new entry"}

		// when
		result := domain.InsertChangelogEntry(content, entries)

		// then
		assert.Equal(t, content, result)
	})

	t.Run("should return content unchanged when entries are empty", func(t *testing.T) {
		t.Parallel()

		// given
		content := "# Changelog\n\n## [Unreleased]\n"
		var entries []string

		// when
		result := domain.InsertChangelogEntry(content, entries)

		// then
		assert.Equal(t, content, result)
	})

	t.Run("should insert after the continuation line of a wrapped last bullet", func(t *testing.T) {
		t.Parallel()

		// given: the shape that had the new entry glued onto the tail of the
		// bullet above it
		content := "## [Unreleased]\n\n### Changed\n\n" +
			"- changed cleanup to run only after the same-day pull request check has passed, so a pull request is\n" +
			"  never closed without a replacement being opened for it\n\n## [1.0.0] - 2024-01-01\n"

		// when
		result := domain.InsertChangelogEntry(content, []string{"- new entry"})

		// then
		assert.Equal(t, "## [Unreleased]\n\n### Changed\n\n"+
			"- changed cleanup to run only after the same-day pull request check has passed, so a pull request is\n"+
			"  never closed without a replacement being opened for it\n"+
			"- new entry\n\n## [1.0.0] - 2024-01-01\n", result)
	})

	t.Run("should treat an unindented line as the continuation of the bullet above", func(t *testing.T) {
		t.Parallel()

		// given
		content := "## [Unreleased]\n\n### Changed\n\n- first half\nsecond half\n\n### Fixed\n\n- fixed it\n"

		// when
		result := domain.InsertChangelogEntry(content, []string{"- new entry"})

		// then
		assert.Equal(t,
			"## [Unreleased]\n\n### Changed\n\n- first half\nsecond half\n- new entry\n\n### Fixed\n\n- fixed it\n",
			result)
	})

	t.Run("should insert after an indented paragraph of the last bullet", func(t *testing.T) {
		t.Parallel()

		// given
		content := "## [Unreleased]\n\n### Changed\n\n- an entry\n\n  with a second paragraph\n\n## [1.0.0]\n"

		// when
		result := domain.InsertChangelogEntry(content, []string{"- new entry"})

		// then
		assert.Equal(t,
			"## [Unreleased]\n\n### Changed\n\n- an entry\n\n  with a second paragraph\n- new entry\n\n## [1.0.0]\n",
			result)
	})

	t.Run("should insert after a bullet written with an asterisk", func(t *testing.T) {
		t.Parallel()

		// given
		content := "## [Unreleased]\n\n### Changed\n\n* existing entry\n\n## [1.0.0]\n"

		// when
		result := domain.InsertChangelogEntry(content, []string{"- new entry"})

		// then
		assert.Equal(t, "## [Unreleased]\n\n### Changed\n\n* existing entry\n- new entry\n\n## [1.0.0]\n", result)
	})
}

func TestProcessChangelog(t *testing.T) {
	t.Parallel()

	t.Run("should bump patch version when only fixes are present", func(t *testing.T) {
		t.Parallel()

		// given
		cl := domain.NewChangelog([]string{
			"# Changelog",
			"## [Unreleased]",
			"### Fixed",
			"- fixed a bug",
			"## [1.0.0] - 2024-01-01",
			"### Added",
			"- initial release",
		})

		// when
		version, content, err := cl.Process()

		// then
		require.NoError(t, err)
		assert.Equal(t, "1.0.1", version.String())
		assert.NotEmpty(t, content)
	})

	t.Run("should bump minor version when added entries are present", func(t *testing.T) {
		t.Parallel()

		// given
		cl := domain.NewChangelog([]string{
			"# Changelog",
			"## [Unreleased]",
			"### Added",
			"- new feature",
			"## [1.0.0] - 2024-01-01",
			"### Added",
			"- initial release",
		})

		// when
		version, _, err := cl.Process()

		// then
		require.NoError(t, err)
		assert.Equal(t, "1.1.0", version.String())
	})

	t.Run("should bump major version when breaking changes are present", func(t *testing.T) {
		t.Parallel()

		// given
		cl := domain.NewChangelog([]string{
			"# Changelog",
			"## [Unreleased]",
			"### Changed",
			"- **BREAKING CHANGE:** removed deprecated API",
			"## [1.0.0] - 2024-01-01",
			"### Added",
			"- initial release",
		})

		// when
		version, _, err := cl.Process()

		// then
		require.NoError(t, err)
		assert.Equal(t, "2.0.0", version.String())
	})

	t.Run("should handle new changelog with only unreleased section", func(t *testing.T) {
		t.Parallel()

		// given
		cl := domain.NewChangelog([]string{
			"# Changelog",
			"## [Unreleased]",
			"### Added",
			"- initial feature",
		})

		// when
		version, content, err := cl.Process()

		// then
		require.NoError(t, err)
		assert.Equal(t, "0.1.0", version.String())
		assert.NotEmpty(t, content)
	})

	t.Run("should preserve all older versions when a changelog entry mentions [Unreleased]", func(t *testing.T) {
		t.Parallel()

		// given
		cl := domain.NewChangelog([]string{
			"# Changelog",
			"",
			"## [Unreleased]",
			"### Added",
			"- added new dashboard widget",
			"",
			"## [2.3.0] - 2025-06-01",
			"### Changed",
			"- added changelog validation verifying entries are under the `[Unreleased]` section",
			"",
			"## [2.2.0] - 2025-05-01",
			"### Fixed",
			"- fixed date formatting in reports",
			"",
			"## [2.1.0] - 2025-04-01",
			"### Added",
			"- added user preference settings",
			"",
			"## [2.0.0] - 2025-03-01",
			"### Changed",
			"- **BREAKING CHANGE:** removed legacy API endpoints",
			"",
			"## [1.0.0] - 2025-02-01",
			"### Added",
			"- added initial release",
		})

		// when
		version, content, err := cl.Process()

		// then
		require.NoError(t, err)
		assert.Equal(t, "2.4.0", version.String())
		joined := strings.Join(content, "\n")
		assert.Contains(t, joined, "## [2.3.0]")
		assert.Contains(t, joined, "## [2.2.0]")
		assert.Contains(t, joined, "## [2.1.0]")
		assert.Contains(t, joined, "## [2.0.0]")
		assert.Contains(t, joined, "## [1.0.0]")
		assert.Contains(t, joined, "verifying entries are under the `[Unreleased]` section")
	})

	t.Run("should preserve comparison links containing [Unreleased] at end of file", func(t *testing.T) {
		t.Parallel()

		// given
		cl := domain.NewChangelog([]string{
			"# Changelog",
			"",
			"## [Unreleased]",
			"### Fixed",
			"- fixed a typo in the README",
			"",
			"## [1.2.0] - 2025-01-15",
			"### Added",
			"- added export functionality",
			"",
			"## [1.1.0] - 2025-01-01",
			"### Added",
			"- added import functionality",
			"",
			"[Unreleased]: https://github.com/user/repo/compare/v1.2.0...HEAD",
			"[1.2.0]: https://github.com/user/repo/compare/v1.1.0...v1.2.0",
			"[1.1.0]: https://github.com/user/repo/releases/tag/v1.1.0",
		})

		// when
		version, content, err := cl.Process()

		// then
		require.NoError(t, err)
		assert.Equal(t, "1.2.1", version.String())
		joined := strings.Join(content, "\n")
		assert.Contains(t, joined, "## [1.2.0]")
		assert.Contains(t, joined, "## [1.1.0]")
		assert.Contains(t, joined, "[Unreleased]: https://github.com/user/repo/compare/v1.2.0...HEAD")
		assert.Contains(t, joined, "[1.2.0]: https://github.com/user/repo/compare/v1.1.0...v1.2.0")
		assert.Contains(t, joined, "[1.1.0]: https://github.com/user/repo/releases/tag/v1.1.0")
		// Verify the total number of lines: header(2) + versioned unreleased(~5) + v1.2.0 section(4) + v1.1.0 section(4) + links(3) = ~18
		assert.GreaterOrEqual(t, len(content), 15, "expected all content lines to be preserved")
	})

	t.Run("should correctly end unreleased section when version heading has leading whitespace", func(t *testing.T) {
		t.Parallel()

		// given
		cl := domain.NewChangelog([]string{
			"# Changelog",
			"",
			"  ## [Unreleased]",
			"### Added",
			"- added new feature",
			"",
			"  ## [1.0.0] - 2024-01-01",
			"### Added",
			"- added initial release",
		})

		// when
		version, content, err := cl.Process()

		// then
		require.NoError(t, err)
		assert.Equal(t, "1.1.0", version.String())
		joined := strings.Join(content, "\n")
		assert.Contains(t, joined, "## [1.0.0]")
		assert.Contains(t, joined, "initial release")
	})

	t.Run("should return error when unreleased section is empty", func(t *testing.T) {
		t.Parallel()

		// given
		cl := domain.NewChangelog([]string{
			"# Changelog",
			"## [Unreleased]",
			"## [1.0.0] - 2024-01-01",
			"### Added",
			"- initial release",
		})

		// when
		_, _, err := cl.Process()

		// then
		require.Error(t, err)
	})
}

func TestProcessNewChangelog(t *testing.T) {
	t.Parallel()

	t.Run("should return 0.1.0 for new changelog with content", func(t *testing.T) {
		t.Parallel()

		// given
		cl := domain.NewChangelog([]string{
			"# Changelog",
			"## [Unreleased]",
			"### Added",
			"- first feature",
		})

		// when
		version, content, err := cl.ProcessNew()

		// then
		require.NoError(t, err)
		assert.Equal(t, "0.1.0", version.String())
		assert.NotEmpty(t, content)
	})

	t.Run("should handle changelog with prefix content before unreleased", func(t *testing.T) {
		t.Parallel()

		// given
		cl := domain.NewChangelog([]string{
			"# Changelog",
			"All notable changes to this project will be documented in this file.",
			"## [Unreleased]",
			"### Changed",
			"- some change",
		})

		// when
		version, content, err := cl.ProcessNew()

		// then
		require.NoError(t, err)
		assert.Equal(t, "0.1.0", version.String())
		// prefix content should be preserved
		found := false
		for _, line := range content {
			if strings.Contains(line, "All notable changes") {
				found = true
			}
		}
		assert.True(t, found, "expected prefix content to be preserved")
	})

	t.Run("should handle changelog with no unreleased section", func(t *testing.T) {
		t.Parallel()

		// given
		cl := domain.NewChangelog([]string{
			"# Changelog",
			"Some content without unreleased",
		})

		// when
		version, _, err := cl.ProcessNew()

		// then
		require.NoError(t, err)
		assert.Equal(t, "0.1.0", version.String())
	})
}

func TestFixSectionHeadings(t *testing.T) {
	t.Parallel()

	t.Run("should fix section headings to ### format", func(t *testing.T) {
		t.Parallel()

		// given
		lines := []string{
			"## [Unreleased]",
			"## Added",
			"- new feature",
			"#### Changed",
			"- some change",
		}

		// when
		domain.FixSectionHeadings(lines)

		// then
		assert.Equal(t, "### Added", lines[1])
		assert.Equal(t, "### Changed", lines[3])
	})

	t.Run("should handle all standard section types", func(t *testing.T) {
		t.Parallel()

		// given
		lines := []string{
			"# Added",
			"# Changed",
			"# Deprecated",
			"# Removed",
			"# Fixed",
			"# Security",
		}

		// when
		domain.FixSectionHeadings(lines)

		// then
		expected := []string{
			"### Added",
			"### Changed",
			"### Deprecated",
			"### Removed",
			"### Fixed",
			"### Security",
		}
		for i, line := range lines {
			assert.Equal(t, expected[i], line, "index %d", i)
		}
	})
}

func TestUpdateSection(t *testing.T) {
	t.Parallel()

	t.Run("should return error when unreleased section has no changes", func(t *testing.T) {
		t.Parallel()

		// given
		unreleasedSection := []string{
			"## [Unreleased]",
			"",
		}
		helper := domain.NewChangelog([]string{"## [1.0.0] - 2024-01-01"})
		nextVersion, _ := helper.FindLatestVersion()

		// when
		_, _, err := domain.UpdateSection(unreleasedSection, *nextVersion)

		// then
		require.Error(t, err)
	})

	t.Run("should bump patch version for fixed changes", func(t *testing.T) {
		t.Parallel()

		// given
		unreleasedSection := []string{
			"## [Unreleased]",
			"### Fixed",
			"- fixed a critical bug",
		}
		helper := domain.NewChangelog([]string{"## [2.0.0] - 2024-01-01"})
		nextVersion, _ := helper.FindLatestVersion()

		// when
		newSection, version, err := domain.UpdateSection(unreleasedSection, *nextVersion)

		// then
		require.NoError(t, err)
		assert.Equal(t, "2.0.1", version.String())
		assert.NotEmpty(t, newSection)
	})

	t.Run("should bump minor version for added changes", func(t *testing.T) {
		t.Parallel()

		// given
		unreleasedSection := []string{
			"## [Unreleased]",
			"### Added",
			"- new feature ABC",
		}
		helper := domain.NewChangelog([]string{"## [1.0.0] - 2024-01-01"})
		nextVersion, _ := helper.FindLatestVersion()

		// when
		_, version, err := domain.UpdateSection(unreleasedSection, *nextVersion)

		// then
		require.NoError(t, err)
		assert.Equal(t, "1.1.0", version.String())
	})

	t.Run("should bump major version for breaking changes", func(t *testing.T) {
		t.Parallel()

		// given
		unreleasedSection := []string{
			"## [Unreleased]",
			"### Changed",
			"- **BREAKING CHANGE:** removed deprecated endpoint",
		}
		helper := domain.NewChangelog([]string{"## [1.5.0] - 2024-01-01"})
		nextVersion, _ := helper.FindLatestVersion()

		// when
		_, version, err := domain.UpdateSection(unreleasedSection, *nextVersion)

		// then
		require.NoError(t, err)
		assert.Equal(t, "2.0.0", version.String())
	})
}

func TestMakeNewSectionsFromUnreleased(t *testing.T) {
	t.Parallel()

	t.Run("should create versioned section from unreleased content", func(t *testing.T) {
		t.Parallel()

		// given
		unreleasedSection := []string{
			"## [Unreleased]",
			"### Added",
			"- new feature",
		}
		helper := domain.NewChangelog([]string{"## [1.0.0] - 2024-01-01"})
		version, _ := helper.FindLatestVersion()

		// when
		result := domain.MakeNewSectionsFromUnreleased(unreleasedSection, *version)

		// then
		require.NotEmpty(t, result)

		joined := strings.Join(result, "\n")
		assert.Contains(t, joined, "## [Unreleased]")
		assert.Contains(t, joined, "[1.0.0]")
		assert.Contains(t, joined, "### Added")
	})
}

func TestParseUnreleasedIntoSections(t *testing.T) {
	t.Parallel()

	t.Run("should parse entries into correct sections", func(t *testing.T) {
		t.Parallel()

		// given
		unreleasedSection := []string{
			"## [Unreleased]",
			"### Added",
			"- new feature A",
			"### Changed",
			"- changed behavior B",
			"### Fixed",
			"- fixed bug C",
		}
		sections := map[string]*[]string{
			"Added":      {},
			"Changed":    {},
			"Deprecated": {},
			"Removed":    {},
			"Fixed":      {},
			"Security":   {},
		}
		var currentSection *[]string
		majorChanges, minorChanges, patchChanges := 0, 0, 0

		// when
		domain.ParseUnreleasedIntoSections(
			unreleasedSection, sections, currentSection,
			&majorChanges, &minorChanges, &patchChanges,
		)

		// then
		assert.Len(t, *sections["Added"], 1)
		assert.Len(t, *sections["Changed"], 1)
		assert.Len(t, *sections["Fixed"], 1)
		assert.Equal(t, 1, minorChanges)
		assert.Equal(t, 2, patchChanges)
	})

	t.Run("should count breaking changes as major", func(t *testing.T) {
		t.Parallel()

		// given
		unreleasedSection := []string{
			"## [Unreleased]",
			"### Changed",
			"- **BREAKING CHANGE:** removed old API",
		}
		sections := map[string]*[]string{
			"Added":      {},
			"Changed":    {},
			"Deprecated": {},
			"Removed":    {},
			"Fixed":      {},
			"Security":   {},
		}
		var currentSection *[]string
		majorChanges, minorChanges, patchChanges := 0, 0, 0

		// when
		domain.ParseUnreleasedIntoSections(
			unreleasedSection, sections, currentSection,
			&majorChanges, &minorChanges, &patchChanges,
		)

		// then
		assert.Equal(t, 1, majorChanges)
	})
}

func TestMakeNewSections(t *testing.T) {
	t.Parallel()

	t.Run("should create formatted sections with all change types", func(t *testing.T) {
		t.Parallel()

		// given
		sections := map[string]*[]string{
			"Added":      {"- new feature"},
			"Changed":    {"- changed behavior"},
			"Deprecated": {},
			"Removed":    {},
			"Fixed":      {"- fixed bug"},
			"Security":   {},
		}
		helper := domain.NewChangelog([]string{"## [2.0.0] - 2024-01-01"})
		version, _ := helper.FindLatestVersion()

		// when
		result := domain.MakeNewSections(sections, *version)

		// then
		joined := strings.Join(result, "\n")
		assert.Contains(t, joined, "## [Unreleased]")
		assert.Contains(t, joined, "[2.0.0]")
		assert.Contains(t, joined, "### Added")
		assert.Contains(t, joined, "### Changed")
		assert.Contains(t, joined, "### Fixed")
		// Deprecated, Removed, Security should NOT appear since they are empty
		assert.NotContains(t, joined, "### Deprecated")
	})
}

func TestFindLatestVersionWithInvalidVersion(t *testing.T) {
	t.Parallel()

	t.Run("should return error when version string is invalid", func(t *testing.T) {
		t.Parallel()

		// given
		cl := domain.NewChangelog([]string{
			"# Changelog",
			"## [Unreleased]",
			"## [not-a-version] - 2024-01-01",
		})

		// when
		_, err := cl.FindLatestVersion()

		// then
		require.Error(t, err)
	})
}

func TestIsChangelogUnreleasedEmptyWithNoVersions(t *testing.T) {
	t.Parallel()

	t.Run("should return false when unreleased has content and no version exists", func(t *testing.T) {
		t.Parallel()

		// given
		cl := domain.NewChangelog([]string{
			"# Changelog",
			"## [Unreleased]",
			"### Added",
			"- new feature",
		})

		// when
		empty, err := cl.IsUnreleasedEmpty()

		// then
		require.NoError(t, err)
		assert.False(t, empty)
	})

	t.Run("should return true when unreleased is empty and no version exists", func(t *testing.T) {
		t.Parallel()

		// given
		cl := domain.NewChangelog([]string{
			"# Changelog",
			"## [Unreleased]",
		})

		// when
		empty, err := cl.IsUnreleasedEmpty()

		// then
		require.NoError(t, err)
		assert.True(t, empty)
	})
}

func TestDeduplicateEntriesSemanticOverlap(t *testing.T) {
	t.Parallel()

	t.Run("should keep distinct entries when one repeats shared words", func(t *testing.T) {
		t.Parallel()

		// given
		const short = "- fixed the export of a report losing the last page of a long table"
		const long = "- fixed six faults of the report export: the report no longer repeats the header of a table, " +
			"a table without rows leaves the report readable, the export of a second report waits for the first export, " +
			"a report renamed during its export keeps the new name, a table wider than the page is cut into two tables, " +
			"and a report exported twice is one report"

		for _, entries := range [][]string{{short, long}, {long, short}} {
			// when
			result := domain.DeduplicateEntries(entries)

			// then
			assert.Equal(t, entries, result)
		}
	})

	t.Run("should merge semantically overlapping entries keeping the longer one", func(t *testing.T) {
		t.Parallel()

		// given
		entries := []string{
			"- updated dependency `foo` from 1.0.0 to 2.0.0",
			"- updated dependency `foo` from 1.0.0 to 3.0.0",
		}

		// when
		result := domain.DeduplicateEntries(entries)

		// then
		assert.Len(t, result, 1)
	})

	t.Run("should keep entries that differ only in backtick content", func(t *testing.T) {
		t.Parallel()

		// given
		entries := []string{
			"- deprecated `batch` subcommand (use `run` instead; hidden alias with warning)",
			"- deprecated `discover` subcommand (use `run` instead; hidden alias with warning)",
		}

		// when
		result := domain.DeduplicateEntries(entries)

		// then
		assert.Len(t, result, 2)
	})

	t.Run("should keep a statement whose words a statement about more identifiers contains", func(t *testing.T) {
		t.Parallel()

		// given: every word of the second appears in the first, but they name
		// different libraries
		entries := []string{
			"- changed the Go modules `alpha` from `v1.0.0` to `v1.1.0` and `beta` from `v2.0.0` to `v2.1.0`",
			"- changed the Go modules `alpha` from `v1.1.0` to `v1.2.0`",
		}

		// when
		result := domain.DeduplicateEntries(entries)

		// then
		assert.Equal(t, entries, result)
	})

	t.Run("should still merge a statement restated with a newer version", func(t *testing.T) {
		t.Parallel()

		// given
		entries := []string{
			"- changed the Docker base image `python` from `3.12` to `3.13`",
			"- changed the Docker base image `python` from `3.12` to `3.14`",
		}

		// when
		result := domain.DeduplicateEntries(entries)

		// then
		assert.Equal(t, []string{"- changed the Docker base image `python` from `3.12` to `3.14`"}, result)
	})

	t.Run("should keep entries with similar structure but different subjects", func(t *testing.T) {
		t.Parallel()

		// given
		entries := []string{
			"- changed `serviceTypeName()` to use gitforge's shared `ServiceTypeToProviderName()`, eliminating duplicated provider name mapping",
			"- changed commit signing resolution to use gitforge's shared `ResolveSignerFromGitConfig()`, eliminating duplicated GPG/SSH signer logic",
		}

		// when
		result := domain.DeduplicateEntries(entries)

		// then
		assert.Len(t, result, 2)
	})
}

func TestReclassifyEntriesByVerb(t *testing.T) {
	t.Parallel()

	t.Run("should move entry starting with removed to Removed section", func(t *testing.T) {
		t.Parallel()

		// given
		sections := map[string]*[]string{
			"Added":      {},
			"Changed":    {"- removed old feature X"},
			"Deprecated": {},
			"Removed":    {},
			"Fixed":      {},
			"Security":   {},
		}

		// when
		domain.ReclassifyEntriesByVerb(sections)

		// then
		assert.Empty(t, *sections["Changed"])
		assert.Len(t, *sections["Removed"], 1)
		assert.Equal(t, "- removed old feature X", (*sections["Removed"])[0])
	})

	t.Run("should move entry starting with added to Added section", func(t *testing.T) {
		t.Parallel()

		// given
		sections := map[string]*[]string{
			"Added":      {},
			"Changed":    {"- added new endpoint for users"},
			"Deprecated": {},
			"Removed":    {},
			"Fixed":      {},
			"Security":   {},
		}

		// when
		domain.ReclassifyEntriesByVerb(sections)

		// then
		assert.Empty(t, *sections["Changed"])
		assert.Len(t, *sections["Added"], 1)
	})

	t.Run("should not reclassify breaking change entries", func(t *testing.T) {
		t.Parallel()

		// given
		sections := map[string]*[]string{
			"Added":      {},
			"Changed":    {"- **BREAKING CHANGE:** removed deprecated API"},
			"Deprecated": {},
			"Removed":    {},
			"Fixed":      {},
			"Security":   {},
		}

		// when
		domain.ReclassifyEntriesByVerb(sections)

		// then
		assert.Len(t, *sections["Changed"], 1)
		assert.Empty(t, *sections["Removed"])
	})

	t.Run("should keep entry in correct section when verb matches", func(t *testing.T) {
		t.Parallel()

		// given
		sections := map[string]*[]string{
			"Added":      {"- added new feature"},
			"Changed":    {"- changed behavior"},
			"Deprecated": {},
			"Removed":    {"- removed old code"},
			"Fixed":      {"- fixed a bug"},
			"Security":   {},
		}

		// when
		domain.ReclassifyEntriesByVerb(sections)

		// then
		assert.Len(t, *sections["Added"], 1)
		assert.Len(t, *sections["Changed"], 1)
		assert.Len(t, *sections["Removed"], 1)
		assert.Len(t, *sections["Fixed"], 1)
	})
}

func TestUpdateSectionPreservesOrder(t *testing.T) {
	t.Parallel()

	t.Run("should preserve original entry order within sections", func(t *testing.T) {
		t.Parallel()

		// given
		unreleasedSection := []string{
			"## [Unreleased]",
			"### Changed",
			"- changed zebra handling logic",
			"- changed alpha sorting behavior",
			"- changed middle component rendering",
		}
		helper := domain.NewChangelog([]string{"## [1.0.0] - 2024-01-01"})
		nextVersion, _ := helper.FindLatestVersion()

		// when
		newSection, _, err := domain.UpdateSection(unreleasedSection, *nextVersion)

		// then
		require.NoError(t, err)
		joined := strings.Join(newSection, "\n")
		zebraIdx := strings.Index(joined, "zebra")
		alphaIdx := strings.Index(joined, "alpha")
		middleIdx := strings.Index(joined, "middle")
		require.GreaterOrEqual(t, zebraIdx, 0, "expected 'zebra' entry to be present in section")
		require.GreaterOrEqual(t, alphaIdx, 0, "expected 'alpha' entry to be present in section")
		require.GreaterOrEqual(t, middleIdx, 0, "expected 'middle' entry to be present in section")
		assert.Less(t, zebraIdx, alphaIdx, "zebra should appear before alpha (original order preserved)")
		assert.Less(t, alphaIdx, middleIdx, "alpha should appear before middle (original order preserved)")
	})
}

func TestReclassifyEntriesByVerbKeepsSecurityEntries(t *testing.T) {
	t.Parallel()

	for _, entry := range []string{
		"- removed every path that let an unprivileged user reach root",
		"- added a check that rejects unsigned tokens",
		"- fixed a path traversal in the archive extractor",
		"- deprecated the plaintext transport",
	} {
		t.Run("should keep entry under Security when it starts with "+strings.Fields(entry)[1], func(t *testing.T) {
			t.Parallel()

			// given
			sections := map[string]*[]string{
				"Added":      {},
				"Changed":    {},
				"Deprecated": {},
				"Removed":    {},
				"Fixed":      {},
				"Security":   {entry},
			}

			// when
			domain.ReclassifyEntriesByVerb(sections)

			// then
			assert.Equal(t, []string{entry}, *sections["Security"])
			assert.Empty(t, *sections["Added"])
			assert.Empty(t, *sections["Deprecated"])
			assert.Empty(t, *sections["Removed"])
			assert.Empty(t, *sections["Fixed"])
		})
	}

	t.Run("should still move entries of other sections when Security holds the same verb", func(t *testing.T) {
		t.Parallel()

		// given
		sections := map[string]*[]string{
			"Added":      {},
			"Changed":    {"- removed the legacy importer"},
			"Deprecated": {},
			"Removed":    {},
			"Fixed":      {},
			"Security":   {"- removed the debug endpoint that exposed credentials"},
		}

		// when
		domain.ReclassifyEntriesByVerb(sections)

		// then
		assert.Empty(t, *sections["Changed"])
		assert.Equal(t, []string{"- removed the legacy importer"}, *sections["Removed"])
		assert.Equal(t, []string{"- removed the debug endpoint that exposed credentials"}, *sections["Security"])
	})
}

func TestProcessKeepsSecurityEntries(t *testing.T) {
	t.Parallel()

	t.Run("should release a Security entry under Security when it starts with removed", func(t *testing.T) {
		t.Parallel()

		// given
		lines := []string{
			"# Changelog",
			"",
			"## [Unreleased]",
			"",
			"### Security",
			"",
			"- removed every path that let an unprivileged user reach root",
			"",
			"## [1.0.0] - 2024-01-01",
			"",
			"### Added",
			"",
			"- added the first feature",
		}

		// when
		version, content, err := domain.NewChangelog(lines).Process()

		// then
		require.NoError(t, err)
		assert.Equal(t, "1.0.1", version.String())
		joined := strings.Join(content, "\n")
		assert.Contains(t, joined, "### Security\n\n- removed every path that let an unprivileged user reach root")
		assert.NotContains(t, joined, "### Removed")
	})

	t.Run("should bump patch when a Security entry starts with added", func(t *testing.T) {
		t.Parallel()

		// given
		unreleasedSection := []string{
			"## [Unreleased]",
			"### Security",
			"- added a check that rejects unsigned tokens",
		}
		helper := domain.NewChangelog([]string{"## [1.0.0] - 2024-01-01"})
		nextVersion, _ := helper.FindLatestVersion()

		// when
		newSection, version, err := domain.UpdateSection(unreleasedSection, *nextVersion)

		// then
		require.NoError(t, err)
		assert.Equal(t, "1.0.1", version.String())
		assert.Contains(t, newSection, "### Security")
		assert.NotContains(t, newSection, "### Added")
	})

	t.Run("should keep a Security entry under Security when the first release starts with fixed", func(t *testing.T) {
		t.Parallel()

		// given
		lines := []string{
			"# Changelog",
			"",
			"## [Unreleased]",
			"",
			"### Security",
			"",
			"- fixed a path traversal in the archive extractor",
		}

		// when
		_, content, err := domain.NewChangelog(lines).ProcessNew()

		// then
		require.NoError(t, err)
		joined := strings.Join(content, "\n")
		assert.Contains(t, joined, "### Security\n\n- fixed a path traversal in the archive extractor")
		assert.NotContains(t, joined, "### Fixed")
	})
}
