package pine

import (
	"math"
	"slices"
)

// An array or an object request.security's expression gives lives in that
// expression's machine, where it can change or be swept before the chart
// reads the bar. So each requested bar keeps a copy, and each chart bar
// that reads it is given arrays and objects of its own.

// securitySnapshot is what a requested bar gave, by the ids it had there.
type securitySnapshot struct {
	root    float64
	arrays  map[int]securityArray
	objects map[int]inst
	texts   map[float64]string
	count   int
}

type securityArray struct {
	values []float64
	refs   bool
}

// maxSecurityValues bounds what a request keeps: an array growing on every
// bar takes memory by the square of the bars.
const maxSecurityValues = 1_000_000

func securityData(r ref, types map[string]*udt) bool {
	return r.arr || types[r.obj] != nil
}

// requestable is whether r is a number, or an array or object of the
// script's own types holding no drawing, map or matrix.
func (c *compiler) requestable(r ref, seen map[string]bool) bool {
	if r.arr {
		return r.coll == "" && r.elem != objTable && c.requestable(r.elemRef(), seen)
	}
	if r.obj == "" || c.enums[r.obj] != nil || seen[r.obj] {
		return true
	}
	u := c.types[r.obj]
	if u == nil {
		return false
	}
	seen[r.obj] = true
	for _, f := range u.fields {
		if !c.requestable(f.ref, seen) {
			return false
		}
	}
	return true
}

// saveSecuritySnapshot keeps v, in slot, as it is on the bar m is on.
func (m *Machine) saveSecuritySnapshot(slot int, r ref, v float64, types map[string]*udt) {
	row := m.secSnapshots[slot]
	if len(row) > m.i { // the newest bar runs again
		m.secSnapshotSize -= row[m.i].count
		row = row[:m.i]
	}
	s := securitySnapshot{arrays: map[int]securityArray{}, objects: map[int]inst{}, texts: map[float64]string{}}
	s.root = s.capture(m, r, v, types)
	m.secSnapshots[slot] = append(row, s)
}

func (s *securitySnapshot) add(m *Machine, n int) {
	s.count += n
	m.secSnapshotSize += n
	if m.secSnapshotSize > maxSecurityValues {
		m.runErr("request.security 集合超过 %d 个值的内存限制", maxSecurityValues)
	}
}

// capture copies v and what it reaches, each id once. An id whose array or
// object is gone is na.
func (s *securitySnapshot) capture(m *Machine, r ref, v float64, types map[string]*udt) float64 {
	if math.IsNaN(v) {
		return v
	}
	id := int(v)
	switch {
	case r.arr:
		if _, ok := s.arrays[id]; ok {
			return v
		}
		a, ok := m.arrs.byID[id]
		if !ok {
			return nan
		}
		s.add(m, len(a)+1)
		a = slices.Clone(a)
		s.arrays[id] = securityArray{a, m.arrs.refs[id]}
		for i, e := range a {
			if r.elem != "string" {
				a[i] = s.capture(m, r.elemRef(), e, types)
			} else if !math.IsNaN(e) {
				s.texts[e] = m.text(e)
			}
		}
	case types[r.obj] != nil:
		if _, ok := s.objects[id]; ok {
			return v
		}
		o, ok := m.obj.udts.get(v)
		if !ok {
			return nan
		}
		s.add(m, len(o.nums)+len(o.strs)+1)
		o = cloneInst(o)
		s.objects[id] = o
		for _, f := range o.t.fields {
			if !f.str {
				o.nums[f.at] = s.capture(m, f.ref, o.nums[f.at], types)
			}
		}
	}
	return v
}

// materialize makes m arrays and objects of its own of the snapshot; what
// two places shared they still share.
func (s *securitySnapshot) materialize(m *Machine, r ref, types map[string]*udt) float64 {
	arrays, objects := map[int]float64{}, map[int]float64{}
	var restore func(ref, float64) float64
	restore = func(r ref, v float64) float64 {
		if math.IsNaN(v) {
			return v
		}
		id := int(v)
		switch {
		case r.arr:
			if out, ok := arrays[id]; ok {
				return out
			}
			a := s.arrays[id]
			values := slices.Clone(a.values)
			out := m.newArray(values, a.refs)
			arrays[id] = out
			for i, e := range values {
				if r.elem != "string" {
					values[i] = restore(r.elemRef(), e)
				} else if !math.IsNaN(e) {
					values[i] = m.intern(s.texts[e])
				}
			}
			return out
		case types[r.obj] != nil:
			if out, ok := objects[id]; ok {
				return out
			}
			o := cloneInst(s.objects[id])
			out := m.addInst(o)
			objects[id] = out
			for _, f := range o.t.fields {
				if !f.str {
					o.nums[f.at] = restore(f.ref, o.nums[f.at])
				}
			}
			return out
		}
		return v
	}
	return restore(r, s.root)
}
