package house

import (
	"fmt"
	"hash/fnv"
	"math/rand/v2"
	"testing"

	"github.com/massun-onibakuchi/facetline/engine"
)

// What a policy plays under its id is what its rating was measured on. If this fails, the change
// needs a policy with a new id, not a new number here.
func TestPoliciesNeverChange(t *testing.T) {
	want := map[string]uint64{
		"uniform-v1":        0x3c4465921152834c,
		"greedy-slips80-v1": 0x42dfae279c7308ac,
		"greedy-slips50-v1": 0x1d4c5bedce095a91,
		"greedy-slips20-v1": 0xff8e8e3a603cff77,
		"greedy-v1":         0xd3b13cd8e95a2c0f,
		"search-100-v1":     0x1af6562cb7fe3b1a,
		"search-1600-v1":    quartzHash,
	}
	for _, step := range Staircase(2) {
		t.Run(step.ID, func(t *testing.T) {
			played := fnv.New64a()
			for seats := 2; seats <= engine.MaxSeats; seats++ {
				rng := rand.New(rand.NewPCG(1, uint64(seats)))
				player := NewPlayer(step.Policy, rng)
				game, err := engine.NewState(engine.RulesetFor(seats), engine.Shuffle(seats, rng))
				if err != nil {
					t.Fatal(err)
				}
				var o engine.Observation
				for game.Pending != engine.PhaseOver {
					legal := game.Legal(nil)
					game.Observe(game.ToMove, &o)
					move := player.Choose(&o, legal)
					played.Write(move.AppendBinary(nil))
					game.Apply(move)
				}
			}
			if got := played.Sum64(); got != want[step.ID] {
				t.Errorf("%s plays differently: %#x", step.ID, got)
			}
		})
	}
}

const quartzHash = 0x264775b29e3a2a26

// The serial test above checks the whole game with one Player. For the race
// detector we can also replay independent stretches of the same game in parallel.
// Verify the recorded moves against the original hash and every PCG handoff.
func TestQuartz(t *testing.T) {
	var policy Policy
	for _, step := range Staircase(2) {
		if step.ID == "search-1600-v1" {
			policy = step.Policy
		}
	}
	if policy.ID == "" {
		t.Fatal("missing Quartz policy")
	}
	played := fnv.New64a()
	for seats := 2; seats <= engine.MaxSeats; seats++ {
		pcg := rand.NewPCG(1, uint64(seats))
		game, err := engine.NewState(engine.RulesetFor(seats), engine.Shuffle(seats, rand.New(pcg)))
		if err != nil {
			t.Fatal(err)
		}
		parts := quartz[seats]
		if len(parts) == 0 || *pcg != *rand.NewPCG(parts[0].hi, parts[0].lo) {
			t.Fatalf("%dP: wrong initial random state", seats)
		}
		for i, part := range parts {
			start := game
			t.Run(fmt.Sprintf("%dP/%d", seats, i), func(t *testing.T) {
				t.Parallel()
				checkSegment(t, policy, start, parts[i:])
			})
			for _, index := range part.moves {
				move := game.Legal(nil)[index]
				played.Write(move.AppendBinary(nil))
				game.Apply(move)
			}
		}
		if game.Pending != engine.PhaseOver {
			t.Fatalf("%dP: incomplete game", seats)
		}
	}
	if got := played.Sum64(); got != quartzHash {
		t.Fatalf("Quartz checkpoints differ from the original game: %#x", got)
	}
}

type segment struct {
	hi, lo uint64
	moves  []int
}

func checkSegment(t *testing.T, policy Policy, game engine.State, parts []segment) {
	pcg := rand.NewPCG(parts[0].hi, parts[0].lo)
	player := NewPlayer(policy, rand.New(pcg))
	var o engine.Observation
	for i, index := range parts[0].moves {
		legal := game.Legal(nil)
		game.Observe(game.ToMove, &o)
		move := player.Choose(&o, legal)
		if move != legal[index] {
			t.Fatalf("move %d: got %v, want %v", i, move, legal[index])
		}
		game.Apply(move)
	}
	if len(parts) > 1 && *pcg != *rand.NewPCG(parts[1].hi, parts[1].lo) {
		t.Fatal("random state differs at the next checkpoint")
	}
}

// PCG high and low words followed by up to eight legal move indices,
// recorded from the seeded serial search-1600-v1 games.
var quartz = map[int][]segment{
	2: {
		{0x6cc5be1d6fae06a9, 0xaa09f471a538b762, []int{11, 10, 8, 10, 6, 3, 3, 3}},
		{0x311ab7e5b84397b6, 0x7cfcd6ed63d448aa, []int{2, 37, 147, 9, 3, 2, 16, 72}},
		{0x22f6440fd61ec404, 0xa02e1c29ae39ba72, []int{15, 2, 7, 35, 5, 33, 2, 2}},
		{0xba4295d083a1d95e, 0x4abc0de59c4524fa, []int{74, 126, 5, 18, 16, 11, 42, 11}},
		{0xabef9f809e4b8f16, 0x01600aa9485f80c2, []int{0, 4, 1, 9, 78, 7, 17, 6}},
		{0xdf1b6875226ebf90, 0x51dd5c667b1ddd8a, []int{11, 16, 28, 7, 7, 30, 31, 6}},
		{0x318620f0a1e75157, 0x259084d55c050892, []int{16, 8, 0, 46, 3, 47, 1, 17}},
		{0xda43e4a1d506f77b, 0xbce8c22ff2b55b5a, []int{0, 10, 51, 1, 20, 27, 19, 4}},
		{0xe4041dc937097697, 0x78f5ef67c347cc22, []int{0, 28, 105}},
	},
	3: {
		{0x192221e8b85602cc, 0x3cd32bf00d03bde3, []int{2, 8, 0, 2, 5, 5, 0, 8}},
		{0x8e137db4eba363b0, 0xbe852fef10ee5a0b, []int{0, 10, 6, 24, 84, 4, 0, 0}},
		{0xe89f78a86dd9f2bc, 0x1080c1b6b47cb633, []int{2, 62, 2, 56, 1, 0, 32, 57}},
		{0x2fbac016e5ae2211, 0x0e1687f7d945c89b, []int{6, 2, 0, 11, 18, 3, 1, 7}},
		{0xfe731f484e7b4abe, 0x8f5363adbdc90624, []int{109, 9, 119, 7, 5, 5, 12, 8}},
		{0x4bc5ee11389ac530, 0xd3c1c92312d5d6ac, []int{26, 4, 5, 4, 195, 0, 0, 6}},
		{0xa9d08485cdc95baa, 0xa9d7e16073b97af4, []int{5, 8, 10, 0, 12, 25, 0, 28}},
		{0x4a5c10f5dd124216, 0xc77a4abb1ff8eb89, []int{1, 10, 0, 7, 4, 62, 6, 2}},
		{0x835b611c3dd68980, 0x12255fb854754c31, []int{3, 51, 1, 3, 34, 0, 5, 0}},
		{0x6f5fbb21b75dadd1, 0x92afb5d22897d099, []int{17, 2, 1, 5, 4, 38, 1, 4}},
		{0xd5264d775b23bdbe, 0x9ece3853c37706c1, []int{5, 4, 13, 43, 6, 14, 4, 35}},
		{0xd54aa704120f6de7, 0x3db4611f245eca69, []int{14, 3, 11, 0, 21, 5, 0, 5}},
		{0xe6d53d84b4dac4f5, 0x9499cc906ac87fd1, []int{5, 34, 13}},
	},
	4: {
		{0xc57e85b400fdfeee, 0xcf9c636e74cec464, []int{5, 5, 5, 13, 3, 2, 2, 2}},
		{0xc9d88bbac6142ade, 0x005eee55a91356ec, []int{17, 3, 3, 17, 2, 29, 40, 4}},
		{0x7ec077fdc6bf0cf1, 0x71949dce7c2e30f4, []int{15, 20, 154, 2, 6, 11, 51, 3}},
		{0x5352696fca48181f, 0x9a6fe61a9833a2bc, []int{30, 15, 0, 24, 6, 0, 20, 44}},
		{0xc4b1d2f8f689e9e4, 0x517a5fae30efeb84, []int{4, 1, 0, 18, 98, 4, 76, 1}},
		{0x1ea56c5e99467a70, 0x973744d0e942444c, []int{17, 96, 140, 3, 24, 0, 2, 14}},
		{0x5f357d2f91e64d32, 0x5da2af874cb48454, []int{3, 0, 17, 109, 30, 107, 4, 0}},
		{0x015d7b02e94968d7, 0xff201877661b765c, []int{1, 18, 70, 3, 0, 3, 1, 56}},
		{0x9098cb9a922c0b7f, 0x6fa3f51958d41a64, []int{14, 14, 1, 12, 30, 3, 0, 0}},
		{0xebd31d5e2019b4e0, 0xcbc2c4e504fcddac, []int{30, 24, 101, 9, 0, 9, 3, 36}},
		{0x782b40e4002bafe4, 0x22eaa777cadcff74, []int{25, 4, 22, 38, 3, 10, 10, 4}},
		{0xacae05e752b85083, 0x3e84b0c49172233c, []int{49, 5, 32, 6, 3, 4, 0, 10}},
		{0x0ee68fd45cc63c3f, 0x14babf72d5b8d704, []int{1, 19, 21, 70, 1, 12, 1, 16}},
		{0x413a3eae4ff465d2, 0x16f0a957501025cc, []int{87, 85, 8, 7, 0, 11, 11, 4}},
		{0x9f91d4d83ababedc, 0x862e4f0bd8e6cb94, []int{13, 3, 32, 29, 6, 3, 4, 41}},
		{0xa1b5c0ec2aedb907, 0x8ebcf09a829de29c, []int{21, 17, 7}},
	},
}
