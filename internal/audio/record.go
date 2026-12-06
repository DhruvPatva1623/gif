package audio

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"runtime"
	"strings"
)

// Recorder captures microphone audio to a temp WAV file by driving ffmpeg
// (GIF_RECORD_CMD overrides the whole command; "{out}" = output path).
// Stop sends ffmpeg its interactive 'q' and returns the WAV bytes.
// Note: browsers/terminals need OS mic permission; if ffmpeg is missing
// you get a clear error instead of a panic.
type Recorder struct {
	cmd   *exec.Cmd
	stdin interface{ Write([]byte) (int, error) }
	out   string
}

func recordCommand(out string) (name string, args []string, err error) {
	if custom := os.Getenv("GIF_RECORD_CMD"); custom != "" {
		cmdline := strings.ReplaceAll(custom, "{out}", out)
		if runtime.GOOS == "windows" {
			return "cmd", []string{"/C", cmdline}, nil
		}
		return "sh", []string{"-c", cmdline}, nil
	}
	ff, err := exec.LookPath("ffmpeg")
	if err != nil {
		return "", nil, fmt.Errorf("ffmpeg not found: install ffmpeg (mic capture) or set GIF_RECORD_CMD")
	}
	switch runtime.GOOS {
	case "windows":
		return ff, []string{"-y", "-loglevel", "error", "-f", "dshow", "-i", `audio="Microphone"`, out}, nil
	case "darwin":
		return ff, []string{"-y", "-loglevel", "error", "-f", "avfoundation", "-i", ":0", out}, nil
	default:
		return ff, []string{"-y", "-loglevel", "error", "-f", "pulse", "-i", "default", out}, nil
	}
}

// StartRecorder launches capture immediately (non-blocking).
func StartRecorder(ctx context.Context) (*Recorder, error) {
	f, err := os.CreateTemp("", "gif-rec-*.wav")
	if err != nil {
		return nil, err
	}
	out := f.Name()
	_ = f.Close()
	name, args, err := recordCommand(out)
	if err != nil {
		return nil, err
	}
	cmd := exec.CommandContext(ctx, name, args...)
	stdin, err := cmd.StdinPipe()
	if err != nil {
		return nil, err
	}
	if err := cmd.Start(); err != nil {
		return nil, fmt.Errorf("start recorder: %w", err)
	}
	return &Recorder{cmd: cmd, stdin: stdin, out: out}, nil
}

// Stop ends capture and returns the recorded WAV bytes.
func (r *Recorder) Stop() ([]byte, error) {
	if r == nil || r.cmd == nil {
		return nil, fmt.Errorf("recorder not running")
	}
	_, _ = r.stdin.Write([]byte("q\n"))
	_ = r.cmd.Wait()
	data, err := os.ReadFile(r.out)
	_ = os.Remove(r.out)
	if err != nil {
		return nil, fmt.Errorf("read recording: %w", err)
	}
	if len(data) == 0 {
		return nil, fmt.Errorf("recording is empty (mic permission/device?)")
	}
	return data, nil
}

// Play writes audio to a temp file and tries to play it.
// Players tried: GIF_PLAY_CMD (custom, "{file}" placeholder), then
// ffplay/afplay, then Windows SoundPlayer (WAV only). If none works it
// returns (path, false, nil): the audio is saved, caller prints the path.
func Play(ctx context.Context, data []byte, ext string) (path string, played bool, err error) {
	if ext == "" {
		ext = "mp3"
	}
	f, err := os.CreateTemp("", "gif-tts-*."+ext)
	if err != nil {
		return "", false, err
	}
	path = f.Name()
	if _, err := f.Write(data); err != nil {
		_ = f.Close()
		return path, false, err
	}
	_ = f.Close()

	try := func(name string, args ...string) bool {
		c := exec.CommandContext(ctx, name, args...)
		return c.Run() == nil
	}
	if custom := os.Getenv("GIF_PLAY_CMD"); custom != "" {
		line := strings.ReplaceAll(custom, "{file}", path)
		var c *exec.Cmd
		if runtime.GOOS == "windows" {
			c = exec.CommandContext(ctx, "cmd", "/C", line)
		} else {
			c = exec.CommandContext(ctx, "sh", "-c", line)
		}
		return path, c.Run() == nil, nil
	}
	switch runtime.GOOS {
	case "darwin":
		return path, try("afplay", path), nil
	case "windows":
		if _, err := exec.LookPath("ffplay"); err == nil {
			return path, try("ffplay", "-nodisp", "-autoexit", path), nil
		}
		if ext == "wav" {
			script := fmt.Sprintf("(New-Object System.Media.SoundPlayer %q).PlaySync()", path)
			return path, try("powershell", "-NoProfile", "-Command", script), nil
		}
		return path, false, nil
	default:
		if _, err := exec.LookPath("ffplay"); err == nil {
			return path, try("ffplay", "-nodisp", "-autoexit", path), nil
		}
		return path, false, nil
	}
}
