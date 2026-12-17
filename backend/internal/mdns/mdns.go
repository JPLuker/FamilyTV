// Package mdns announces one DNS-SD service on the home network, so the
// Montessori app on a TV can find the computer app without an address typed in.
// It answers only questions about its own service and never forwards anything.
package mdns

import (
	"context"
	"encoding/binary"
	"errors"
	"net"
	"strings"
	"time"
)

const (
	typeA   = 1
	typePTR = 12
	typeTXT = 16
	typeSRV = 33
	typeANY = 255
	classIN = 1
	// cacheFlush marks records only this computer answers for.
	cacheFlush = 0x8000
	ttl        = 120
)

var group = &net.UDPAddr{IP: net.IPv4(224, 0, 0, 251), Port: 5353}

// Service is what Montessori announces.
type Service struct {
	Instance string // "Montessori on Kitchen PC"
	Type     string // "_montessori._tcp"
	Host     string // "montessori-1a2b3c" (".local." is added)
	Port     int
	// IP and TXT are read for every answer, so a new address after a
	// network change is announced without a restart.
	IP  func() net.IP
	TXT func() []string
}

func (s Service) typeName() string     { return s.Type + ".local." }
func (s Service) instanceName() string { return s.Instance + "." + s.typeName() }
func (s Service) hostName() string     { return s.Host + ".local." }

// Serve answers questions until ctx ends. It announces the service when it
// starts, as DNS-SD expects, so listening TVs see it straight away.
func Serve(ctx context.Context, s Service) error {
	conn, err := net.ListenMulticastUDP("udp4", nil, group)
	if err != nil {
		return err
	}
	go func() { <-ctx.Done(); conn.Close() }()
	go func() {
		for _, wait := range []time.Duration{0, time.Second, 3 * time.Second} {
			select {
			case <-ctx.Done():
				return
			case <-time.After(wait):
			}
			if b := s.announcement(); b != nil {
				_, _ = conn.WriteToUDP(b, group)
			}
		}
	}()
	buf := make([]byte, 9000)
	for {
		n, from, err := conn.ReadFromUDP(buf)
		if err != nil {
			if ctx.Err() != nil {
				return nil
			}
			var ne net.Error
			if errors.As(err, &ne) && ne.Timeout() {
				continue
			}
			return err
		}
		reply, unicast := s.Answer(buf[:n])
		if reply == nil {
			continue
		}
		if unicast || from.Port != 5353 {
			_, _ = conn.WriteToUDP(reply, from)
		}
		if from.Port == 5353 {
			_, _ = conn.WriteToUDP(reply, group)
		}
	}
}

type question struct {
	name  string
	qtype uint16
	qu    bool
}

// Answer returns the reply to an mDNS query, or nil when it isn't about this
// service. unicast reports that the asker wants the reply sent to it directly.
func (s Service) Answer(packet []byte) (reply []byte, unicast bool) {
	if len(packet) < 12 || packet[2]&0x80 != 0 { // too short, or a response
		return nil, false
	}
	count := int(binary.BigEndian.Uint16(packet[4:6]))
	offset := 12
	var questions []question
	for i := 0; i < count && i < 16; i++ {
		name, next, ok := readName(packet, offset)
		if !ok || next+4 > len(packet) {
			return nil, false
		}
		qtype := binary.BigEndian.Uint16(packet[next : next+2])
		qclass := binary.BigEndian.Uint16(packet[next+2 : next+4])
		questions = append(questions, question{strings.ToLower(name), qtype, qclass&0x8000 != 0})
		offset = next + 4
	}
	var answers, extra []record
	ip := s.ip()
	for _, q := range questions {
		switch q.name {
		case strings.ToLower(s.typeName()):
			if q.qtype == typePTR || q.qtype == typeANY {
				answers = append(answers, s.ptr())
				extra = append(extra, s.srv(), s.txt())
				if ip != nil {
					extra = append(extra, s.a(ip))
				}
			}
		case "_services._dns-sd._udp.local.":
			if q.qtype == typePTR || q.qtype == typeANY {
				answers = append(answers, record{name: q.name, rtype: typePTR, class: classIN, data: encodeName(s.typeName())})
			}
		case strings.ToLower(s.instanceName()):
			if q.qtype == typeSRV || q.qtype == typeANY {
				answers = append(answers, s.srv())
			}
			if q.qtype == typeTXT || q.qtype == typeANY {
				answers = append(answers, s.txt())
			}
			if ip != nil && q.qtype != typeTXT {
				extra = append(extra, s.a(ip))
			}
		case strings.ToLower(s.hostName()):
			if ip != nil && (q.qtype == typeA || q.qtype == typeANY) {
				answers = append(answers, s.a(ip))
			}
		default:
			continue
		}
		unicast = unicast || q.qu
	}
	if len(answers) == 0 {
		return nil, false
	}
	return message(answers, extra), unicast
}

func (s Service) announcement() []byte {
	ip := s.ip()
	if ip == nil {
		return nil
	}
	return message([]record{s.ptr(), s.srv(), s.txt(), s.a(ip)}, nil)
}

func (s Service) ip() net.IP {
	if s.IP == nil {
		return nil
	}
	return s.IP().To4()
}

type record struct {
	name  string
	rtype uint16
	class uint16
	data  []byte
}

func (s Service) ptr() record {
	return record{s.typeName(), typePTR, classIN, encodeName(s.instanceName())}
}
func (s Service) srv() record {
	data := make([]byte, 6)
	binary.BigEndian.PutUint16(data[4:], uint16(s.Port))
	return record{s.instanceName(), typeSRV, classIN | cacheFlush, append(data, encodeName(s.hostName())...)}
}
func (s Service) txt() record {
	var data []byte
	if s.TXT != nil {
		for _, entry := range s.TXT() {
			if len(entry) > 255 {
				continue
			}
			data = append(data, byte(len(entry)))
			data = append(data, entry...)
		}
	}
	if len(data) == 0 {
		data = []byte{0}
	}
	return record{s.instanceName(), typeTXT, classIN | cacheFlush, data}
}
func (s Service) a(ip net.IP) record {
	return record{s.hostName(), typeA, classIN | cacheFlush, []byte(ip.To4())}
}

func message(answers, extra []record) []byte {
	b := make([]byte, 12)
	binary.BigEndian.PutUint16(b[2:], 0x8400) // response, authoritative
	binary.BigEndian.PutUint16(b[6:], uint16(len(answers)))
	binary.BigEndian.PutUint16(b[10:], uint16(len(extra)))
	for _, r := range append(answers, extra...) {
		b = append(b, encodeName(r.name)...)
		var head [10]byte
		binary.BigEndian.PutUint16(head[0:], r.rtype)
		binary.BigEndian.PutUint16(head[2:], r.class)
		binary.BigEndian.PutUint32(head[4:], ttl)
		binary.BigEndian.PutUint16(head[8:], uint16(len(r.data)))
		b = append(b, head[:]...)
		b = append(b, r.data...)
	}
	return b
}

// encodeName writes a name without compression. A label keeps its dots and
// spaces only where they belong to the instance name, which DNS-SD allows.
func encodeName(name string) []byte {
	var b []byte
	for _, label := range splitName(name) {
		if len(label) > 63 {
			label = label[:63]
		}
		b = append(b, byte(len(label)))
		b = append(b, label...)
	}
	return append(b, 0)
}

// splitName splits on dots. Instance names come from Service.Instance and
// carry no dots, so plain splitting is enough here.
func splitName(name string) []string {
	var labels []string
	for _, part := range strings.Split(strings.TrimSuffix(name, "."), ".") {
		if part != "" {
			labels = append(labels, part)
		}
	}
	return labels
}

// readName reads a possibly compressed name and returns it with a trailing
// dot, and the offset just after it in the packet.
func readName(packet []byte, offset int) (string, int, bool) {
	var labels []string
	next, jumps := -1, 0
	for {
		if offset >= len(packet) {
			return "", 0, false
		}
		length := int(packet[offset])
		switch {
		case length == 0:
			if next < 0 {
				next = offset + 1
			}
			return strings.Join(labels, ".") + ".", next, true
		case length&0xC0 == 0xC0:
			if offset+1 >= len(packet) || jumps > 8 {
				return "", 0, false
			}
			if next < 0 {
				next = offset + 2
			}
			offset = int(binary.BigEndian.Uint16(packet[offset:offset+2]) & 0x3FFF)
			jumps++
		case length&0xC0 != 0:
			return "", 0, false
		default:
			if offset+1+length > len(packet) {
				return "", 0, false
			}
			labels = append(labels, string(packet[offset+1:offset+1+length]))
			offset += 1 + length
		}
	}
}
