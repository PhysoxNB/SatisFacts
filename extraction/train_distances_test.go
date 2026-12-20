package extraction

import (
	"math"
	"testing"

	"satisfacts/parser"
)

// A - B - C in a row, 100 m each, with signals between A and B.
func lineWithSignals(signals map[string]*SignalInfo) *trackGraph {
	e := NewExtractedData(false)
	for i, name := range []string{"A", "B", "C"} {
		x := float64(i) * 100
		e.rawTrackSegments[name] = &TrackSegment{
			Length: 100, HasEndpoints: true,
			Conn0: name + ".TrackConnection0", Conn1: name + ".TrackConnection1",
			Conn0Pos: [3]float64{x, 1, 0}, Conn1Pos: [3]float64{x + 100, 1, 0},
		}
	}
	e.rawTrackConns["A.TrackConnection1"] = &TrackConn{ConnectedTo: []string{"B.TrackConnection0"}}
	e.rawTrackConns["B.TrackConnection1"] = &TrackConn{ConnectedTo: []string{"C.TrackConnection0"}}
	e.rawSignals = signals
	return e.buildTrackGraph()
}

func TestSignalDirections(t *testing.T) {
	east := &SignalInfo{Observed: []string{"A.TrackConnection1"}, Guarded: []string{"B.TrackConnection0"}}
	west := &SignalInfo{Observed: []string{"B.TrackConnection0"}, Guarded: []string{"A.TrackConnection1"}}
	a, c := trackStop{track: "A", found: true}, trackStop{track: "C", found: true}

	oneWay := lineWithSignals(map[string]*SignalInfo{"east": east})
	if d := oneWay.stopDistance(a, c); d != 100 {
		t.Errorf("one signal, with it: got %v m, want 100", d)
	}
	if d := oneWay.stopDistance(c, a); d != 0 {
		t.Errorf("one signal, against it: got %v m, want no route", d)
	}

	twoWay := lineWithSignals(map[string]*SignalInfo{"east": east, "west": west})
	if there, back := twoWay.stopDistance(a, c), twoWay.stopDistance(c, a); there != 100 || back != 100 {
		t.Errorf("facing signals: got %v m and %v m, want 100 both ways", there, back)
	}
}

func TestStopUsesOwnTrack(t *testing.T) {
	g := lineWithSignals(nil)
	// Sits right at the end of C, but belongs to A.
	nodes := g.stopNodes(trackStop{track: "A", pos: [3]float64{300, 1, 0}, found: true})
	if len(nodes) != 2 || nodes[0] != g.nodeIdx["A.TrackConnection0"] || nodes[1] != g.nodeIdx["A.TrackConnection1"] {
		t.Errorf("got nodes %v, want both ends of A", nodes)
	}
	if d := g.stopDistance(trackStop{track: "A", found: true}, trackStop{}); d != 0 {
		t.Errorf("missing station: got %v m, want 0", d)
	}
}

func TestSplineLength(t *testing.T) {
	vec := func(x float64) map[string]interface{} {
		return map[string]interface{}{"value": map[string]float64{"x": x, "y": 0, "z": 0}}
	}
	// Two points 10 m apart on a straight line, only the tangents change.
	length := func(tangent float64) float64 {
		point := func(x float64) map[string]interface{} {
			return map[string]interface{}{"Location": vec(x), "LeaveTangent": vec(tangent), "ArriveTangent": vec(tangent)}
		}
		return CalculateSplineLength(parser.Property{Value: []interface{}{point(0), point(1000)}})
	}
	if got := length(1000); math.Abs(got-10) > 0.001 {
		t.Errorf("straight piece: got %v m, want 10", got)
	}
	if got := length(10000); got < 11 {
		t.Errorf("overshooting piece: got %v m, want clearly more than 10", got)
	}
}
