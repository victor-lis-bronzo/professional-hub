package ratelimit

import (
	"fmt"
	"testing"
	"time"
)

func TestCotaPorEnderecoNaoBloqueiaOsOutros(t *testing.T) {
	now := time.Now()
	k := New(2, 0, time.Minute)
	k.now = func() time.Time { return now }
	for i := 0; i < 50; i++ {
		ok, _ := k.Allow("203.0.113.7")
		if ok != (i < 2) {
			t.Fatalf("chamada %d: %v", i, ok)
		}
	}
	if ok, _ := k.Allow("198.51.100.1"); !ok {
		t.Error("um endereço bloqueou outro")
	}
	now = now.Add(time.Minute)
	if ok, _ := k.Allow("203.0.113.7"); !ok {
		t.Error("janela nova deveria liberar")
	}
}

func TestTetoSomadoEIPv6(t *testing.T) {
	k := New(1, 3, time.Minute)
	passaram := 0
	for i := 0; i < 10; i++ {
		if ok, _ := k.Allow(fmt.Sprintf("192.0.2.%d", i)); ok {
			passaram++
		}
	}
	if passaram != 3 {
		t.Errorf("passaram %d, teto 3", passaram)
	}
	if Key("2001:db8:1:2::a") != Key("2001:db8:1:2:ffff::b") {
		t.Error("mesmo /64 deveria dividir a cota")
	}
}
