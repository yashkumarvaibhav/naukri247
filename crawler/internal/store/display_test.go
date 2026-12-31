package store

import "testing"

func TestMaterializeDisplayOnly(t *testing.T) {
	s := new(Store)
	p := Posting{Plain: "ExperienceBachelor\n\uf0b7 Go", DisplayPlain: "Experience Bachelor\n\uf0b7 Go", HasPlain: true, ExtractionVersion: 1}
	desc, hash, _ := s.materialize(p, nil)
	if got := gunzipText(desc); got != "Experience Bachelor\n• Go" {
		t.Fatal(got)
	}
	raw, sum := gzipText(p.Plain)
	p.HasPlain = false
	cached, _, _ := s.materialize(p, &existingSource{Desc: raw, DescHash: sum})
	if string(hash) == string(sum) || gunzipText(cached) != p.Plain {
		t.Fatal("unexpected digest or reuse")
	}
}
