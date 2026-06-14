package main

import "testing"

func TestMetaCellGiveBirth(t *testing.T) {
	mc := MetaCell{State: MetaCellStateDead, DeadFor: 5}
	mc.giveBirth()
	if mc.State != MetaCellStateAlive {
		t.Errorf("after giveBirth: state = %d, want MetaCellStateAlive", mc.State)
	}
	if mc.DeadFor != 0 {
		t.Errorf("after giveBirth: DeadFor = %d, want 0", mc.DeadFor)
	}
}

func TestMetaCellKill(t *testing.T) {
	mc := MetaCell{State: MetaCellStateAlive, DeadFor: 0}
	mc.kill()
	if mc.State != MetaCellStateDying {
		t.Errorf("after kill: state = %d, want MetaCellStateDying", mc.State)
	}
	if mc.DeadFor != 0 {
		t.Errorf("after kill: DeadFor = %d, want 0", mc.DeadFor)
	}
}

func TestMetaCellDyingToDead(t *testing.T) {
	mc := MetaCell{}
	mc.kill()

	for i := 0; i < maxDeadFor+1; i++ {
		if mc.State == MetaCellStateDead {
			t.Fatalf("transitioned to Dead after only %d ticks, want %d", i, maxDeadFor+1)
		}
		mc.tick()
	}

	if mc.State != MetaCellStateDead {
		t.Errorf("after %d ticks: state = %d, want MetaCellStateDead", maxDeadFor+1, mc.State)
	}
}

func TestMetaCellColorAlive(t *testing.T) {
	mc := MetaCell{State: MetaCellStateAlive}
	c := mc.color(true)
	if c.R != 255 || c.G != 255 || c.B != 255 || c.A != 255 {
		t.Errorf("Alive color = %v, want (255,255,255,255)", c)
	}
}

func TestMetaCellColorDead(t *testing.T) {
	mc := MetaCell{State: MetaCellStateDead}
	c := mc.color(true)
	if c.R != 0 || c.G != 0 || c.B != 0 || c.A != 255 {
		t.Errorf("Dead color = %v, want (0,0,0,255)", c)
	}
}

func TestMetaCellColorDying(t *testing.T) {
	mc := MetaCell{State: MetaCellStateDying, DeadFor: 0}
	c := mc.color(true)
	if c.R == 0 || c.G != 0 || c.B != 0 {
		t.Errorf("Dying color = %v, want R>0, G=0, B=0", c)
	}
}

func TestMetaCellColorDyingNoTrails(t *testing.T) {
	mc := MetaCell{State: MetaCellStateDying, DeadFor: 0}
	c := mc.color(false)
	if c.R != 0 || c.G != 0 || c.B != 0 || c.A != 255 {
		t.Errorf("Dying color without trails = %v, want (0,0,0,255)", c)
	}
}
