package scan

import (
	"os"
	"path/filepath"
	"testing"
)

func TestDeletedDesktopShortcutDisappears(t *testing.T) {
	dir := t.TempDir()
	exe := filepath.Join(dir, "quest.exe")
	if err := os.WriteFile(exe, []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	lnk := filepath.Join(dir, "Карманный квест.lnk")
	if err := os.WriteFile(lnk, writeTestLnk(exe, dir), 0o644); err != nil {
		t.Fatal(err)
	}
	first := Collect(Input{Desktop: dir})
	if len(first.Games) != 1 || first.Games[0].Name != "Карманный квест" {
		t.Fatalf("expected the desktop shortcut, got %+v", first.Games)
	}
	if err := os.Remove(lnk); err != nil {
		t.Fatal(err)
	}
	second := Collect(Input{Desktop: dir})
	if len(second.Games) != 0 {
		t.Fatalf("deleted shortcut still listed: %+v", second.Games)
	}
}

func TestSteamUpdateFlagAndMissingClient(t *testing.T) {
	root := t.TempDir()
	if err := os.WriteFile(filepath.Join(root, "steam.exe"), []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	apps := filepath.Join(root, "steamapps")
	install := filepath.Join(apps, "common", "Game")
	if err := os.MkdirAll(install, 0o755); err != nil {
		t.Fatal(err)
	}
	manifest := `"AppState"
{
  "appid" "424242"
  "name" "Северный предел"
  "StateFlags" "4"
  "installdir" "Game"
}
`
	if err := os.WriteFile(filepath.Join(apps, "appmanifest_424242.acf"), []byte(manifest), 0o644); err != nil {
		t.Fatal(err)
	}
	updDir := filepath.Join(apps, "common", "Harbor")
	if err := os.MkdirAll(updDir, 0o755); err != nil {
		t.Fatal(err)
	}
	upd := `"AppState"
{
  "appid" "7"
  "name" "Тихая гавань"
  "StateFlags" "6"
  "installdir" "Harbor"
}
`
	if err := os.WriteFile(filepath.Join(apps, "appmanifest_7.acf"), []byte(upd), 0o644); err != nil {
		t.Fatal(err)
	}
	tool := `"AppState" { "appid" "228980" "name" "Steamworks Common Redistributables" "StateFlags" "4" "installdir" "Steamworks" }`
	if err := os.WriteFile(filepath.Join(apps, "appmanifest_228980.acf"), []byte(tool), 0o644); err != nil {
		t.Fatal(err)
	}
	got := Collect(Input{SteamRoots: []string{root}, CheckSteam: true})
	if len(got.Notices) != 0 {
		t.Fatal(got.Notices)
	}
	if len(got.Games) != 2 {
		t.Fatalf("games: %+v", got.Games)
	}
	byName := map[string]Game{}
	for _, g := range got.Games {
		byName[g.Name] = g
	}
	if byName["Северный предел"].NeedsUpdate {
		t.Fatal("fully installed game marked for update")
	}
	if !byName["Тихая гавань"].NeedsUpdate {
		t.Fatal("expected update flag")
	}
	if byName["Северный предел"].Launch.URI != "steam://run/424242" {
		t.Fatal(byName["Северный предел"].Launch.URI)
	}

	empty := Collect(Input{CheckSteam: true})
	if len(empty.Games) != 0 || len(empty.Notices) != 1 {
		t.Fatalf("missing steam: %+v", empty)
	}
}

func TestShortcutInsideSteamIsDropped(t *testing.T) {
	root := t.TempDir()
	install := filepath.Join(root, "steamapps", "common", "Game")
	if err := os.MkdirAll(install, 0o755); err != nil {
		t.Fatal(err)
	}
	manifest := `"AppState" { "appid" "1" "name" "Игра" "StateFlags" "4" "installdir" "Game" }`
	if err := os.WriteFile(filepath.Join(root, "steamapps", "appmanifest_1.acf"), []byte(manifest), 0o644); err != nil {
		t.Fatal(err)
	}
	exe := filepath.Join(install, "game.exe")
	if err := os.WriteFile(exe, []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	desktop := t.TempDir()
	if err := os.WriteFile(filepath.Join(desktop, "Игра.lnk"), writeTestLnk(exe, install), 0o644); err != nil {
		t.Fatal(err)
	}
	got := Collect(Input{SteamRoots: []string{root}, Desktop: desktop})
	if len(got.Games) != 1 || got.Games[0].Source != SourceSteam {
		t.Fatalf("shortcut duplicated a steam game: %+v", got.Games)
	}
}

func TestEpicSkipsDLC(t *testing.T) {
	root := t.TempDir()
	manifests := filepath.Join(root, "Manifests")
	install := filepath.Join(root, "game")
	if err := os.MkdirAll(manifests, 0o755); err != nil || os.MkdirAll(install, 0o755) != nil {
		t.Fatal("mkdir")
	}
	base := `{"DisplayName":"Медный город","InstallLocation":"` + jsonEscape(install) + `","LaunchExecutable":"Game.exe","AppName":"Medny","CatalogNamespace":"demo","CatalogItemId":"item","bIsApplication":true}`
	dlc := `{"DisplayName":"Саундтрек","InstallLocation":"` + jsonEscape(install) + `","LaunchExecutable":"Game.exe","AppName":"DLC","MainGameAppName":"Medny","bIsApplication":true}`
	if err := os.WriteFile(filepath.Join(manifests, "base.item"), []byte(base), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(manifests, "dlc.item"), []byte(dlc), 0o644); err != nil {
		t.Fatal(err)
	}
	got := Collect(Input{EpicDataDirs: []string{root}})
	if len(got.Games) != 1 || got.Games[0].Name != "Медный город" {
		t.Fatalf("%+v", got.Games)
	}
}

func jsonEscape(s string) string {
	out := ""
	for _, r := range s {
		if r == '\\' {
			out += `\\`
		} else {
			out += string(r)
		}
	}
	return out
}
