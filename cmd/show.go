package cmd

import (
	"fmt"
	"os"

	"github.com/charmbracelet/lipgloss"
	"github.com/drolosoft/cmux-resurrect/internal/model"
	"github.com/spf13/cobra"
)

var showRaw bool

// showIndent is the left margin of every workspace block in `crex show`.
const showIndent = "   "

// showGroupIndent is the extra margin of a workspace inside a group, enough
// to read it as nested under the header without wasting width.
const showGroupIndent = "  "

var showCmd = &cobra.Command{
	Use:   "show <name>",
	Short: "Show details of a saved layout",
	Args:  cobra.ExactArgs(1),
	RunE:  runShow,
}

func init() {
	showCmd.Flags().BoolVar(&showRaw, "raw", false, "show raw TOML content")
	showCmd.ValidArgsFunction = completeLayoutNames
	rootCmd.AddCommand(showCmd)
}

func runShow(cmd *cobra.Command, args []string) error {
	name := args[0]
	store, err := newStore()
	if err != nil {
		return err
	}

	o := newWF(cmd.OutOrStdout())

	if showRaw {
		data, err := os.ReadFile(store.Path(name))
		if err != nil {
			return fmt.Errorf("layout %q not found", name)
		}
		o.f("%s", string(data))
		return nil
	}

	layout, err := store.Load(name)
	if err != nil {
		return err
	}

	// Header
	o.f("\n%s\n", headingStyle.Render("📦 "+layout.Name))
	if layout.Description != "" {
		o.f("   %s\n", dimStyle.Render(layout.Description))
	}
	saved := layout.SavedAt.Local().Format("Jan 02, 2006 15:04")
	o.f("   %s\n", dimStyle.Render(fmt.Sprintf("Saved %s · %d %s", saved, len(layout.Workspaces), unitName(len(layout.Workspaces)))))
	o.ln()

	// Workspaces sit under their group headers like in the cmux sidebar; a
	// layout without groups comes back as one loose section, printed exactly
	// as before groups existed.
	for _, section := range layout.Sections() {
		indent := showIndent
		if section.Group != nil {
			o.f("%s%s\n", showIndent, showGroupHeader(*section.Group))
			indent = showIndent + showGroupIndent
		}

		for _, position := range section.Members {
			showWorkspace(o, layout.Workspaces[position], indent, section.IsAnchor(position))
		}
	}

	return nil
}

// showWorkspace prints one workspace block: title and badges, description,
// cwd and the pane tree. indent is today's three spaces for loose workspaces
// and one level deeper for group members, so a layout without groups prints
// byte for byte what it printed before. isAnchor tags the workspace that is
// its group's header in cmux, whose own title often differs from the group
// name ("Group 7" heading "🎮 Cmux").
func showWorkspace(o wf, ws model.Workspace, indent string, isAnchor bool) {
	// Workspace title with badges
	title := greenStyle.Render(ws.Title)
	badges := ""

	// An anchor the group header already names prints as "(anchor)", the
	// way save and restore list it; one the user titled keeps its title.
	if isAnchor && model.AnchorShownAsGroup(ws.Title, ws.Group) {
		title = dimStyle.Render("(anchor)")
	} else if isAnchor {
		badges += " " + dimStyle.Render("anchor")
	}
	if ws.Pinned {
		badges += " " + cyanStyle.Render("📌")
	}
	if ws.Active {
		badges += " " + yellowStyle.Render("◀ active")
	}
	o.f("%s%s%s\n", indent, title, badges)
	if ws.Description != "" {
		o.f("%s%s\n", indent, dimStyle.Render(ws.Description))
	}

	// CWD
	o.f("%s%s\n", indent, dimStyle.Render("cwd "+ws.CWD))

	// Panes as a tree
	for i, p := range ws.Panes {
		isLast := i == len(ws.Panes)-1
		prefix := "├──"
		if isLast {
			prefix = "└──"
		}
		prefix = dimStyle.Render(prefix)

		// Build pane description
		var desc string
		if p.Split != "" {
			desc = magentaStyle.Render("→"+p.Split) + " "
		}

		// A pane with one unnamed tab prints on one line, as it always did;
		// otherwise every tab gets its own block under the pane.
		tabs := paneTabs(p)
		if len(tabs) == 1 && tabs[0].Name == "" {
			desc += tabDesc(tabs[0], 50)
			if p.Focus {
				desc += " " + yellowStyle.Render("★")
			}
			o.f("%s%s %s\n", indent, prefix, desc)
			continue
		}

		count := fmt.Sprintf("%d tabs", len(tabs))
		if len(tabs) == 1 {
			count = "1 tab"
		}
		desc += dimStyle.Render(count)
		if p.Focus {
			desc += " " + yellowStyle.Render("★")
		}
		o.f("%s%s %s\n", indent, prefix, desc)

		under := indent + dimStyle.Render("│   ")
		if isLast {
			under = indent + "    "
		}
		showTabs(o, tabs, under)
	}
	o.ln()
}

// paneTabs returns every tab of a pane in order: the first one lives in the
// pane's own fields, the rest in Surfaces.
func paneTabs(p model.Pane) []model.Surface {
	first := model.Surface{Type: p.Type, Name: p.Name, Command: p.Command, CWD: p.CWD, URL: p.URL}
	return append([]model.Surface{first}, p.Surfaces...)
}

// showTabs prints one block per tab: its name, the folder it reopens in and
// what runs there, so a restore can be checked tab by tab before it happens.
func showTabs(o wf, tabs []model.Surface, indent string) {
	for i, tab := range tabs {
		isLast := i == len(tabs)-1
		branch, under := "├──", "│   "
		if isLast {
			branch, under = "└──", "    "
		}

		name := greenStyle.Render(tab.Name)
		if tab.Name == "" {
			name = dimStyle.Render(fmt.Sprintf("tab %d", i+1))
		}
		if tab.Focus {
			name += " " + yellowStyle.Render("★")
		}
		o.f("%s%s %s\n", indent, dimStyle.Render(branch), name)

		nested := indent + dimStyle.Render(under)
		if tab.CWD != "" {
			o.f("%s%s\n", nested, dimStyle.Render("cwd "+tab.CWD))
		}
		o.f("%s%s %s\n", nested, dimStyle.Render("└──"), tabDesc(tab, 80))
	}
}

// tabDesc says what a tab runs: its page for a browser, its command, or a
// plain shell, cut to limit characters. A tab block has room for a whole
// "claude --resume <id>", so the id can be copied from it.
func tabDesc(tab model.Surface, limit int) string {
	switch {
	case tab.Type == "browser":
		url := tab.URL
		if len(url) > limit {
			url = url[:limit-3] + "..."
		}
		if url != "" {
			return cyanStyle.Render("🌐 " + url)
		}
		return dimStyle.Render("🌐 browser")
	case tab.Command != "":
		cmd := tab.Command
		if len(cmd) > limit {
			cmd = cmd[:limit-3] + "..."
		}
		return cyanStyle.Render(cmd)
	default:
		return dimStyle.Render("shell")
	}
}

// showGroupHeader renders a group's header line: its name and the same
// badges the TUI uses, pinned, collapsed, colour and icon. `crex show`,
// `crex now`, `crex save` and `crex restore` all print it.
func showGroupHeader(group model.Group) string {
	header := groupStyle.Render(group.Name)
	if group.Pinned {
		header += " " + cyanStyle.Render("📌")
	}
	if group.Collapsed {
		header += " " + dimStyle.Render("▸ collapsed")
	}

	// The swatch is painted in the group's own colour; the hex code next to
	// it keeps the colour readable where the terminal shows no colour.
	if group.Color != "" {
		swatch := lipgloss.NewStyle().Foreground(lipgloss.Color(group.Color)).Render("■")
		header += " " + swatch + " " + dimStyle.Render(group.Color)
	}

	// The icon is an SF Symbol name, which a terminal cannot draw, so it is
	// spelled out.
	if group.Icon != "" {
		header += " " + dimStyle.Render("icon "+group.Icon)
	}

	return header
}
