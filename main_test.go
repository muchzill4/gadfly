package main_test

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func TestList(t *testing.T) {
	bin := buildCLI(t)

	t.Run("signals a missing store without creating one", func(t *testing.T) {
		dir := t.TempDir()
		runCLI := newCLIRunner(bin, dir)

		got, err := runCLI("list")

		var exitErr *exec.ExitError
		if !errors.As(err, &exitErr) || exitErr.ExitCode() != 1 {
			t.Fatalf("list with no store: output %q, error %v; want exit 1", got, err)
		}
		want := "gadfly: notes file not found: gadfly.json\n"
		if got != want {
			t.Fatalf("list output = %q, want %q", got, want)
		}
		if _, err := os.Stat(filepath.Join(dir, "gadfly.json")); !errors.Is(err, os.ErrNotExist) {
			t.Fatalf("stat after list = %v, want no store file", err)
		}
	})

	t.Run("fails for a malformed store", func(t *testing.T) {
		dir := t.TempDir()
		runCLI := newCLIRunner(bin, dir)
		writeSource(t, filepath.Join(dir, "gadfly.json"), "{")

		got, err := runCLI("list")

		var exitErr *exec.ExitError
		if !errors.As(err, &exitErr) || exitErr.ExitCode() != 1 {
			t.Fatalf("list with a malformed store: output %q, error %v; want exit 1", got, err)
		}
		if !strings.HasPrefix(got, "gadfly: invalid JSON store gadfly.json: ") {
			t.Fatalf("list output = %q, want an invalid JSON error", got)
		}
	})

	t.Run("succeeds silently for an empty store", func(t *testing.T) {
		dir := t.TempDir()
		runCLI := newCLIRunner(bin, dir)
		writeSource(t, filepath.Join(dir, "gadfly.json"), `{"format":"kib-v1","notes":[]}`)

		got, err := runCLI("list")
		if err != nil {
			t.Fatal(err)
		}
		if got != "" {
			t.Fatalf("list with an empty store: output %q, want no output", got)
		}
	})

	t.Run("lists a new annotation as current", func(t *testing.T) {
		dir := t.TempDir()
		runCLI := newCLIRunner(bin, dir)
		source := filepath.Join(dir, "springfield.txt")
		writeSource(t, source, `Homer opens the donut box.
D'oh!
Someone left only crumbs.
`)
		output, err := runCLI("add", "springfield.txt:2-3", "Find the donut thief")
		if err != nil {
			t.Fatal(err)
		}
		id := strings.TrimSpace(output)
		if id == "" {
			t.Fatal("add did not print an ID")
		}

		got, err := runCLI("list")
		if err != nil {
			t.Fatal(err)
		}

		want := fmt.Sprintf(`springfield.txt:2-3  [current]  %s
  Find the donut thief
`, id)
		if got != want {
			t.Fatalf("list output = %q, want %q", got, want)
		}
	})

	t.Run("marks an entry stale when the annotated lines change", func(t *testing.T) {
		dir := t.TempDir()
		runCLI := newCLIRunner(bin, dir)
		source := filepath.Join(dir, "dagobah.txt")
		writeSource(t, source, `Luke points at the swamp.
Do or do not. There is no try.
The X-wing begins to rise.
R2 whistles.
`)
		output, err := runCLI("add", "dagobah.txt:2-3", "Keep Yoda's advice")
		if err != nil {
			t.Fatal(err)
		}
		id := strings.TrimSpace(output)

		writeSource(t, source, `Luke points at the swamp.
Let's give it a try.
The X-wing begins to rise.
R2 whistles.
`)
		got, err := runCLI("list")
		if err != nil {
			t.Fatal(err)
		}

		want := fmt.Sprintf(`dagobah.txt:2-3  [stale]  %s
  Keep Yoda's advice
`, id)
		if got != want {
			t.Fatalf("list output = %q, want %q", got, want)
		}
	})

	t.Run("marks an entry stale at the original range when lines are inserted above it", func(t *testing.T) {
		const original = `Arthur grabs his towel.
Ford opens the Guide.
Don't Panic.
The letters are large and friendly.
Arthur takes a breath.
Ford checks the time.
`
		dir := t.TempDir()
		runCLI := newCLIRunner(bin, dir)
		source := filepath.Join(dir, "guide.txt")
		writeSource(t, source, original)
		output, err := runCLI("add", "guide.txt:3-4", "Keep the friendly lettering")
		if err != nil {
			t.Fatal(err)
		}
		id := strings.TrimSpace(output)

		writeSource(t, source, "A Vogon clears its throat.\n"+original)
		got, err := runCLI("list")
		if err != nil {
			t.Fatal(err)
		}

		want := fmt.Sprintf(`guide.txt:3-4  [stale]  %s
  Keep the friendly lettering
`, id)
		if got != want {
			t.Fatalf("list output = %q, want %q", got, want)
		}
	})

	t.Run("marks an entry stale when nearby context changes", func(t *testing.T) {
		dir := t.TempDir()
		runCLI := newCLIRunner(bin, dir)
		source := filepath.Join(dir, "moria.txt")
		writeSource(t, source, `The Fellowship reaches the doors.
Moonlight reveals the inscription.
Speak, friend, and enter.
Gandalf studies the riddle.
Ripples disturb the pool.
`)
		output, err := runCLI("add", "moria.txt:3-4", "Check the translation")
		if err != nil {
			t.Fatal(err)
		}
		id := strings.TrimSpace(output)

		writeSource(t, source, `The Fellowship reaches the doors.
Moonlight reveals the inscription.
Speak, friend, and enter.
Gandalf studies the riddle.
The pool is perfectly still.
`)
		got, err := runCLI("list")
		if err != nil {
			t.Fatal(err)
		}

		want := fmt.Sprintf(`moria.txt:3-4  [stale]  %s
  Check the translation
`, id)
		if got != want {
			t.Fatalf("list output = %q, want %q", got, want)
		}
	})

	t.Run("keeps an entry current when edits are outside the saved context", func(t *testing.T) {
		dir := t.TempDir()
		runCLI := newCLIRunner(bin, dir)
		source := filepath.Join(dir, "enterprise.txt")
		writeSource(t, source, `Picard settles into his chair.
Riker checks the course.
Make it so.
The helm confirms the order.
The engines hum.
The ship goes to warp.
In the ready room, the tea goes cold.
`)
		output, err := runCLI("add", "enterprise.txt:3-4", "Keep the captain's order")
		if err != nil {
			t.Fatal(err)
		}
		id := strings.TrimSpace(output)

		writeSource(t, source, `Picard settles into his chair.
Riker checks the course.
Make it so.
The helm confirms the order.
The engines hum.
The ship goes to warp.
In the ready room, a fresh Earl Grey awaits.
`)
		got, err := runCLI("list")
		if err != nil {
			t.Fatal(err)
		}

		want := fmt.Sprintf(`enterprise.txt:3-4  [current]  %s
  Keep the captain's order
`, id)
		if got != want {
			t.Fatalf("list output = %q, want %q", got, want)
		}
	})

	t.Run("marks an entry stale when the source file is missing", func(t *testing.T) {
		dir := t.TempDir()
		runCLI := newCLIRunner(bin, dir)
		source := filepath.Join(dir, "delorean.txt")
		writeSource(t, source, `Doc checks the speedometer.
Great Scott!
The DeLorean vanishes.
Two trails of fire remain.
`)
		output, err := runCLI("add", "delorean.txt:2-3", "Track the disappearing car")
		if err != nil {
			t.Fatal(err)
		}
		id := strings.TrimSpace(output)

		if err := os.Remove(source); err != nil {
			t.Fatal(err)
		}
		got, err := runCLI("list")
		if err != nil {
			t.Fatal(err)
		}

		want := fmt.Sprintf(`delorean.txt:2-3  [stale]  %s
  Track the disappearing car
`, id)
		if got != want {
			t.Fatalf("list output = %q, want %q", got, want)
		}
	})
}

func TestShow(t *testing.T) {
	bin := buildCLI(t)
	dir := t.TempDir()
	runCLI := newCLIRunner(bin, dir)
	source := filepath.Join(dir, "muppet-show.txt")
	writeSource(t, source, `The curtain rises.
Kermit checks the cue cards.
The show must go on.
Fozzie takes the stage.
Statler sighs.
Waldorf checks his watch.
`)
	output, err := runCLI("-f", "review.json", "add", "muppet-show.txt:3-4", "Keep the entrance")
	if err != nil {
		t.Fatal(err)
	}
	id := strings.TrimSpace(output)
	writeSource(t, source, "A stagehand calls for a reset.\n")

	got, err := runCLI("-f", "review.json", "show", id)
	if err != nil {
		t.Fatal(err)
	}

	want := fmt.Sprintf(`muppet-show.txt:3-4  [stale]  %s
  Keep the entrance

Saved snapshot
  1   The curtain rises.
  2   Kermit checks the cue cards.
  3 > The show must go on.
  4 > Fozzie takes the stage.
  5   Statler sighs.
  6   Waldorf checks his watch.
`, id)
	if got != want {
		t.Fatalf("show output = %q, want %q", got, want)
	}
}

func buildCLI(t *testing.T) string {
	t.Helper()
	bin := filepath.Join(t.TempDir(), "gadfly")
	if runtime.GOOS == "windows" {
		bin += ".exe"
	}
	if output, err := exec.Command("go", "build", "-o", bin, ".").CombinedOutput(); err != nil {
		t.Fatalf("build gadfly: %v\n%s", err, output)
	}
	return bin
}

func writeSource(t *testing.T, path, content string) {
	t.Helper()
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
}

func newCLIRunner(bin, dir string) func(...string) (string, error) {
	return func(args ...string) (string, error) {
		cmd := exec.Command(bin, args...)
		cmd.Dir = dir
		output, err := cmd.CombinedOutput()
		if err != nil {
			return string(output), fmt.Errorf("gadfly %q: %w\n%s", args, err, output)
		}
		return string(output), nil
	}
}
