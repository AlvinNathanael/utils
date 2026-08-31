package byteutil_test

import (
	"reflect"
	"testing"

	"github.com/AlvinNathanael/utils/byteutil"
)

func TestRuneToBytes(t *testing.T) {
	tests := []struct {
		name string // description of this test case
		// Named input parameters for target function.
		r    rune
		want []byte
	}{
		{
			name: "Test case 1",
			r:    'A',
			want: []byte{'A'},
		},
		{
			name: "Test case 2",
			r:    '€',
			want: []byte{0xE2, 0x82, 0xAC},
		},
		{
			name: "Test case 3",
			r:    '𐍈',
			want: []byte{0xF0, 0x90, 0x8D, 0x88},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := byteutil.RuneToBytes(tt.r)
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("RuneToBytes() = %v, want %v", got, tt.want)
			}
		})
	}
}
