package duplex

// An extra guard for routes without hardware echo cancellation. Compare
// 4 kHz copies of the microphone and recent output, allowing up to 320 ms
// of speaker delay. Only gate a window dominated by a matching waveform.
// Headphones are still preferable in rooms with reflections.
const stride = 6

type reference [len(Block{}) / stride]float32

type capture struct {
	mic     Block
	speaker reference
}

type echoGuard struct {
	history   [11 * len(reference{})]float32
	remaining int
}

func (g *echoGuard) echo(c *capture) bool {
	for _, v := range c.speaker {
		if v != 0 {
			g.remaining = 11
			break
		}
	}
	if g.remaining == 0 {
		return false
	}
	g.remaining--
	const n = len(reference{})
	copy(g.history[:], g.history[n:])
	copy(g.history[len(g.history)-n:], c.speaker[:])

	var mic reference
	var energy float64
	for i, sample := range c.mic {
		mic[i/stride] += sample
	}
	for _, v := range mic {
		energy += float64(v * v)
	}
	if energy < 0.00001 {
		return false
	}
	var power float64
	for _, v := range g.history[:n-1] {
		power += float64(v * v)
	}
	for i := 0; i <= len(g.history)-n; i++ {
		ref := g.history[i : i+n]
		power += float64(ref[n-1] * ref[n-1])
		if power > 0.00001 {
			var dot float32
			for j, v := range mic {
				dot += v * ref[j]
			}
			// A normalized correlation over 0.75 (either polarity).
			if float64(dot*dot) > 0.75*0.75*power*energy {
				return true
			}
		}
		power -= float64(ref[0] * ref[0])
	}
	return false
}
