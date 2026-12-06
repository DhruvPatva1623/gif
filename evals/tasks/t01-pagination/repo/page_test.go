package page

import (
	"reflect"
	"testing"
)

func TestPage(t *testing.T) {
	items := []int{1, 2, 3, 4, 5}
	cases := []struct {
		page, size int
		want       []int
	}{
		{0, 2, []int{1, 2}},
		{1, 2, []int{3, 4}},
		{2, 2, []int{5}},
		{3, 2, []int{}},
		{0, 5, []int{1, 2, 3, 4, 5}},
		{0, 0, []int{}},
	}
	for _, c := range cases {
		got := Page(items, c.page, c.size)
		if len(got) == 0 && len(c.want) == 0 {
			continue
		}
		if !reflect.DeepEqual(got, c.want) {
			t.Errorf("Page(page=%d,size=%d)=%v want %v", c.page, c.size, got, c.want)
		}
	}
}
