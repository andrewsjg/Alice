package whdload

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// The first run downloads WHDLoad and the RTBs (here from a local server
// with the same archives) and prepares a game folder: the slave and
// options from its icon, the kickstart images named for WHDLoad, the
// Startup-Sequence.
func TestPrepareDownloads(t *testing.T) {
	usr, rtb := "../../WHDLoad/WHDLoad_usr.lha", "../../WHDLoad/skick346.lha"
	for _, f := range []string{usr, rtb} {
		if _, err := os.Stat(f); err != nil {
			t.Skip(err)
		}
	}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/WHDLoad_usr.lha":
			http.ServeFile(w, r, usr)
		case "/skick346.lha":
			http.ServeFile(w, r, rtb)
		default:
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()
	WHDLoadURL, RTBURL = srv.URL+"/WHDLoad_usr.lha", srv.URL+"/skick346.lha"

	// A game folder as packs have them: the slave and its icon in a folder.
	game := filepath.Join(t.TempDir(), "SDI")
	os.MkdirAll(filepath.Join(game, "SDI"), 0o755)
	os.WriteFile(filepath.Join(game, "SDI", "SDI.slave"), []byte("slave"), 0o644)
	icon, err := os.ReadFile("../../WHDLoad/installs/x/SDI/SDIHD/SDI.colicon")
	if err != nil {
		t.Skip(err)
	}
	os.WriteFile(filepath.Join(game, "SDI", "SDI.info"), icon, 0o644)

	home := t.TempDir()
	var log []string
	g, err := Prepare(home, game, []string{"../../ROMS/Kick13.rom", "../../ROMS/kick32a1200.rom"},
		func(f string, a ...any) { log = append(log, f) })
	if err != nil {
		t.Fatal(err)
	}
	if len(log) != 2 {
		t.Errorf("log %q: want the two downloads", log)
	}
	if _, err := os.Stat(filepath.Join(home, "WHDLoad")); err != nil {
		t.Error("WHDLoad wasn't kept")
	}
	if _, err := os.Stat(filepath.Join(g.Boot, "Devs", "Kickstarts", "kick34005.A500.RTB")); err != nil {
		t.Error("no RTB in the boot folder")
	}
	if g.Path != "SDI" || g.Slave != "SDI.slave" || strings.Join(g.Args, " ") != "Preload" {
		t.Errorf("path %q slave %q args %q", g.Path, g.Slave, g.Args)
	}
	if strings.Join(g.Kicks, ",") != "kick34005.A500" {
		t.Errorf("kickstarts %v: want only the 1.3 image (3.2 isn't one WHDLoad emulates)", g.Kicks)
	}
	ss, _ := os.ReadFile(filepath.Join(g.Boot, "S", "Startup-Sequence"))
	if want := "CD \"Game:SDI\"\nC:WHDLoad SLAVE=\"SDI.slave\" Preload\n"; !strings.HasPrefix(string(ss), want) {
		t.Errorf("Startup-Sequence %q, want %q", ss, want)
	}

	// A second run downloads nothing.
	log = nil
	if _, err := Prepare(home, game, nil, func(f string, a ...any) { log = append(log, f) }); err != nil || len(log) != 0 {
		t.Errorf("second run: %v, log %q", err, log)
	}
}

// A game given as an archive is unpacked once into games/, where its
// files stay. An install package from whdload.de (the slave and its
// Install script, without the game's files) is unpacked but refused,
// saying what it is.
func TestPrepareArchive(t *testing.T) {
	archives, _ := filepath.Glob("../../WHDLoad/installs/*.lha")
	if len(archives) == 0 {
		t.Skip("no install archives")
	}
	home := t.TempDir()
	os.WriteFile(filepath.Join(home, "WHDLoad"), []byte("whdload"), 0o644)
	os.MkdirAll(filepath.Join(home, "Kickstarts"), 0o755)
	os.WriteFile(filepath.Join(home, "Kickstarts", "kick34005.A500.RTB"), []byte("rtb"), 0o644)
	for _, a := range archives {
		_, err := Prepare(home, a, nil, t.Logf)
		if err == nil || !strings.Contains(err.Error(), "installer") {
			t.Errorf("%s: %v, want it refused as an installer", filepath.Base(a), err)
		}
	}

	// Installed, with the game's files beside the slave: it runs, and the
	// next run uses what was unpacked.
	sdi := filepath.Join(home, "games", "SDI", "SDIHD")
	os.MkdirAll(filepath.Join(sdi, "data"), 0o755)
	os.WriteFile(filepath.Join(sdi, "data", "prog"), []byte("game"), 0o644)
	g, err := Prepare(home, "../../WHDLoad/installs/SDI.lha", nil, t.Logf)
	if err != nil {
		t.Fatal(err)
	}
	if g.Dir != filepath.Join(home, "games", "SDI") || g.Path != "SDIHD" || g.Slave != "SDI.slave" {
		t.Errorf("dir %q path %q slave %q", g.Dir, g.Path, g.Slave)
	}
	if b, _ := os.ReadFile(filepath.Join(sdi, "data", "prog")); string(b) != "game" {
		t.Error("the second run unpacked the archive again over the game's files")
	}
}

// With Supplied set (the iPad), WHDLoad and the RTBs come from the user's
// archives, and nothing is ever downloaded.
func TestSuppliedArchives(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		t.Errorf("downloaded %s", r.URL.Path)
		http.NotFound(w, r)
	}))
	defer srv.Close()
	oldW, oldR := WHDLoadURL, RTBURL
	WHDLoadURL, RTBURL, Supplied = srv.URL+"/WHDLoad_usr.lha", srv.URL+"/skick346.lha", t.TempDir()
	defer func() { WHDLoadURL, RTBURL, Supplied = oldW, oldR, "" }()

	home := t.TempDir()
	quiet := func(string, ...any) {}
	if err := ensureWHDLoad(home, quiet); err == nil || !strings.Contains(err.Error(), "WHDLoad_usr.lha") {
		t.Errorf("no archives: %v, want an error naming WHDLoad_usr.lha", err)
	}
	if Installed(home) {
		t.Error("installed without its archive")
	}
	if HaveTables(home) {
		t.Error("relocation tables without their archive")
	}

	for from, to := range map[string]string{"WHDLoad_usr.lha": "whdload_usr.LHA", "skick346.lha": "skick346.lha"} {
		b, err := os.ReadFile("../../WHDLoad/" + from)
		if err != nil {
			t.Skip(err)
		}
		if err := os.WriteFile(filepath.Join(Supplied, to), b, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	if !Installed(home) {
		t.Error("the user's archive doesn't count as installed")
	}
	if !HaveTables(home) {
		t.Error("the user's skick346.lha doesn't count as having the tables")
	}
	if err := ensureWHDLoad(home, quiet); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(home, "WHDLoad")); err != nil {
		t.Error("WHDLoad wasn't unpacked")
	}
	if rtbs, _ := filepath.Glob(filepath.Join(home, "Kickstarts", "*.RTB")); len(rtbs) == 0 {
		t.Error("no RTBs were unpacked")
	}
}
