// Tükör – merging a JSON data file that changed on both servers while the standby was in charge
// (orders, bookings, messages): what a guest sent to either machine must not be lost.
package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"sort"
	"strings"
	"time"
)

// mergeRecords merges our and the standby's version of a JSON file. It works on lists of records
// (JSON objects): a record is the same on both sides if its stable fields match (token, code,
// ext_id, or its creation time with phone/name). Records found on one side only are kept; for a
// record on both sides the one changed later wins. A record only the standby has, whose "id" is
// already used here by another record, gets a new id. ok=false when the file holds no list of
// records (e.g. settings): then the old rule decides.
func mergeRecords(ours, theirs []byte) (out []byte, added int, ok bool) {
	o, err1 := decodeJSON(ours)
	t, err2 := decodeJSON(theirs)
	if err1 != nil || err2 != nil {
		return nil, 0, false
	}
	m, added, found := mergeValue(o, t)
	if !found {
		return nil, 0, false
	}
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	enc.SetIndent("", " ")
	if err := enc.Encode(m); err != nil {
		return nil, 0, false
	}
	return bytes.TrimRight(buf.Bytes(), "\n"), added, true
}

func decodeJSON(b []byte) (any, error) {
	d := json.NewDecoder(bytes.NewReader(b))
	d.UseNumber()
	var v any
	if err := d.Decode(&v); err != nil {
		return nil, err
	}
	return v, nil
}

func isRecords(a []any) bool {
	for _, x := range a {
		if _, ok := x.(map[string]any); !ok {
			return false
		}
	}
	return true
}

func mergeValue(o, t any) (any, int, bool) {
	if o == nil { // e.g. "winners": null here, a list there
		if tv, ok := t.([]any); ok && len(tv) > 0 && isRecords(tv) {
			return tv, len(tv), true
		}
		return o, 0, false
	}
	switch ov := o.(type) {
	case []any:
		tv, ok := t.([]any)
		if !ok || !isRecords(ov) || !isRecords(tv) || len(ov)+len(tv) == 0 {
			return o, 0, false
		}
		m, added := mergeList(ov, tv)
		return m, added, true
	case map[string]any:
		tv, ok := t.(map[string]any)
		if !ok {
			return o, 0, false
		}
		added, found := 0, false
		for k, x := range ov {
			if y, has := tv[k]; has {
				if m, a, f := mergeValue(x, y); f {
					ov[k], added, found = m, added+a, true
				}
			}
		}
		if !found {
			return o, 0, false
		}
		for k, y := range tv {
			if _, has := ov[k]; !has {
				ov[k] = y
			}
		}
		fixCounters(ov)
		return ov, added, true
	}
	return o, 0, false
}

// fixCounters raises "next_id"-style counters above every id in the object's record lists.
func fixCounters(m map[string]any) {
	max := int64(0)
	for _, v := range m {
		if a, ok := v.([]any); ok {
			for _, r := range a {
				if rec, ok := r.(map[string]any); ok {
					if id, ok := intField(rec, "id"); ok && id > max {
						max = id
					}
				}
			}
		}
	}
	for k, v := range m {
		if !strings.HasPrefix(k, "next_") {
			continue
		}
		if n, ok := v.(json.Number); ok {
			if c, err := n.Int64(); err == nil && c <= max {
				m[k] = json.Number(fmt.Sprint(max + 1))
			}
		}
	}
}

func intField(rec map[string]any, k string) (int64, bool) {
	n, ok := rec[k].(json.Number)
	if !ok {
		return 0, false
	}
	v, err := n.Int64()
	return v, err == nil
}

func strField(rec map[string]any, k string) string {
	switch v := rec[k].(type) {
	case string:
		return v
	case json.Number:
		return v.String()
	case bool:
		if v {
			return "true"
		}
	}
	return ""
}

// recordKey: what stays the same about a record for its whole life.
func recordKey(rec map[string]any) string {
	for _, f := range []string{"token", "code", "ext_id"} {
		if s := strField(rec, f); s != "" {
			return f + "=" + s + "|" + strField(rec, "source")
		}
	}
	var parts []string
	for _, f := range []string{"created", "at", "day", "tel", "phone", "name", "kind", "date", "time", "offer"} {
		if s := strField(rec, f); s != "" {
			parts = append(parts, f+"="+s)
		}
	}
	if strField(rec, "created") != "" || strField(rec, "at") != "" {
		return strings.Join(parts, "|")
	}
	b, _ := json.Marshal(rec) // map keys are sorted, so equal records give equal text
	return "raw=" + string(b)
}

// lastChange: the latest time stamp in a record.
func lastChange(rec map[string]any) time.Time {
	var t time.Time
	for k, v := range rec {
		s, ok := v.(string)
		if !ok || !(k == "created" || k == "at" || strings.HasSuffix(k, "_at")) {
			continue
		}
		if x, err := time.Parse(time.RFC3339Nano, s); err == nil && x.After(t) {
			t = x
		}
	}
	return t
}

func mergeList(o, t []any) ([]any, int) {
	out := append([]any(nil), o...)
	idx := map[string]int{}
	ids := map[int64]bool{}
	max := int64(0)
	for i, r := range out {
		rec := r.(map[string]any)
		idx[recordKey(rec)] = i
		if id, ok := intField(rec, "id"); ok {
			ids[id] = true
			if id > max {
				max = id
			}
		}
	}
	for _, r := range t {
		if id, ok := intField(r.(map[string]any), "id"); ok && id > max {
			max = id
		}
	}
	added := 0
	var fresh []map[string]any
	for _, r := range t {
		rec := r.(map[string]any)
		k := recordKey(rec)
		if i, ok := idx[k]; ok {
			if lastChange(rec).After(lastChange(out[i].(map[string]any))) {
				out[i] = rec
			}
			continue
		}
		fresh = append(fresh, rec)
	}
	// new records in id order, so renumbered ones follow the others
	sort.SliceStable(fresh, func(i, j int) bool {
		a, _ := intField(fresh[i], "id")
		b, _ := intField(fresh[j], "id")
		return a < b
	})
	for _, rec := range fresh {
		if id, ok := intField(rec, "id"); ok {
			if ids[id] {
				max++
				rec["id"] = json.Number(fmt.Sprint(max))
				id = max
			}
			ids[id] = true
		}
		idx[recordKey(rec)] = len(out)
		out = append(out, rec)
		added++
	}
	return out, added
}
