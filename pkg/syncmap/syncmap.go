// Package syncmap fornece um mapa seguro para uso concorrente.
//
// Os ponteiros de clientes (clientPointer, myClientPointer) e os canais de
// encerramento (killChannel) são compartilhados por todas as instâncias e
// acessados por várias goroutines ao mesmo tempo (handlers HTTP, a goroutine
// de cada instância, o dispatch do whatsmeow). Com um map comum isso causava
// `fatal error: concurrent map writes` e derrubava o processo inteiro.
package syncmap

import "sync"

// Map é um map[string]V protegido por RWMutex. O valor zero não é utilizável: use New.
type Map[V any] struct {
	mu sync.RWMutex
	m  map[string]V
}

// New cria um mapa vazio.
func New[V any]() *Map[V] {
	return &Map[V]{m: make(map[string]V)}
}

// Get devolve o valor da chave, ou o valor zero de V (nil para ponteiros e canais) se não existir.
func (s *Map[V]) Get(key string) V {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.m[key]
}

// Load devolve o valor e se a chave existe.
func (s *Map[V]) Load(key string) (V, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	v, ok := s.m[key]
	return v, ok
}

// Store grava o valor da chave.
func (s *Map[V]) Store(key string, value V) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.m[key] = value
}

// Delete remove a chave (sem efeito se não existir).
func (s *Map[V]) Delete(key string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	delete(s.m, key)
}

// LoadAndDelete remove a chave e devolve o valor que estava nela. Útil quando só
// quem retirou o valor deve agir sobre ele (por exemplo, fechar um canal uma única vez).
func (s *Map[V]) LoadAndDelete(key string) (V, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	v, ok := s.m[key]
	if ok {
		delete(s.m, key)
	}
	return v, ok
}

// Len devolve a quantidade de chaves.
func (s *Map[V]) Len() int {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return len(s.m)
}
