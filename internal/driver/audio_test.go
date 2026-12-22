package driver

import (
	"math"
	"slices"
	"testing"
	"time"
)

func TestAudioType(t *testing.T) {
	for _, tc := range []struct {
		data string
		want string
	}{
		{"RIFF\x24\x00\x00\x00WAVEfmt ", "audio/wav"},
		{"FORM\x00\x00\x00\x00AIFC", "audio/aiff"},
		{"caff\x00\x01", "audio/x-caf"},
		{"fLaC\x00", "audio/flac"},
		{"OggS\x00\x02", "audio/ogg"},
		{"\x00\x00\x00\x20ftypM4A ", "audio/mp4"},
		{"ID3\x04\x00", "audio/mpeg"},
		{"\xFF\xFB\x90\x64", "audio/mpeg"},
		{"\xFF\xF1\x50\x80", "audio/aac"},
		{"\xFF\x00", "application/octet-stream"},
		{"RIFF", "application/octet-stream"},
		{"", "application/octet-stream"},
	} {
		if got := AudioType([]byte(tc.data)); got != tc.want {
			t.Errorf("AudioType(%q) = %s, want %s", tc.data, got, tc.want)
		}
	}
}

func TestAudioPanGains(t *testing.T) {
	half := float32(math.Sqrt2 / 2)
	for _, tc := range []struct {
		pan         float32
		left, right float32
	}{
		{0, 1, 1},
		{float32(math.Copysign(0, -1)), 1, 1},
		{float32(math.NaN()), 1, 1},
		{-1, 1, 0},
		{-2, 1, 0},
		{float32(math.Inf(-1)), 1, 0},
		{1, 0, 1},
		{2, 0, 1},
		{float32(math.Inf(1)), 0, 1},
		{-0.5, 1, half},
		{0.5, half, 1},
	} {
		l, r := AudioPanGains(tc.pan)
		if math.Abs(float64(l-tc.left)) > 1e-6 || math.Abs(float64(r-tc.right)) > 1e-6 {
			t.Errorf("AudioPanGains(%v) = (%v, %v), want (%v, %v)", tc.pan, l, r, tc.left, tc.right)
		}
	}
}

func TestSoundFadeFrames(t *testing.T) {
	for _, tc := range []struct {
		fade time.Duration
		rate float32
		want int
	}{
		{10 * time.Millisecond, 1, 480},
		{10 * time.Millisecond, 2, 960},
		{10 * time.Millisecond, 0.25, 120},
		{0, 1, 0},
		{-time.Millisecond, 1, 0},
	} {
		if got := SoundFadeFrames(tc.fade, 48000, tc.rate); got != tc.want {
			t.Errorf("SoundFadeFrames(%v, 48000, %v) = %d, want %d", tc.fade, tc.rate, got, tc.want)
		}
	}
}

func TestSoundFadeHeadRampsLinearlyFromSilence(t *testing.T) {
	// A stereo sound of 6 frames, left 1 and right -0.5 throughout.
	pcm := make([]float32, 12)
	for i := range 6 {
		pcm[2*i], pcm[2*i+1] = 1, -0.5
	}
	for _, tc := range []struct {
		name string
		n    int
		loop bool
		rest int
		// left is the head's left channel, which the right follows at -0.5 times.
		left []float32
	}{
		{"within the sound", 4, false, 4, []float32{0, 0.25, 0.5, 0.75}},
		{"past the end", 8, false, 6, []float32{0, 0.125, 0.25, 0.375, 0.5, 0.625}},
		{"looping within the sound", 4, true, 4, []float32{0, 0.25, 0.5, 0.75}},
		{"looping past the end", 8, true, 2, []float32{0, 0.125, 0.25, 0.375, 0.5, 0.625, 0.75, 0.875}},
		{"looping over whole sounds", 12, true, 0, []float32{0, 1. / 12, 2. / 12, 3. / 12, 4. / 12, 5. / 12, 6. / 12, 7. / 12, 8. / 12, 9. / 12, 10. / 12, 11. / 12}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			head, rest := SoundFadeHead(pcm, 2, tc.n, tc.loop)
			if rest != tc.rest || len(head) != 2*len(tc.left) {
				t.Fatalf("head of %d frames going on from %d, want %d from %d", len(head)/2, rest, len(tc.left), tc.rest)
			}
			for i, want := range tc.left {
				if math.Abs(float64(head[2*i]-want)) > 1e-6 || math.Abs(float64(head[2*i+1]+want/2)) > 1e-6 {
					t.Errorf("frame %d = (%v, %v), want (%v, %v)", i, head[2*i], head[2*i+1], want, -want/2)
				}
			}
		})
	}
	if pcm[0] != 1 || pcm[1] != -0.5 {
		t.Fatalf("the sound itself changed: %v", pcm[:2])
	}
	if head, _ := SoundFadeHead(pcm, 2, 0, false); head != nil {
		t.Fatalf("no fade made a head of %d samples", len(head))
	}
}

func TestFadeSoundInContinuesARamp(t *testing.T) {
	pcm := []float32{1, 1, 1, 1}
	FadeSoundIn(pcm, 1, 2, 4)
	if want := []float32{0.5, 0.75, 1, 1}; !slices.Equal(pcm, want) {
		t.Fatalf("frames 2 to 5 of a 4-frame ramp = %v, want %v", pcm, want)
	}
}
