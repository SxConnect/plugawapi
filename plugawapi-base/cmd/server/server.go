package main

import (
	"bytes"
	"context"
	"database/sql"
	"net/http"
	"os"
	"log/slog"
	"time"

	"go.mau.fi/whatsmeow/store"
	"go.mau.fi/whatsmeow/store/sqlstore"
	waLog "go.mau.fi/whatsmeow/util/log"
	_ "modernc.org/sqlite"
	_ "github.com/jackc/pgx/v5/stdlib"
)

type server struct {
	broker    *Broker
	sessions  *SessionManager
	chatStore *chatStore
	redis     *redisClient
	sip       *sipGateway
	log       *slog.Logger
	staticDir string
}

func openDB(dbPath string) (*sql.DB, error) {
	if url := os.Getenv("DATABASE_URL"); url != "" {
		db, err := sql.Open("pgx", url)
		if err != nil {
			return nil, err
		}
		db.SetMaxOpenConns(10)
		return db, nil
	}
	dsn := "file:" + dbPath + "?_pragma=foreign_keys(1)&_pragma=busy_timeout(10000)&_pragma=journal_mode(WAL)"
	db, err := sql.Open("sqlite", dsn)
	if err != nil {
		return nil, err
	}
	db.SetMaxOpenConns(4)
	return db, nil
}

func newServer(ctx context.Context, dbPath, staticDir string, maxCalls int, log *slog.Logger) (*server, error) {
	db, err := openDB(dbPath)
	if err != nil {
		return nil, err
	}
	chatPath := dbPath
	if len(chatPath) > 3 && chatPath[len(chatPath)-3:] == ".db" {
		chatPath = chatPath[:len(chatPath)-3] + "_chat.db"
	} else {
		chatPath = chatPath + "_chat"
	}
	var chatDB *sql.DB
	if os.Getenv("DATABASE_URL") != "" {
		chatDB = db
	} else {
		chatPath := dbPath
		if len(chatPath) > 3 && chatPath[len(chatPath)-3:] == ".db" {
			chatPath = chatPath[:len(chatPath)-3] + "_chat.db"
		} else {
			chatPath = chatPath + "_chat"
		}
		var err error
		chatDB, err = openDB(chatPath)
		if err != nil {
			return nil, err
		}
	}
	_, _ = chatDB.Exec(`CREATE TABLE IF NOT EXISTS messages (
		id TEXT PRIMARY KEY,
		session_id TEXT NOT NULL,
		chat_jid TEXT NOT NULL,
		sender_jid TEXT,
		content TEXT,
		media_type TEXT,
		media_url TEXT,
		timestamp TEXT,
		is_from_me INTEGER,
		created_at TEXT
	)`)
	_, _ = chatDB.Exec(`CREATE INDEX IF NOT EXISTS idx_messages_session_chat ON messages(session_id, chat_jid)`)
	_, _ = chatDB.Exec(`CREATE INDEX IF NOT EXISTS idx_messages_session ON messages(session_id)`)
	_, _ = chatDB.Exec(`CREATE TABLE IF NOT EXISTS contacts (
		session_id TEXT NOT NULL,
		jid TEXT NOT NULL,
		name TEXT,
		PRIMARY KEY (session_id, jid)
	)`)
	_, _ = chatDB.Exec(`CREATE INDEX IF NOT EXISTS idx_contacts_session ON contacts(session_id)`)
	cs := newChatStore(chatDB)
	rc := newRedisClient()
	if rc != nil {
		log.Info("Redis connected")
	}
	store.SetOSInfo("PlugaWAPI", [3]uint32{0, 1, 0})
	dialect := "sqlite3"
	if os.Getenv("DATABASE_URL") != "" {
		dialect = "postgres"
	}
	container := sqlstore.NewWithDB(db, dialect, waLog.Noop)
	if err := container.Upgrade(ctx); err != nil {
		return nil, err
	}
	// chat storage

	store, err := newSessionStore(ctx, db)
	if err != nil {
		return nil, err
	}

	waLogger := waLog.Noop
	if log.Enabled(ctx, slog.LevelDebug) {
		waLogger = waLog.Stdout("WA", "INFO", true)
	}

	broker := NewBroker()
	mgr := newSessionManager(ctx, container, broker, store, waLogger, log, maxCalls, cs)
	broker.SnapshotFn = mgr.snapshotEvents

	gw, _ := newSipGateway(log, ":5060")
	go func() { _ = gw.start(ctx) }()
	// DLQ worker
	if rc != nil {
		go func() {
			for {
				time.Sleep(10 * time.Second)
				payload := rc.dlqPop()
				if payload == nil {
					continue
				}
				// retry delivery
				url := os.Getenv("PLUGAWAPI_WEBHOOK_URL")
				if url == "" {
					continue
				}
				resp, err := http.Post(url, "application/json", bytes.NewReader(payload))
				if err != nil || resp.StatusCode >= 300 {
					rc.dlqPush(payload)
				}
				if resp != nil { resp.Body.Close() }
			}
		}()
	}
	return &server{broker: broker, sessions: mgr, chatStore: cs, redis: rc, sip: gw, log: log, staticDir: staticDir}, nil
}
