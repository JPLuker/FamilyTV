package mdns

import (
	"encoding/binary"
	"net"
	"strings"
	"testing"
)

func testService() Service {
	return Service{
		Instance: "Montessori on Kitchen PC",
		Type:     "_montessori._tcp",
		Host:     "montessori-abc123",
		Port:     8443,
		IP:       func() net.IP { return net.IPv4(192, 168, 1, 20) },
		TXT:      func() []string { return []string{"origin=https://192.168.1.20:8443", "fp=00ff"} },
	}
}

func query(name string, qtype uint16, qu bool) []byte {
	b := make([]byte, 12)
	binary.BigEndian.PutUint16(b[4:], 1)
	b = append(b, encodeName(name)...)
	class := uint16(classIN)
	if qu {
		class |= 0x8000
	}
	return binary.BigEndian.AppendUint16(binary.BigEndian.AppendUint16(b, qtype), class)
}

type parsed struct {
	name  string
	rtype uint16
	data  []byte
}

func parse(t *testing.T, b []byte) (answers, extra []parsed) {
	t.Helper()
	if binary.BigEndian.Uint16(b[2:]) != 0x8400 {
		t.Fatal("not an authoritative response")
	}
	an, ar := int(binary.BigEndian.Uint16(b[6:])), int(binary.BigEndian.Uint16(b[10:]))
	offset := 12
	for i := 0; i < an+ar; i++ {
		name, next, ok := readName(b, offset)
		if !ok {
			t.Fatal("bad name in response")
		}
		rtype := binary.BigEndian.Uint16(b[next:])
		length := int(binary.BigEndian.Uint16(b[next+8:]))
		r := parsed{name, rtype, b[next+10 : next+10+length]}
		if i < an {
			answers = append(answers, r)
		} else {
			extra = append(extra, r)
		}
		offset = next + 10 + length
	}
	return answers, extra
}

func TestTVsFindTheServiceAndItsAddress(t *testing.T) {
	s := testService()
	reply, unicast := s.Answer(query("_montessori._tcp.local.", typePTR, false))
	if reply == nil || unicast {
		t.Fatal("no multicast answer to the service question")
	}
	answers, extra := parse(t, reply)
	if len(answers) != 1 || answers[0].rtype != typePTR {
		t.Fatalf("answers %+v", answers)
	}
	if name, _, _ := readName(answers[0].data, 0); name != "Montessori on Kitchen PC._montessori._tcp.local." {
		t.Fatal(name)
	}
	var sawTXT, sawSRV, sawA bool
	for _, r := range extra {
		switch r.rtype {
		case typeTXT:
			sawTXT = strings.Contains(string(r.data), "origin=https://192.168.1.20:8443") && strings.Contains(string(r.data), "fp=00ff")
		case typeSRV:
			sawSRV = binary.BigEndian.Uint16(r.data[4:]) == 8443
		case typeA:
			sawA = net.IP(r.data).Equal(net.IPv4(192, 168, 1, 20))
		}
	}
	if !sawTXT || !sawSRV || !sawA {
		t.Fatal("missing TXT, SRV or address", sawTXT, sawSRV, sawA)
	}
}

func TestResolvingTheInstanceAndHost(t *testing.T) {
	s := testService()
	reply, unicast := s.Answer(query("montessori on kitchen pc._montessori._tcp.local.", typeANY, true))
	if reply == nil || !unicast {
		t.Fatal("expected a direct answer for a QU question")
	}
	answers, _ := parse(t, reply)
	if len(answers) != 2 {
		t.Fatalf("want SRV and TXT, got %+v", answers)
	}
	reply, _ = s.Answer(query("montessori-abc123.local.", typeA, false))
	answers, _ = parse(t, reply)
	if len(answers) != 1 || !net.IP(answers[0].data).Equal(net.IPv4(192, 168, 1, 20)) {
		t.Fatal("host address not answered")
	}
}

func TestOtherQuestionsAndBrokenPacketsGetNoAnswer(t *testing.T) {
	s := testService()
	for name, packet := range map[string][]byte{
		"other service": query("_googlecast._tcp.local.", typePTR, false),
		"short":         {0, 0, 0},
		"response":      append([]byte{0, 0, 0x84, 0}, make([]byte, 8)...),
		"loop":          append([]byte{0, 0, 0, 0, 0, 1, 0, 0, 0, 0, 0, 0}, 0xC0, 12, 0, 12, 0, 1),
		"cut off":       query("_montessori._tcp.local.", typePTR, false)[:20],
	} {
		if reply, _ := s.Answer(packet); reply != nil {
			t.Fatal(name, "should get no answer")
		}
	}
}

func TestCompressedQuestionNames(t *testing.T) {
	// Two questions; the second points back into the first, as Android sends them.
	b := make([]byte, 12)
	binary.BigEndian.PutUint16(b[4:], 2)
	b = append(b, encodeName("_montessori._tcp.local.")...)
	b = binary.BigEndian.AppendUint16(binary.BigEndian.AppendUint16(b, typePTR), classIN)
	b = append(b, byte(len("Montessori on Kitchen PC")))
	b = append(b, "Montessori on Kitchen PC"...)
	b = append(b, 0xC0, 12)
	b = binary.BigEndian.AppendUint16(binary.BigEndian.AppendUint16(b, typeSRV), classIN)
	reply, _ := testService().Answer(b)
	answers, _ := parse(t, reply)
	if len(answers) != 2 || answers[1].rtype != typeSRV {
		t.Fatalf("%+v", answers)
	}
}
