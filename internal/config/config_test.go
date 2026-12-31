package config

import (
	"path/filepath"
	"testing"
)

func TestChaveDoColetor(t *testing.T) {
	for value, want := range map[string]bool{"": true, "1": true, "0": false} {
		t.Setenv("HUB_COLLECTOR", value)
		c, err := Load(filepath.Join(t.TempDir(), ".env"))
		if err != nil || c.Collector != want {
			t.Errorf("%q = %v %v", value, c.Collector, err)
		}
	}
	// quem escreveu "off" quis desligar: melhor não subir do que coletar assim mesmo
	t.Setenv("HUB_COLLECTOR", "off")
	if _, err := Load(filepath.Join(t.TempDir(), ".env")); err == nil {
		t.Error(`aceitou "off"`)
	}
}
