package store

import "strings"

func (s Store) AddMCPToken(user int64, name string, hash []byte) error {
	name = strings.TrimSpace(name)
	if name == "" {
		return ErrNoTitle
	}

	_, err := s.db.Exec(`INSERT INTO mcp_tokens (user_id, name, hash) VALUES (?, ?, ?)`, user, name, hash)
	return err
}

// MCPTokens are those of the user, the newest first.
func (s Store) MCPTokens(user int64) ([]MCPToken, error) {
	rows, err := s.db.Query(`SELECT id, name FROM mcp_tokens WHERE user_id = ? ORDER BY id DESC`, user)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	tokens := []MCPToken{}
	for rows.Next() {
		var token MCPToken
		if err := rows.Scan(&token.ID, &token.Name); err != nil {
			return nil, err
		}
		tokens = append(tokens, token)
	}

	return tokens, rows.Err()
}

// RemoveMCPToken removes a token of this user, not of anybody else.
func (s Store) RemoveMCPToken(user, id int64) error {
	return changed(s.db.Exec(`DELETE FROM mcp_tokens WHERE id = ? AND user_id = ?`, id, user))
}

// MCPTokenKnown tells whether somebody has this token.
func (s Store) MCPTokenKnown(hash []byte) (bool, error) {
	var known bool
	err := s.db.QueryRow(`SELECT EXISTS (SELECT 1 FROM mcp_tokens WHERE hash = ?)`, hash).Scan(&known)
	return known, err
}
