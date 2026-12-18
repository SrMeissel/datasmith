import os
import sqlite3
import sys

if len(sys.argv) < 2 or not os.path.isfile(sys.argv[1]):
    print("file not found")
    sys.exit(1)

SAMPLE_DATA = [
    (
        "Docker Networking Debug",
        [
            ("user", "Why can't my container reach http://ollama:11434?"),
            ("assistant", "Make sure both containers are on the same custom Docker bridge network."),
        ],
    ),
    (
        "Bubble Tea v2 Migration",
        [
            ("user", "What changed with View() in Bubble Tea v2?"),
            ("assistant", "View() now returns a tea.View struct instead of a plain string."),
        ],
    ),
    (
        "SQLite Schema Notes",
        [
            ("user", "Does SQLite enforce foreign keys by default?"),
            ("assistant", "No, you need to run PRAGMA foreign_keys = ON; on each connection."),
        ],
    ),
]

conn = sqlite3.connect(sys.argv[1])
cur = conn.cursor()

cur.execute("INSERT OR IGNORE INTO projects (id, user_id, name) VALUES (0, NULL, 'Default Project')")

for name, messages in SAMPLE_DATA:
    cur.execute("INSERT INTO chats (project_id, name) VALUES (0, ?)", (name,))
    chat_id = cur.lastrowid
    cur.executemany(
        "INSERT INTO messages (chat_id, role, content) VALUES (?, ?, ?)",
        [(chat_id, role, content) for role, content in messages],
    )

conn.commit()
conn.close()
