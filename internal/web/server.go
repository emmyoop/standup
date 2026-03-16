package web

import (
	"encoding/json"
	"fmt"
	"html/template"
	"net/http"
	"time"

	"github.com/emmyoop/standup/internal/config"
	"github.com/emmyoop/standup/internal/reminder"
)

type StateProvider interface {
	Snapshot() reminder.Snapshot
}

type Server struct {
	ConfigPath string
	RawConfig  func() []byte
	State      StateProvider
	OnSave     func([]byte) error
}

func (s *Server) Handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/", s.handleIndex)
	mux.HandleFunc("/api/state", s.handleState)
	mux.HandleFunc("/api/config", s.handleConfig)
	return mux
}

func (s *Server) handleIndex(w http.ResponseWriter, r *http.Request) {
	tmpl := template.Must(template.New("index").Funcs(template.FuncMap{
		"formatTime": func(t time.Time) string {
			if t.IsZero() {
				return "-"
			}
			return t.Format(time.Kitchen)
		},
	}).Parse(indexHTML))

	data := struct {
		ConfigPath string
		Snapshot   reminder.Snapshot
		RawConfig  string
	}{
		ConfigPath: s.ConfigPath,
		Snapshot:   s.State.Snapshot(),
		RawConfig:  string(s.RawConfig()),
	}
	_ = tmpl.Execute(w, data)
}

func (s *Server) handleState(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(s.State.Snapshot())
}

func (s *Server) handleConfig(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write(s.RawConfig())
	case http.MethodPost:
		body := []byte(r.FormValue("config"))
		if len(body) == 0 {
			http.Error(w, "missing config", http.StatusBadRequest)
			return
		}
		if _, err := config.Save(s.ConfigPath, body); err != nil {
			http.Error(w, fmt.Sprintf("invalid config: %v", err), http.StatusBadRequest)
			return
		}
		if err := s.OnSave(body); err != nil {
			http.Error(w, fmt.Sprintf("reload failed: %v", err), http.StatusInternalServerError)
			return
		}
		http.Redirect(w, r, "/", http.StatusSeeOther)
	default:
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
	}
}

const indexHTML = `<!doctype html>
<html lang="en">
<head>
  <meta charset="utf-8">
  <meta name="viewport" content="width=device-width, initial-scale=1">
  <title>Standup</title>
  <style>
    :root {
      --bg: #f4efe7;
      --panel: #fffaf2;
      --ink: #1b1a18;
      --muted: #6f6a63;
      --accent: #0a6c5a;
      --line: #d8cdbf;
    }
    body {
      margin: 0;
      font-family: "Iowan Old Style", "Palatino Linotype", serif;
      color: var(--ink);
      background:
        radial-gradient(circle at top left, rgba(10,108,90,.18), transparent 28%),
        linear-gradient(180deg, #efe7da 0%%, #f8f4ee 100%%);
    }
    main {
      max-width: 1080px;
      margin: 0 auto;
      padding: 32px 20px 60px;
    }
    h1, h2 {
      margin: 0 0 12px;
      font-weight: 600;
    }
    .grid {
      display: grid;
      grid-template-columns: repeat(auto-fit, minmax(280px, 1fr));
      gap: 16px;
      margin: 20px 0 24px;
    }
    .panel {
      background: color-mix(in srgb, var(--panel) 92%%, white);
      border: 1px solid var(--line);
      border-radius: 18px;
      padding: 18px;
      box-shadow: 0 18px 45px rgba(67, 51, 32, .08);
    }
    .meeting {
      color: white;
      background: linear-gradient(135deg, #0a6c5a 0%%, #0f3f48 100%%);
    }
    .muted {
      color: var(--muted);
    }
    textarea {
      width: 100%%;
      min-height: 420px;
      padding: 14px;
      border-radius: 14px;
      border: 1px solid var(--line);
      background: #fffdfa;
      font: 14px/1.45 Menlo, Monaco, monospace;
      box-sizing: border-box;
    }
    button {
      margin-top: 14px;
      border: 0;
      border-radius: 999px;
      padding: 12px 18px;
      background: var(--accent);
      color: white;
      font: inherit;
      cursor: pointer;
    }
  </style>
</head>
<body>
  <main>
    <p class="muted">Standup dashboard</p>
    <h1>Calendar-aware movement reminders</h1>
    <p class="muted">Config file: {{ .ConfigPath }}</p>
    <section class="grid">
      <article class="panel {{ if .Snapshot.MeetingActive }}meeting{{ end }}">
        <h2>Meeting status</h2>
        {{ if .Snapshot.MeetingActive }}
          <p>Busy now: {{ .Snapshot.MeetingTitle }}</p>
          <p>Stand prompts that skip meetings will wait until this ends.</p>
        {{ else }}
          <p>No matching meeting is active right now.</p>
        {{ end }}
      </article>
      {{ range .Snapshot.Reminders }}
      <article class="panel">
        <h2>{{ .Label }}</h2>
        <p>Phase: <strong>{{ .Phase }}</strong></p>
        <p>Next prompt: <strong>{{ formatTime .NextPromptAt }}</strong></p>
        <p>Completed stand sessions: <strong>{{ .CompletedStandSessions }}</strong></p>
      </article>
      {{ end }}
    </section>
    <section class="panel">
      <h2>Config</h2>
      <p class="muted">Edit the JSON below to change stand/sit timing, add milestone reminders, or narrow which calendars count as meetings.</p>
      <form method="post" action="/api/config">
        <textarea name="config">{{ .RawConfig }}</textarea>
        <button type="submit">Save config</button>
      </form>
    </section>
  </main>
</body>
</html>`
