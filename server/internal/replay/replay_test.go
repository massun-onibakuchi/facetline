package replay

import (
	"math/rand/v2"
	"testing"
	"time"

	"github.com/massun-onibakuchi/facetline/engine"
)

func TestUnfinishedRecordHasNoBundle(t *testing.T) {
	ref, err := engine.NewReferee(engine.RulesetFor(2), engine.TimeControl{InitialMS: 1000}, engine.Shuffle(2, rand.New(rand.NewPCG(1, 2))), nil)
	if err != nil {
		t.Fatal(err)
	}
	if _, _, err := Bundle(ref.Record(), 1, time.Unix(0, 0), nil); err == nil {
		t.Error("a game in progress has a replay bundle")
	}
}
