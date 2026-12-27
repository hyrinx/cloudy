package app

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/nya-owo/cloudy/internal/music"
	"github.com/nya-owo/cloudy/internal/player"
	"github.com/nya-owo/cloudy/internal/store/legacy"
)

// Autoplay continues a restored song from its saved position, and only when enabled.
func TestAutoplayContinuesRestoredSession(t *testing.T) {
	for _, on := range []bool{false, true} {
		t.Run(map[bool]string{false: "off", true: "on"}[on], func(t *testing.T) {
			path := isolateSessionPath(t)
			track := fixtureTrack(-1, music.Track{Duration: 200000, LocalPath: filepath.Join(t.TempDir(), "saved.mp3")})
			b, err := json.Marshal(playbackSession{
				Session: player.Session{Order: []int{0}, Position: 23000},
				Queue:   []legacy.Saved{saved(track)},
			})
			if err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(path, b, 0o600); err != nil {
				t.Fatal(err)
			}

			a := newTestApp()
			a.settings = defaultSettings()
			a.settings.Autoplay = on
			a.restoreSession()

			if cur := a.pl.Current(); cur == nil || cur.Ref() != track.Ref() {
				t.Fatalf("restored current = %v, want %v", cur, track)
			}
			if got := a.pl.Position(); got != 23*time.Second {
				t.Fatalf("restored position = %v, want 23s", got)
			}
			if got := a.pl.Playing(); got != on {
				t.Fatalf("playing = %v with autoplay %v", got, on)
			}
		})
	}
}

// Autoplay has nothing to start when this is the first run.
func TestAutoplayWithoutSavedSession(t *testing.T) {
	isolateSessionPath(t)
	a := newTestApp()
	a.settings = defaultSettings()
	a.settings.Autoplay = true
	a.restoreSession()
	if a.pl.Current() != nil || a.pl.Playing() {
		t.Fatalf("started %v (playing=%v) without a saved session", a.pl.Current(), a.pl.Playing())
	}
}

// Turning autoplay on lasts for the next launch and does not start the song playing now.
func TestAutoplaySettingWaitsForNextLaunch(t *testing.T) {
	a := newTestApp()
	a.settings = defaultSettings()
	a.settings.path = filepath.Join(t.TempDir(), "settings.json")
	track := fixtureTrack(-1, music.Track{Duration: 200000, LocalPath: filepath.Join(t.TempDir(), "paused.mp3")})
	if !a.pl.Restore(player.Session{Queue: []music.Track{track}, Order: []int{0}}) {
		t.Fatal("could not prepare a paused song")
	}
	a.settingsView.open, a.settingsView.tab, a.settingsView.query = true, settingsPlayback, "启动时自动播放"
	tt := ui.NewTester(a.view, 1000, 760)
	tt.SetPreferences(ui.Preferences{ReduceMotion: true})
	tt.Frame()
	if err := tt.Click("启动时自动播放"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if !a.settings.Autoplay || !loadSettingsFrom(a.settings.path).Autoplay {
		t.Fatal("turning autoplay on was not kept")
	}
	if a.pl.Playing() {
		t.Fatal("turning autoplay on started the paused song")
	}
}
