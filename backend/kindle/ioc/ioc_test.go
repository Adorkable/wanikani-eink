package ioc

import "testing"

// Known values from the Linux headers (ARM and x86 share the generic
// _IOC encoding).
func TestNumbers(t *testing.T) {
	cases := []struct {
		name string
		got  uint32
		want uint32
	}{
		{"MXCFB_SEND_UPDATE (72-byte struct)", W('F', 0x2E, 72), 0x4048462E},
		{"MXCFB_WAIT_FOR_UPDATE_COMPLETE (PW2)", WR('F', 0x2F, 8), 0xC008462F},
		{"EVIOCGRAB", W('E', 0x90, 4), 0x40044590},
		{"EVIOCGNAME(256)", R('E', 0x06, 256), 0x81004506},
		{"EVIOCGABS(ABS_MT_POSITION_X)", R('E', 0x40+0x35, 24), 0x80184575},
	}
	for _, c := range cases {
		if c.got != c.want {
			t.Errorf("%s = %#x, want %#x", c.name, c.got, c.want)
		}
	}
}
