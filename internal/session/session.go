// Package session holds the mutable authentication state shared by a client
// and all the copies returned by its WithContext method.
package session

import (
	"sync"

	"github.com/RaoH37/gosoap/v2/zimbraCommon"
	"github.com/RaoH37/gosoap/v2/zimbraConnector"
)

// Session is safe for concurrent use. Every mutation also refreshes the SOAP
// header of the connector, under the same lock, so that the header always
// reflects a consistent state.
type Session struct {
	mu        sync.RWMutex
	connector *zimbraConnector.Connector
	token     *zimbraCommon.Token
	serverID  string
	account   *zimbraCommon.ByNode
}

// New returns a session bound to connector.
func New(connector *zimbraConnector.Connector, serverID string) *Session {
	return &Session{connector: connector, serverID: serverID}
}

// SetToken stores the token and updates the connector header. When onUpdate is
// not nil, it is called with the parsed token while the lock is held, which lets
// the caller mirror the token into a legacy field without a data race.
func (s *Session) SetToken(rawToken string, onUpdate func(*zimbraCommon.Token)) {
	token := zimbraCommon.NewToken(rawToken)

	s.mu.Lock()
	defer s.mu.Unlock()

	s.token = token
	if onUpdate != nil {
		onUpdate(token)
	}
	s.refreshHeaderLocked()
}

// Token returns the current token, or nil when none was set. The returned
// value is immutable and can be shared.
func (s *Session) Token() *zimbraCommon.Token {
	s.mu.RLock()
	defer s.mu.RUnlock()

	return s.token
}

// RawToken returns the current raw token, or "" when none was set.
func (s *Session) RawToken() string {
	if token := s.Token(); token != nil {
		return token.String()
	}

	return ""
}

// SetServerID sets the targetServer sent in the SOAP header.
func (s *Session) SetServerID(serverID string) {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.serverID = serverID
	s.refreshHeaderLocked()
}

// ServerID returns the targetServer sent in the SOAP header.
func (s *Session) ServerID() string {
	s.mu.RLock()
	defer s.mu.RUnlock()

	return s.serverID
}

// SetAccount sets the account context sent in the SOAP header.
func (s *Session) SetAccount(account *zimbraCommon.ByNode) {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.account = account
	s.refreshHeaderLocked()
}

// ReadLocked runs f while holding the read lock. Clients use it to copy
// themselves without racing with SetToken's onUpdate callback.
func (s *Session) ReadLocked(f func()) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	f()
}

func (s *Session) refreshHeaderLocked() {
	rawToken := ""
	if s.token != nil {
		rawToken = s.token.String()
	}

	s.connector.SetHeaderContext(rawToken, s.serverID, s.account)
}
