package pipeline

import (
	"bytes"
	"context"
	"encoding/binary"
	"io"
	"os/exec"
	"path/filepath"
	"songloft/internal/player"
	"songloft/internal/player/sink"
	"songloft/internal/player/sink/fake"
	"testing"
	"time"
)

func cueFixture(t *testing.T) (string, string) {
	t.Helper()
	ffmpeg, err := exec.LookPath("ffmpeg")
	if err != nil {
		t.Fatal(err)
	}
	pcm := make([]byte, 3*44100*4)
	for frame := 0; frame < 3*44100; frame++ {
		v := uint16((frame/44100 + 1) * 1000)
		binary.LittleEndian.PutUint16(pcm[frame*4:], v)
		binary.LittleEndian.PutUint16(pcm[frame*4+2:], v)
	}
	path := filepath.Join(t.TempDir(), "CDImage.wav")
	cmd := exec.Command(ffmpeg, "-v", "error", "-f", "s16le", "-ar", "44100", "-ac", "2", "-i", "pipe:0", "-c:a", "pcm_s16le", path)
	cmd.Stdin = bytes.NewReader(pcm)
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("fixture %v %s", err, out)
	}
	return ffmpeg, path
}
func TestCueDecoderRealSamplesAndBounds(t *testing.T) {
	ffmpeg, path := cueFixture(t)
	format := sink.Format{Codec: sink.CodecL16, SampleRate: 44100, Channels: 2, Bits: 16}
	factory := NewFFmpegDecoderFactory(func() string { return ffmpeg }, nil)
	for _, tc := range []struct {
		name                         string
		start, end, resume, duration time.Duration
		value                        uint16
		frames                       int
	}{
		{"first", 0, time.Second, 0, time.Second, 1000, 44100},
		{"second", time.Second, 2 * time.Second, 0, time.Second, 2000, 44100},
		{"resume second", time.Second, 2 * time.Second, 250 * time.Millisecond, time.Second, 2000, 33075},
		{"last without end", 2 * time.Second, 0, 0, time.Second, 3000, 44100},
		{"at end", time.Second, 2 * time.Second, time.Second, time.Second, 0, 0},
		{"past end", time.Second, 2 * time.Second, 4 * time.Second, time.Second, 0, 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			ctx, cancel := context.WithCancel(context.Background())
			defer cancel()
			dec, err := factory.Open(ctx, player.Track{Path: path, IsCue: true, CueStart: tc.start, CueEnd: tc.end, Duration: tc.duration}, tc.resume, format)
			if err != nil {
				t.Fatal(err)
			}
			defer dec.Close()
			pcm, err := io.ReadAll(dec)
			if err != nil || dec.Err() != nil {
				t.Fatal(err, dec.Err())
			}
			if len(pcm) != tc.frames*4 {
				t.Fatalf("decoded %d frames want %d", len(pcm)/4, tc.frames)
			}
			for i := 0; i < len(pcm); i += 2 {
				if value := binary.LittleEndian.Uint16(pcm[i:]); value != tc.value {
					t.Fatalf("wrong CUE samples: %d want %d", value, tc.value)
				}
			}
		})
	}
	// Ordinary files retain whole-file playback despite an imprecise tag duration.
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	dec, err := factory.Open(ctx, player.Track{Path: path, Duration: time.Second}, 0, format)
	if err != nil {
		t.Fatal(err)
	}
	defer dec.Close()
	n, err := io.Copy(io.Discard, dec)
	if err != nil || n != 3*44100*4 {
		t.Fatalf("ordinary file truncated: %d %v", n, err)
	}
}

type cueResolver struct{ path string }

func (r cueResolver) ResolveTrack(_ context.Context, id int64) (player.Track, error) {
	return player.Track{SongID: id, Path: r.path, Title: "CUE", Duration: time.Second, IsCue: true, CueStart: time.Duration(id-1) * time.Second, CueEnd: time.Duration(id) * time.Second}, nil
}
func TestCueEngineAdvancesQueueAndDisplayWithRealDecoder(t *testing.T) {
	ffmpeg, path := cueFixture(t)
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	finished := make(chan int64, 3)
	started := make(chan int64, 3)
	e := player.NewEngine("group", "cue", player.EngineDeps{
		Resolver: cueResolver{path}, Decoder: NewFFmpegDecoderFactory(func() string { return ffmpeg }, nil),
		Runners: func(timeline *player.Timeline, targets *sink.Set, base int64, progress func(int64, time.Time)) player.FrameRunner {
			return &Distributor{Rate: 44100, Targets: targets, Timeline: timeline, StartSample: base, OnProgress: progress}
		}, Latency: 20 * time.Millisecond,
		OnTrackStarted:  func(track player.Track) { started <- track.SongID },
		OnTrackFinished: func(track player.Track) { finished <- track.SongID },
	})
	defer e.Close()
	e.SetFormat(sink.Format{Codec: sink.CodecL16, SampleRate: 44100, Channels: 2, Bits: 16})
	if err := e.SetTargets(ctx, []sink.Target{{PlayerID: "silent", Sink: fake.New("silent")}}); err != nil {
		t.Fatal(err)
	}
	if err := e.Load(ctx, []int64{1, 2, 3}, 0, 0); err != nil {
		t.Fatal(err)
	}
	for _, want := range []int64{1, 2, 3} {
		select {
		case got := <-finished:
			if got != want {
				t.Fatalf("finished %d want %d", got, want)
			}
		case <-ctx.Done():
			t.Fatalf("queue stuck at %+v", e.Status())
		}
	}
	for _, want := range []int64{1, 2, 3} {
		select {
		case got := <-started:
			if got != want {
				t.Fatalf("display track %d want %d", got, want)
			}
		case <-ctx.Done():
			t.Fatal("missing display transition")
		}
	}
}
