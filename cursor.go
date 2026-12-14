package main

import (
	"crypto/rand"
	"encoding/hex"
	"sync"
	"time"

	"github.com/relspeek-com/granitedb/graph"
)

const (
	defaultQueryBatchSize = 100
	maxQueryBatchSize     = 1000
	queryCursorTTL        = 30 * time.Second
)

type queryCursor struct {
	mutex   sync.Mutex
	rows    <-chan graph.Binding
	pending []graph.Binding
	offset  int

	expires time.Time // guarded by cursorManager.mutex
	active  int       // guarded by cursorManager.mutex
}

type cursorManager struct {
	mutex   sync.Mutex
	cursors map[string]*queryCursor
}

func newCursorManager() *cursorManager {
	return &cursorManager{
		cursors: make(map[string]*queryCursor),
	}
}

func (m *cursorManager) add(rows <-chan graph.Binding) (string, error) {
	id, err := newCursorID()
	if err != nil {
		return "", err
	}

	m.mutex.Lock()
	m.cursors[id] = &queryCursor{
		rows:    rows,
		expires: time.Now().Add(queryCursorTTL),
	}
	m.mutex.Unlock()

	return id, nil
}

func (m *cursorManager) acquire(id string) (*queryCursor, bool) {
	m.mutex.Lock()

	cursor, ok := m.cursors[id]
	if ok && cursor.active == 0 && time.Now().After(cursor.expires) {
		delete(m.cursors, id)
		ok = false
		go drainRows(cursor.rows)
	}

	if ok {
		cursor.active++
		cursor.expires = time.Now().Add(queryCursorTTL)
	}

	m.mutex.Unlock()
	if !ok {
		return nil, false
	}
	cursor.mutex.Lock()

	return cursor, true
}

func (m *cursorManager) release(cursor *queryCursor) {
	cursor.mutex.Unlock()
	m.mutex.Lock()

	if cursor.active > 0 {
		cursor.active--
	}

	if cursor.active == 0 {
		cursor.expires = time.Now().Add(queryCursorTTL)
	}

	m.mutex.Unlock()
}

func (m *cursorManager) remove(id string, cursor *queryCursor, drain bool) {
	m.mutex.Lock()
	if m.cursors[id] == cursor {
		delete(m.cursors, id)
	}

	m.mutex.Unlock()
	if drain {
		go drainRows(cursor.rows)
	}
}

func (m *cursorManager) discard(id string, drain bool) {
	m.mutex.Lock()

	cursor := m.cursors[id]
	delete(m.cursors, id)

	m.mutex.Unlock()
	if drain && cursor != nil {
		go drainRows(cursor.rows)
	}
}

func (m *cursorManager) reapExpired() {
	now := time.Now()
	var expired []<-chan graph.Binding
	m.mutex.Lock()

	for id, cursor := range m.cursors {
		if cursor.active == 0 && now.After(cursor.expires) {
			delete(m.cursors, id)
			expired = append(expired, cursor.rows)
		}
	}

	m.mutex.Unlock()
	for _, rows := range expired {
		go drainRows(rows)
	}
}

func drainRows(rows <-chan graph.Binding) {
	for range rows {
	}
}

func newCursorID() (string, error) {
	var token [24]byte
	if _, err := rand.Read(token[:]); err != nil {
		return "", err
	}

	return hex.EncodeToString(token[:]), nil
}
