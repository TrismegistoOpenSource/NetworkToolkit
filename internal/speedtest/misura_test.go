// SPDX-License-Identifier: MIT

package speedtest

import (
	"context"
	"errors"
	"testing"
	"time"
)

// contatoriFinti dà le letture una dopo l'altra; finite quelle, dà sempre l'ultima.
type contatoriFinti struct {
	letture []error // nil = lettura buona
	i       int
}

func (c *contatoriFinti) Read() (uint64, uint64, error) {
	e := c.letture[min(c.i, len(c.letture)-1)]
	c.i++
	if e != nil {
		return 0, 0, e
	}
	return uint64(c.i) * 1000, 0, nil
}

func provaMisura(c Counters) error {
	ctx, stop := context.WithTimeout(context.Background(), 2*time.Second)
	defer stop()
	out := make(chan Sample, 100)
	return misura(ctx, c, out, 5*time.Millisecond)
}

func TestMisuraSiFermaDopoTreLettureFallite(t *testing.T) {
	guasto := errors.New("scheda sparita")
	// la prima lettura va bene, poi sempre errore
	if err := provaMisura(&contatoriFinti{letture: []error{nil, guasto}}); err == nil {
		t.Fatal("tre errori di fila non hanno fermato la misura")
	}
}

func TestMisuraTolleraUnErroreIsolato(t *testing.T) {
	guasto := errors.New("lettura sbagliata")
	// due errori e poi di nuovo buone: non deve fermarsi (si ferma solo il tempo massimo)
	c := &contatoriFinti{letture: []error{nil, guasto, guasto, nil}}
	if err := provaMisura(c); err != nil {
		t.Fatalf("misura fermata da errori isolati: %v", err)
	}
}
