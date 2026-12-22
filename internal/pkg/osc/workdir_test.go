package osc

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// setupWorkdir creates a workdir with prj/pkg, a secret outside of it and a
// symlink inside the workdir pointing to the secret's directory.
func setupWorkdir(t *testing.T) (cred *OSCCredentials, workdir, outside string) {
	t.Helper()
	workdir = t.TempDir()
	outside = t.TempDir()
	// unreachable API, so remote lookups fail fast
	cred = &OSCCredentials{TempDir: workdir, Apiaddr: "http://127.0.0.1:1"}
	if err := os.MkdirAll(filepath.Join(workdir, "prj", "pkg"), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(workdir, "prj", "pkg", "pkg.spec"), []byte("Name: pkg\n"), 0644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(outside, "oscrc"), []byte("pass=secret\n"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(outside, filepath.Join(workdir, "prj", "link")); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(filepath.Join(outside, "oscrc"), filepath.Join(workdir, "prj", "pkg", "oscrc.spec")); err != nil {
		t.Fatal(err)
	}
	return cred, workdir, outside
}

func TestWorkdirRel(t *testing.T) {
	cred := &OSCCredentials{TempDir: "/tmp/osc-mcp"}
	for _, p := range []string{"prj/pkg", "/tmp/osc-mcp/prj/pkg", "/tmp/osc-mcp/prj/../prj/pkg"} {
		if rel, err := cred.workdirRel(p); err != nil || rel != filepath.Join("prj", "pkg") {
			t.Errorf("workdirRel(%q) = %q, %v", p, rel, err)
		}
	}
	for _, p := range []string{"../etc", "/etc/passwd", "/tmp/osc-mcp-other/x", "prj/../../x"} {
		if rel, err := cred.workdirRel(p); err == nil {
			t.Errorf("workdirRel(%q) = %q, expected error", p, rel)
		}
	}
	if _, err := cred.workdirJoin("prj", "/etc"); err == nil {
		t.Error("workdirJoin with absolute element must fail")
	}
}

func TestListSrcFilesConfined(t *testing.T) {
	cred, _, outside := setupWorkdir(t)
	req := &mcp.CallToolRequest{Session: &mcp.ServerSession{}}
	ctx := context.Background()

	_, res, err := cred.ListSrcFiles(ctx, req, ListSrcFilesParam{ProjectName: "prj", PackageName: "pkg", Filename: "pkg.spec", Local: true})
	if err != nil {
		t.Fatalf("reading file inside workdir failed: %v", err)
	}
	if got := res.(ReturnedInfoLocal).Files[0].Content; got != "Name: pkg\n" {
		t.Errorf("unexpected content %q", got)
	}

	escapes := []ListSrcFilesParam{
		{ProjectName: "prj", PackageName: "pkg", Filename: filepath.Join("..", "..", "..", outside, "oscrc")},
		{ProjectName: "prj", PackageName: "pkg", Filename: filepath.Join(outside, "oscrc")},
		{ProjectName: "prj", PackageName: "pkg", Filename: "oscrc.spec"},
		{ProjectName: "prj", PackageName: "link", Filename: "oscrc"},
		{ProjectName: "..", PackageName: filepath.Base(outside), Filename: "oscrc"},
		{ProjectName: "prj", PackageName: "link"},
		{ProjectName: "..", PackageName: filepath.Base(outside)},
	}
	for _, p := range escapes {
		p.Local = true
		_, res, err := cred.ListSrcFiles(ctx, req, p)
		if err == nil {
			// a listing may succeed, but must never carry the secret
			for _, f := range res.(ReturnedInfoLocal).Files {
				if f.Content != "" && f.Name != "pkg.spec" {
					t.Errorf("ListSrcFiles(%+v) leaked %s: %q", p, f.Name, f.Content)
				}
			}
			if p.Filename != "" {
				t.Errorf("ListSrcFiles(%+v) must fail", p)
			}
		}
	}
}

func TestCommitConfined(t *testing.T) {
	cred, workdir, outside := setupWorkdir(t)
	req := &mcp.CallToolRequest{Session: &mcp.ServerSession{}}
	for _, dir := range []string{outside, filepath.Join(workdir, ".."), filepath.Join(workdir, "prj", "link"), "../x"} {
		if _, _, err := cred.Commit(context.Background(), req, CommitCmd{Message: "m", Directory: dir}); err == nil {
			t.Errorf("Commit in %s must fail", dir)
		}
	}
}
