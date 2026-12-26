package main

import (
	"testing"

	corev1 "example.com/card-attrs/proto/core/v1"
)

func TestPackedBase(t *testing.T) {
	keys := []*corev1.Key{
		{Type: corev1.KeyType_KEY_TYPE_INT},
		{Encoding: corev1.Encoding_ENCODING_DICT},
		{Type: corev1.KeyType_KEY_TYPE_STRING, Encoding: corev1.Encoding_ENCODING_SPARSE},
	}
	present := corev1.CellStatus_CELL_STATUS_PRESENT
	b := pack(map[int64]*row{
		20: {Article: 20, Version: 3, Deleted: true},
		10: {Article: 10, Version: 2, Cells: []*corev1.Cell{{Status: present, IntValue: 9}, {Status: present, StrValue: "RU"}, {Status: present, StrValue: "ABC"}}},
	}, keys)
	r, ok := b.find(10)
	if !ok || r.Version != 2 || r.Cells[0].IntValue != 9 || r.Cells[1].StrValue != "RU" || r.Cells[2].StrValue != "ABC" {
		t.Fatalf("unexpected row: %#v", r)
	}
	deleted, ok := b.find(20)
	if !ok || !deleted.Deleted || deleted.Version != 3 {
		t.Fatalf("lost deletion: %#v", deleted)
	}
	if _, ok := b.find(11); ok {
		t.Fatal("found missing article")
	}
}
