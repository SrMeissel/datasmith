package main

import (
    "database/sql"
)

import _ "modernc.org/sqlite"

func initDataBase(filepath string) (*sql.DB, error) {
    db, err := sql.Open("sqlite", filepath)
    if err != nil {
        return nil, err
    }

    schema := `
    CREATE TABLE IF NOT EXISTS users (
        id INTEGER PRIMARY KEY AUTOINCREMENT,
        username TEXT UNIQUE,
        pubkey_fingerprint TEXT UNIQUE
    );
    CREATE TABLE IF NOT EXISTS projects (
        id INTEGER PRIMARY KEY AUTOINCREMENT,
        user_id INTEGER,
        name TEXT,
        FOREIGN KEY(user_id) REFERENCES users(id)
    );
    CREATE TABLE IF NOT EXISTS chats (
        id INTEGER PRIMARY KEY AUTOINCREMENT,
        project_id INTEGER,
	name TEXT NOT NULL DEFAULT 'New Chat',
        created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
        FOREIGN KEY(project_id) REFERENCES projects(id)
    );
    CREATE TABLE IF NOT EXISTS messages (
        id INTEGER PRIMARY KEY AUTOINCREMENT,
        chat_id INTEGER,
        role TEXT,
        content TEXT,
        timestamp DATETIME DEFAULT CURRENT_TIMESTAMP,
        FOREIGN KEY(chat_id) REFERENCES chats(id)
    );`

    _, err = db.Exec(schema)
    return db, err
}

//=====================================================================================================================

type Chat struct {
    ID int
    Name string
}

func listChats(db *sql.DB, projectID int) ([]Chat, error) {
    query := `
    SELECT id, name
    FROM chats
    WHERE project_id = ?
    ORDER BY id DESC
    LIMIT 15;`

    rows, err := db.Query(query, projectID)
    if err != nil {
	    return nil, err
    }

    var chats []Chat
    for rows.Next() {
	var chat Chat
	if err := rows.Scan(&chat.ID, &chat.Name); err != nil {
	    return nil, err
	}
	chats = append(chats, chat)
    }
    return chats, rows.Err()
}

func loadChat(db *sql.DB, chatID int) []Message {
    rows, err := db.Query("SELECT role, content FROM messages WHERE chat_id = ? ORDER BY id ASC", chatID)
    if err != nil {
	return []Message{}
    }
    defer rows.Close()

    var messages []Message
    for rows.Next() {
	var m Message
	rows.Scan(&m.Role, &m.Content)
	messages = append(messages, m)
    }
    return messages
}

func saveMessage(db *sql.DB, chatID int, m Message) error {
    _, err := db.Exec("INSERT INTO messages (chat_id, role, content) VALUES (?, ?, ?)", chatID, m.Role, m.Content)
    return err;
}
