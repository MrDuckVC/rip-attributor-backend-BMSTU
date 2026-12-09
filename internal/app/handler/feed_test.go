package handler

import (
	"reflect"
	"testing"
)

func TestAfterCorpus(t *testing.T) {
	batch := []uint{9, 3, 5}
	for _, test := range []struct {
		id   uint
		want []uint
	}{
		{9, []uint{3, 5}}, {3, []uint{5}}, {5, []uint{}}, {20, batch},
	} {
		if got := afterCorpus(batch, &test.id); !reflect.DeepEqual(got, test.want) {
			t.Errorf("after %d: got %v, want %v", test.id, got, test.want)
		}
	}
}
