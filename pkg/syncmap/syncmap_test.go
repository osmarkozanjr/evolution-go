package syncmap

import (
	"strconv"
	"sync"
	"testing"
)

func TestOperacoesBasicas(t *testing.T) {
	m := New[*int]()
	if m.Get("x") != nil {
		t.Fatal("chave ausente deve devolver nil")
	}
	v := 7
	m.Store("x", &v)
	if got, ok := m.Load("x"); !ok || *got != 7 {
		t.Fatal("Load deveria achar o valor gravado")
	}
	if got, ok := m.LoadAndDelete("x"); !ok || *got != 7 {
		t.Fatal("LoadAndDelete deveria devolver o valor")
	}
	if _, ok := m.LoadAndDelete("x"); ok {
		t.Fatal("segundo LoadAndDelete não deve achar nada")
	}
	m.Delete("inexistente") // não pode entrar em pânico
}

// Reproduz o cenário que derrubava o Evolution Go: várias goroutines apagando e
// gravando a mesma chave ao mesmo tempo, com leituras concorrentes. Rode com -race.
func TestAcessoConcorrente(t *testing.T) {
	m := New[chan bool]()
	var wg sync.WaitGroup
	for g := 0; g < 16; g++ {
		wg.Add(1)
		go func(g int) {
			defer wg.Done()
			for i := 0; i < 2000; i++ {
				k := "inst-" + strconv.Itoa(i%4)
				switch (g + i) % 4 {
				case 0:
					m.Store(k, make(chan bool))
				case 1:
					m.Delete(k)
				case 2:
					_ = m.Get(k)
				case 3:
					if ch, ok := m.LoadAndDelete(k); ok {
						close(ch) // só quem retirou fecha: nunca fecha duas vezes
					}
				}
			}
		}(g)
	}
	wg.Wait()
	_ = m.Len()
}
