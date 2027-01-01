package main

import "testing"

func TestReplayOrderAfterRepick(t *testing.T) {
	for _, tc := range []struct {
		name  string
		kind  orderKind
		side  int
		price float64
	}{
		{"buy limit", orderLimit, 1, 95},
		{"sell limit", orderLimit, -1, 105},
		{"buy stop", orderStop, 1, 105},
		{"sell stop", orderStop, -1, 95},
	} {
		t.Run(tc.name, func(t *testing.T) {
			a := testApp()
			a.bars = fakeBars(50, 3600000)
			for i := range a.bars {
				b := &a.bars[i]
				b.O, b.H, b.L, b.C = 100, 101, 99, 100
			}
			for _, i := range []int{35, 41} {
				a.bars[i].H, a.bars[i].L = 106, 94
			}
			a.cutAt(40)
			sim := &a.replay.sim
			if !sim.place("", tc.kind, tc.side, 0.1, tc.price, 100, a.replayAt()) || len(sim.Orders) != 1 {
				t.Fatal("expected a pending replay order")
			}
			order, cash := sim.Orders[0], sim.Cash
			a.cutAt(30)
			a.replayStep(5)
			if len(sim.Orders) != 1 || sim.Orders[0] != order || len(sim.Positions) != 0 || sim.Cash != cash {
				t.Fatalf("order placed at %d changed at %d: %+v", order.Placed, a.replayAt(), sim.Positions)
			}
			a.replayStep(6)
			if len(sim.Orders) != 0 || len(sim.Positions) != 1 || sim.Positions[0].Time != a.replayAt() || sim.Positions[0].Entry != tc.price {
				t.Fatalf("expected one fill after placement: %+v", sim)
			}
		})
	}
}
