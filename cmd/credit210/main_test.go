package main

import "testing"

func TestDrainAndReplyBarrier(t *testing.T) {
	s := State{Credit: 8}
	s.send()
	s.giveBack(3)
	if _, e := s.reply(); e == nil {
		t.Fatal("reply before drain")
	}
	if e := s.send(); e == nil {
		t.Fatal("data while pending")
	}
	if e := s.giveBack(1); e == nil {
		t.Fatal("overlap")
	}
	s.dataAck()
	n, e := s.reply()
	if e != nil || n != 4 {
		t.Fatal(n, e)
	}
	if e := s.send(); e == nil {
		t.Fatal("data before reply ack")
	}
	s.replyAck()
	if e := s.send(); e != nil {
		t.Fatal(e)
	}
}
func TestClampAndInvalidAtomic(t *testing.T) {
	s := State{Credit: 2}
	before := s
	if e := s.giveBack(-1); e == nil || s != before {
		t.Fatal(s, e)
	}
	s.giveBack(9)
	if s.Credit != 0 {
		t.Fatal(s)
	}
	s.reply()
	s.replyAck()
	if e := s.send(); e == nil {
		t.Fatal("zero")
	}
	if e := s.dataAck(); e == nil {
		t.Fatal("extra ack")
	}
	if e := s.replyAck(); e == nil {
		t.Fatal("extra reply ack")
	}
}
