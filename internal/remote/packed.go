package remote

import (
	"encoding/binary"
	"encoding/json"
	"errors"
)

// Single-edition navigation uses 12 bytes per page (three uint32 offsets).
// Keep the richer multi-book and study state lossless via the existing codec.
func encodeState(st State) ([]byte, error) {
	st.Recent = nil
	m, ok := st.Bookmarks[st.Current]
	if !ok || len(st.Bookmarks) != 1 || st.Topic != nil || st.CarrierAside != nil || len(st.Positions) != 0 || m.Carrier != nil || m.Preview != nil || len(st.Current) > 255 || len(m.Source) > 255 || len(m.Trail) > historyLimit || len(m.Ahead) > historyLimit {
		return json.Marshal(st)
	}
	b := make([]byte, 6, 6+len(st.Current)+len(m.Source)+12*(1+len(m.Trail)+len(m.Ahead)))
	b[0] = 1
	if st.SingleSegment {
		b[1] = 1
	}
	b[2] = byte(len(st.Current))
	b[3] = byte(len(m.Source))
	b[4] = byte(len(m.Trail))
	b[5] = byte(len(m.Ahead))
	b = append(b, st.Current...)
	b = append(b, m.Source...)
	put := func(p readingPage) bool {
		for _, n := range []int{p.Start, p.End, p.Through} {
			if n < 0 || int(uint32(n)) != n {
				return false
			}
			b = binary.LittleEndian.AppendUint32(b, uint32(n))
		}
		return true
	}
	if !put(m.position()) {
		return json.Marshal(st)
	}
	for _, pages := range [][]readingPage{m.Trail, m.Ahead} {
		for _, p := range pages {
			if !put(p) {
				return json.Marshal(st)
			}
		}
	}
	return b, nil
}
func decodeState(b []byte, st *State) error {
	if len(b) == 0 || b[0] != 1 {
		return json.Unmarshal(b, st)
	}
	bad := errors.New("invalid bookmark")
	if len(b) < 6 {
		return bad
	}
	a, s, t, h := int(b[2]), int(b[3]), int(b[4]), int(b[5])
	if len(b) != 6+a+s+12*(1+t+h) || t > historyLimit || h > historyLimit {
		return bad
	}
	st.SingleSegment = b[1] != 0
	st.Current = string(b[6 : 6+a])
	m := bookmark{Source: string(b[6+a : 6+a+s])}
	b = b[6+a+s:]
	take := func() readingPage {
		u := binary.LittleEndian.Uint32
		p := readingPage{span{int(u(b)), int(u(b[4:]))}, int(u(b[8:]))}
		b = b[12:]
		return p
	}
	m.setPosition(take())
	for i := 0; i < t; i++ {
		m.Trail = append(m.Trail, take())
	}
	for i := 0; i < h; i++ {
		m.Ahead = append(m.Ahead, take())
	}
	st.Bookmarks = map[string]bookmark{st.Current: m}
	return nil
}
