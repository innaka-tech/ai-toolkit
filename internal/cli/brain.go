package cli

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/spf13/cobra"

	"github.com/innaka-tech/ai-toolkit/v2/internal/apperr"
	"github.com/innaka-tech/ai-toolkit/v2/internal/brain"
	"github.com/innaka-tech/ai-toolkit/v2/internal/project"
)

func (a *app) brainCmd() *cobra.Command {
	c := &cobra.Command{Use: "brain", Short: "2nd brain: copy verified lessons, decisions and rules to your Markdown vault, and recall related notes",
		Long: "aitk keeps a person's Markdown vault (Memora, Obsidian, Logseq, Foam, or a plain folder) filled with what this\n" +
			"project verified: lessons, decided ADRs, conventions and standards, finished sessions by month, open blockers, goals,\n" +
			"releases, incidents (failed post-deploy checks), and an index, below <vault>/aitk/Projects/<project>/.\n" +
			"The repository stays the source of truth; nothing is read back into it.\n" +
			"The project owner opts in with [brain] enabled = true in aitk.toml; each person connects their own vault once with\n" +
			"aitk brain connect <folder>. aitk close then syncs on its own, and aitk brief shows related notes from other\n" +
			"projects and from vault folders you opted in; task start, adr new and a check\n" +
			"that keeps failing show them too. See docs/how-to/brain.md."}

	var folders []string
	connect := &cobra.Command{Use: "connect [vault folder]", Short: "Connect your vault (per person, stored outside the repository)", Args: cobra.MaximumNArgs(1)}
	var server string
	connect.Flags().StringVar(&server, "mcp", "", "MCP server that serves the vault: where aitk cannot reach the folder, the brief asks the agent to search it (\"\" forgets it)")
	connect.Flags().StringArrayVar(&folders, "recall-folder", nil, "vault folder whose hand-written notes the brief may recall (repeatable)")
	var clear bool
	connect.Flags().BoolVar(&clear, "clear-recall-folders", false, "forget the saved recall folders")
	connect.MarkFlagsMutuallyExclusive("recall-folder", "clear-recall-folders")
	connect.RunE = a.wrap(func(_ *cobra.Command, args []string) (*result, error) {
		root := ""
		p, perr := a.open()
		if perr == nil {
			root = p.Root
		}
		setMCP := connect.Flags().Changed("mcp")
		if setMCP && server != "" && !brain.ValidMCP(server) {
			return nil, apperr.Usage("--mcp takes an MCP server name: letters, digits, . _ - (got %q)", server)
		}
		if len(args) == 0 {
			if !setMCP || len(folders) > 0 || clear {
				return nil, apperr.Usage("give the vault folder, or --mcp <server> alone")
			}
			saved, err := brain.LoadSaved()
			if err != nil {
				return nil, err // nothing else was given to replace it with
			}
			saved.MCP = server
			path, err := brain.SavePersonal(saved)
			if err != nil {
				return nil, err
			}
			h := "vault MCP server: " + orElse(server, "none") + "\nsettings: " + path
			return &result{data: map[string]any{"dir": saved.Dir, "recall_folders": saved.RecallFolders, "mcp": server, "settings": path}, human: h}, nil
		}
		arg := strings.TrimSpace(args[0])
		dir := arg // "~" is expanded later; a relative folder is read from -C, like other paths
		if !strings.HasPrefix(arg, "~") && !filepath.IsAbs(arg) {
			dir = filepath.Join(a.cwd(), arg)
		}
		resolved, err := brain.Validate(dir, root)
		if err != nil {
			return nil, err
		}
		for _, f := range folders {
			if !brain.ValidFolder(f) {
				return nil, apperr.Usage("--recall-folder takes a folder inside the vault other than the vault itself or aitk/, e.g. Runbooks (got %q)", f)
			}
		}
		var warns []string
		// Connecting the same vault again keeps its recall folders unless told otherwise. A broken
		// settings file is replaced: that is what connect is the fix for.
		saved, err := brain.LoadSaved()
		if err != nil {
			warns = append(warns, "the old settings could not be read and are replaced (recall folders included): "+err.Error())
		} else if len(folders) == 0 && !clear && brain.SameFolder(saved.Dir, resolved) {
			folders = saved.RecallFolders
		}
		if !setMCP {
			server = saved.MCP
		}
		path, err := brain.SavePersonal(brain.Personal{Dir: resolved, RecallFolders: folders, MCP: server})
		if err != nil {
			return nil, err
		}
		h := "connected " + resolved + "\nsettings: " + path
		if len(folders) > 0 {
			h += "\nrecall folders: " + strings.Join(folders, ", ")
		}
		if env := strings.TrimSpace(os.Getenv("AITK_BRAIN_DIR")); env != "" {
			if !brain.SameFolder(env, resolved) {
				warns = append(warns, "AITK_BRAIN_DIR is set, so aitk uses "+env+" here, not the vault you just saved")
			} else if len(folders) > 0 {
				warns = append(warns, "the saved recall folders are not read while AITK_BRAIN_DIR is set")
			}
		}
		if perr == nil && !p.Config.BrainEnabled() {
			warns = append(warns, "this project has not opted in: add [brain] enabled = true to aitk.toml")
		}
		if perr == nil && p.Config.BrainEnabled() {
			h += "\nnext: aitk brain sync"
		}
		return &result{data: map[string]any{"dir": resolved, "recall_folders": folders, "mcp": server, "settings": path}, human: h, warnings: warns}, nil
	})

	status := &cobra.Command{Use: "status", Short: "Show whether this project syncs to your vault, and where", Args: cobra.NoArgs}
	status.RunE = a.wrap(func(*cobra.Command, []string) (*result, error) {
		p, err := a.open()
		if err != nil {
			return nil, err
		}
		pc, perr := brain.LoadPersonal()
		data := map[string]any{"enabled": p.Config.BrainEnabled(), "visibility": p.Config.BrainVisibility(), "recall": p.Config.BrainRecall(), "settings": brain.ConfigPath(), "dir": pc.Dir, "recall_folders": pc.RecallFolders, "mcp": pc.MCP}
		var b strings.Builder
		fmt.Fprintf(&b, "project: %s (visibility %s, recall %d)\n", onOff(p.Config.BrainEnabled()), p.Config.BrainVisibility(), p.Config.BrainRecall())
		fmt.Fprintf(&b, "vault:   %s\n", orElse(pc.Dir, "not connected (aitk brain connect <folder>)"))
		if len(pc.RecallFolders) > 0 {
			fmt.Fprintf(&b, "recall:  %s\n", strings.Join(pc.RecallFolders, ", "))
		}
		if pc.MCP != "" {
			fmt.Fprintf(&b, "mcp:     %s (the agent searches it where the folder is not reachable)\n", pc.MCP)
		}
		v, err := brain.Open(p)
		switch {
		case perr != nil:
			data["problem"] = perr.Error()
			fmt.Fprintf(&b, "problem: %v", perr)
		case err != nil:
			data["problem"] = err.Error()
			fmt.Fprintf(&b, "state:   %v", err)
		default:
			r, err := brain.Sync(p, v, true)
			if err != nil {
				data["problem"] = err.Error()
				fmt.Fprintf(&b, "folder:  %s\nproblem: %v", v.ProjectDir(), err)
				return &result{data: data, human: b.String()}, nil
			}
			data["project_dir"], data["pending"], data["conflicts"], data["withheld"] = v.ProjectDir(), len(r.Written)+len(r.Archived), r.Conflicts, r.Withheld
			fmt.Fprintf(&b, "folder:  %s\nstate:   %d notes up to date, %d to write or archive", v.ProjectDir(), r.Unchanged, len(r.Written)+len(r.Archived))
			for _, c := range r.Conflicts {
				fmt.Fprintf(&b, "\nedited by hand (no longer updated): %s", c)
			}
			for _, w := range r.Withheld {
				fmt.Fprintf(&b, "\nwithheld (secret-like text): %s", w)
			}
			for _, e := range r.Elsewhere {
				fmt.Fprintf(&b, "\nalso holds notes from this repository's history: %s (an old copy after a rename, or a project from the same starter: set [brain] id in each to tell them apart)", e)
			}
			if r.Kept > 0 {
				fmt.Fprintf(&b, "\nnot archived: %d (only the default branch archives notes)", r.Kept)
			}
			data["elsewhere"] = r.Elsewhere
		}
		return &result{data: data, human: b.String()}, nil
	})

	var dry bool
	sync := &cobra.Command{Use: "sync", Short: "Write what this project verified to your vault (aitk close does this on its own)", Args: cobra.NoArgs}
	sync.Flags().BoolVar(&dry, "dry-run", false, "show what would change")
	sync.RunE = a.wrap(func(*cobra.Command, []string) (*result, error) {
		p, v, err := a.openBrain()
		if err != nil {
			return nil, err
		}
		r, err := brain.Sync(p, v, dry)
		if err != nil {
			return nil, err
		}
		verb := "wrote"
		if dry {
			verb = "would write"
		}
		var b strings.Builder
		fmt.Fprintf(&b, "%s %d, archived %d, %d unchanged in %s", verb, len(r.Written), len(r.Archived), r.Unchanged, r.Dir)
		for _, m := range r.Moved {
			fmt.Fprintf(&b, "\nmoved %s", m)
		}
		var warns []string
		for _, c := range r.Conflicts {
			warns = append(warns, "edited by hand, not updated: "+c)
		}
		for _, w := range r.Withheld {
			warns = append(warns, "withheld for secret-like text: "+w)
		}
		for _, e := range r.Elsewhere {
			warns = append(warns, "also holds notes from this repository's history: "+e+" (an old copy after a rename, or a project from the same starter: set [brain] id in each to tell them apart)")
		}
		return &result{data: r, human: b.String(), warnings: warns}, nil
	})

	var limit int
	recall := &cobra.Command{Use: `recall "<query>"`, Short: "Search your vault: notes from other projects and the folders you opted in", Args: cobra.ExactArgs(1)}
	recall.Flags().IntVar(&limit, "limit", 10, "max results")
	recall.RunE = a.wrap(func(_ *cobra.Command, args []string) (*result, error) {
		_, v, err := a.openBrain()
		if err != nil {
			return nil, err
		}
		hits := brain.Recall(v, args[0], limit)
		if hits == nil {
			hits = []brain.Recalled{}
		}
		var b strings.Builder
		for _, h := range hits {
			fmt.Fprintf(&b, "- [%s · %s] %s: %s (%s)\n", h.Type, h.From, h.Title, h.Snippet, h.Path)
		}
		if len(hits) == 0 {
			b.WriteString("no matches")
		}
		return &result{data: hits, human: strings.TrimRight(b.String(), "\n")}, nil
	})
	c.AddCommand(connect, status, sync, recall)
	return c
}

func (a *app) openBrain() (*project.Project, *brain.Vault, error) {
	p, err := a.open()
	if err != nil {
		return nil, nil, err
	}
	v, err := brain.Open(p)
	return p, v, err
}

func onOff(b bool) string {
	if b {
		return "on"
	}
	return "off ([brain] enabled = true in aitk.toml)"
}

func orElse(s, d string) string {
	if s == "" {
		return d
	}
	return s
}
