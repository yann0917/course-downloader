package player

import "testing"

// TestVolumeAndSpeedDefaults 新建的播放器是原声原速；
// 设过的音量倍速记住，换条也用它，越界的夹回头。
func TestVolumeAndSpeedDefaults(t *testing.T) {
	m := New()
	defer m.Stop()
	if m.Volume() != 1 || m.Speed() != 1 {
		t.Fatalf("新播放器不是原声原速: %v %v", m.Volume(), m.Speed())
	}
	m.SetVolume(0.5)
	m.SetSpeed(1.5)
	if m.Volume() != 0.5 || m.Speed() != 1.5 {
		t.Fatalf("设过的音量倍速没记住: %v %v", m.Volume(), m.Speed())
	}
	m.SetVolume(2)
	if m.Volume() != 1 {
		t.Fatalf("音量没夹在 1 以内: %v", m.Volume())
	}
	m.SetVolume(-1)
	if m.Volume() != 0 {
		t.Fatalf("音量没夹在 0 以上: %v", m.Volume())
	}
	m.SetSpeed(0)
	if m.Speed() != 1.5 {
		t.Fatalf("不合法的倍速不该收: %v", m.Speed())
	}
}
