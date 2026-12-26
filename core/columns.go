package main

import (
	"slices"

	corev1 "example.com/card-attrs/proto/core/v1"
)

type column struct {
	status     []byte
	ints       []int32
	floats     []float64
	ids        []uint16
	dictionary []string
	ends       []uint32
	arena      []byte
}

type base struct {
	articles, versions, timestamps []int64
	deleted                        []byte
	columns                        []column
}

func pack(rows map[int64]*row, keys []*corev1.Key) base {
	b := base{columns: make([]column, len(keys))}
	for a := range rows {
		b.articles = append(b.articles, a)
	}
	slices.Sort(b.articles)
	n := len(rows)
	b.versions = make([]int64, n)
	b.timestamps = make([]int64, n)
	b.deleted = make([]byte, (n+7)/8)
	for i, a := range b.articles {
		r := rows[a]
		b.versions[i], b.timestamps[i] = r.Version, r.UpdatedAt
		if r.Deleted {
			b.deleted[i/8] |= 1 << uint(i%8)
		}
	}
	for j, k := range keys {
		c := &b.columns[j]
		c.status = make([]byte, (n+3)/4)
		ids := map[string]uint16{}
		for i, a := range b.articles {
			r := rows[a]
			var cell *corev1.Cell
			if j < len(r.Cells) && !r.Deleted {
				cell = r.Cells[j]
			}
			st := cell.GetStatus()
			switch {
			case k.GetEncoding() == corev1.Encoding_ENCODING_DICT:
				value := cell.GetStrValue()
				id, ok := ids[value]
				if st == corev1.CellStatus_CELL_STATUS_PRESENT && !ok {
					if len(c.dictionary) == 65536 {
						st = corev1.CellStatus_CELL_STATUS_UNPARSED
					} else {
						id = uint16(len(c.dictionary))
						ids[value] = id
						c.dictionary = append(c.dictionary, value)
					}
				}
				c.ids = append(c.ids, id)
			case k.GetType() == corev1.KeyType_KEY_TYPE_INT:
				c.ints = append(c.ints, cell.GetIntValue())
			case k.GetType() == corev1.KeyType_KEY_TYPE_FLOAT:
				c.floats = append(c.floats, cell.GetFloatValue())
			default:
				if st == corev1.CellStatus_CELL_STATUS_PRESENT {
					c.arena = append(c.arena, cell.GetStrValue()...)
				}
				c.ends = append(c.ends, uint32(len(c.arena)))
			}
			c.status[i/4] |= byte(st) << uint(2*(i%4))
		}
	}
	return b
}

func (b base) at(i int) *row {
	r := &row{Article: b.articles[i], Version: b.versions[i], UpdatedAt: b.timestamps[i], Deleted: b.deleted[i/8]&(1<<uint(i%8)) != 0}
	if r.Deleted {
		return r
	}
	r.Cells = make([]*corev1.Cell, len(b.columns))
	for j, c := range b.columns {
		cell := &corev1.Cell{Status: corev1.CellStatus((c.status[i/4] >> uint(2*(i%4))) & 3)}
		r.Cells[j] = cell
		if cell.Status != corev1.CellStatus_CELL_STATUS_PRESENT {
			continue
		}
		switch {
		case c.ids != nil:
			cell.StrValue = c.dictionary[c.ids[i]]
		case c.ints != nil:
			cell.IntValue = c.ints[i]
		case c.floats != nil:
			cell.FloatValue = c.floats[i]
		default:
			var start uint32
			if i > 0 {
				start = c.ends[i-1]
			}
			cell.StrValue = string(c.arena[start:c.ends[i]])
		}
	}
	return r
}

func (b base) find(a int64) (*row, bool) {
	i, ok := slices.BinarySearch(b.articles, a)
	if !ok {
		return nil, false
	}
	return b.at(i), true
}

func (b base) rows() map[int64]*row {
	result := make(map[int64]*row, len(b.articles))
	for i, a := range b.articles {
		result[a] = b.at(i)
	}
	return result
}
