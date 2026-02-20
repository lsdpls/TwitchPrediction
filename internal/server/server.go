package server

import (
	"encoding/json"
	"fmt"
	"html/template"
	"log"
	"net/http"
	"os"
	"sync"
	"github.com/lsdpls/TwitchPrediction/internal/auth"
	"github.com/lsdpls/TwitchPrediction/internal/twitch"
)

func handleShutdown(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	w.WriteHeader(http.StatusOK)
	go func() { os.Exit(0) }()
}

const userTemplatesFile = "templates.json"

type PredictionTemplate struct {
	Name            string   `json:"name"`
	Title           string   `json:"title"`
	Outcomes        []string `json:"outcomes"`
	DurationSeconds int      `json:"duration_seconds"`
}

type Config struct {
	ClientID     string
	ClientSecret string
	RedirectURI  string
	Port         int
}

type Server struct {
	cfg           Config
	twitch        *twitch.Client
	state         string
	userTemplates []PredictionTemplate
	tmplMu        sync.RWMutex
	indexTmpl     *template.Template
}

func New(cfg Config) (*Server, error) {
	tc, err := twitch.NewClient(cfg.ClientID, cfg.ClientSecret, cfg.RedirectURI)
	if err != nil {
		return nil, err
	}
	s := &Server{cfg: cfg, twitch: tc}

	tokens, err := auth.LoadTokens()
	if err != nil {
		return nil, err
	}
	if tokens != nil {
		s.twitch.SetTokens(tokens)
		if err := s.twitch.FetchBroadcasterInfo(); err != nil {
			log.Printf("warn: could not fetch broadcaster info on startup: %v", err)
		}
	}

	s.userTemplates, _ = loadUserTemplates()
	s.indexTmpl = template.Must(template.New("i").Parse(indexHTML))
	return s, nil
}

func loadUserTemplates() ([]PredictionTemplate, error) {
	data, err := os.ReadFile(userTemplatesFile)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil
		}
		return nil, err
	}
	var ts []PredictionTemplate
	return ts, json.Unmarshal(data, &ts)
}

func persistUserTemplates(ts []PredictionTemplate) error {
	data, err := json.MarshalIndent(ts, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(userTemplatesFile, data, 0644)
}

func (s *Server) Handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/", s.handleIndex)
	mux.HandleFunc("/auth", s.handleAuth)
	mux.HandleFunc("/auth/callback", s.handleAuthCallback)
	mux.HandleFunc("/auth/logout", s.handleLogout)
	mux.HandleFunc("/shutdown", handleShutdown)
	mux.HandleFunc("/stream/status", s.handleStreamStatus)
	mux.HandleFunc("/templates", s.handleGetTemplates)
	mux.HandleFunc("/templates/save", s.handleSaveTemplate)
	mux.HandleFunc("/templates/delete", s.handleDeleteTemplate)
	mux.HandleFunc("/predictions/active", s.handleGetActive)
	mux.HandleFunc("/predictions/launch", s.handleLaunch)
	mux.HandleFunc("/predictions/start", s.handleStart)
	mux.HandleFunc("/predictions/lock", s.handleLock)
	mux.HandleFunc("/predictions/resolve", s.handleResolve)
	mux.HandleFunc("/predictions/cancel", s.handleCancel)
	return mux
}

// --- Auth ---

func (s *Server) handleAuth(w http.ResponseWriter, r *http.Request) {
	s.state = auth.RandomState()
	http.Redirect(w, r, s.twitch.AuthorizationURL(s.state), http.StatusFound)
}

func (s *Server) handleAuthCallback(w http.ResponseWriter, r *http.Request) {
	if r.URL.Query().Get("state") != s.state {
		http.Error(w, "invalid state", http.StatusBadRequest)
		return
	}
	code := r.URL.Query().Get("code")
	if code == "" {
		http.Error(w, "missing code", http.StatusBadRequest)
		return
	}
	tokens, err := s.twitch.ExchangeCode(code)
	if err != nil {
		http.Error(w, "auth failed: "+err.Error(), http.StatusInternalServerError)
		return
	}
	if err := auth.SaveTokens(tokens); err != nil {
		http.Error(w, "save tokens failed: "+err.Error(), http.StatusInternalServerError)
		return
	}
	s.twitch.SetTokens(tokens)
	http.Redirect(w, r, "/", http.StatusFound)
}

func (s *Server) handleLogout(w http.ResponseWriter, r *http.Request) {
	_ = auth.DeleteTokens()
	s.twitch.Reset()
	http.Redirect(w, r, "/", http.StatusFound)
}

// --- Stream ---

func (s *Server) handleStreamStatus(w http.ResponseWriter, r *http.Request) {
	st, err := s.twitch.GetStreamStatus()
	if err != nil {
		jsonError(w, err.Error(), http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(st)
}

// --- Templates ---

type tmplResp struct {
	Index    int      `json:"index"`
	Name     string   `json:"name"`
	Title    string   `json:"title"`
	Outcomes []string `json:"outcomes"`
	Duration int      `json:"duration_seconds"`
}

func (s *Server) handleGetTemplates(w http.ResponseWriter, r *http.Request) {
	s.tmplMu.RLock()
	defer s.tmplMu.RUnlock()

	items := make([]tmplResp, len(s.userTemplates))
	for i, t := range s.userTemplates {
		items[i] = tmplResp{Index: i, Name: t.Name, Title: t.Title, Outcomes: t.Outcomes, Duration: t.DurationSeconds}
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(items)
}

func (s *Server) handleSaveTemplate(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	var req struct {
		Name     string   `json:"name"`
		Title    string   `json:"title"`
		Outcomes []string `json:"outcomes"`
		Duration int      `json:"duration_seconds"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		jsonError(w, "invalid body: "+err.Error(), http.StatusBadRequest)
		return
	}
	if req.Name == "" {
		jsonError(w, "нужно название шаблона", http.StatusBadRequest)
		return
	}
	if req.Duration <= 0 {
		req.Duration = 120
	}
	if err := validatePrediction(req.Title, req.Outcomes, req.Duration); err != nil {
		jsonError(w, err.Error(), http.StatusBadRequest)
		return
	}
	t := PredictionTemplate{Name: req.Name, Title: req.Title, Outcomes: req.Outcomes, DurationSeconds: req.Duration}

	s.tmplMu.Lock()
	s.userTemplates = append(s.userTemplates, t)
	err := persistUserTemplates(s.userTemplates)
	s.tmplMu.Unlock()

	if err != nil {
		jsonError(w, "не удалось сохранить: "+err.Error(), http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]bool{"ok": true})
}

func (s *Server) handleDeleteTemplate(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	var req struct {
		UserIndex int `json:"user_index"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		jsonError(w, "invalid body", http.StatusBadRequest)
		return
	}
	s.tmplMu.Lock()
	if req.UserIndex < 0 || req.UserIndex >= len(s.userTemplates) {
		s.tmplMu.Unlock()
		jsonError(w, "index out of range", http.StatusBadRequest)
		return
	}
	s.userTemplates = append(s.userTemplates[:req.UserIndex], s.userTemplates[req.UserIndex+1:]...)
	err := persistUserTemplates(s.userTemplates)
	s.tmplMu.Unlock()

	if err != nil {
		jsonError(w, "не удалось сохранить: "+err.Error(), http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]bool{"ok": true})
}

// --- Predictions ---

func (s *Server) handleGetActive(w http.ResponseWriter, r *http.Request) {
	p, err := s.twitch.GetActivePrediction()
	if err != nil {
		jsonError(w, err.Error(), http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(p)
}

func (s *Server) handleLaunch(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	var req struct {
		Title    string   `json:"title"`
		Outcomes []string `json:"outcomes"`
		Duration int      `json:"duration_seconds"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		jsonError(w, "invalid body: "+err.Error(), http.StatusBadRequest)
		return
	}
	if err := validatePrediction(req.Title, req.Outcomes, req.Duration); err != nil {
		jsonError(w, err.Error(), http.StatusBadRequest)
		return
	}
	p, err := s.twitch.CreatePrediction(req.Title, req.Outcomes, req.Duration)
	if err != nil {
		jsonError(w, err.Error(), http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(p)
}

func (s *Server) handleStart(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	var req struct {
		Index int `json:"index"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		jsonError(w, "invalid body: "+err.Error(), http.StatusBadRequest)
		return
	}
	s.tmplMu.RLock()
	if req.Index < 0 || req.Index >= len(s.userTemplates) {
		s.tmplMu.RUnlock()
		jsonError(w, "template index out of range", http.StatusBadRequest)
		return
	}
	t := s.userTemplates[req.Index]
	s.tmplMu.RUnlock()
	p, err := s.twitch.CreatePrediction(t.Title, t.Outcomes, t.DurationSeconds)
	if err != nil {
		jsonError(w, err.Error(), http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(p)
}

func (s *Server) handleLock(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	var req struct {
		ID string `json:"id"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.ID == "" {
		jsonError(w, "missing id", http.StatusBadRequest)
		return
	}
	p, err := s.twitch.LockPrediction(req.ID)
	if err != nil {
		jsonError(w, err.Error(), http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(p)
}

func (s *Server) handleResolve(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	var req struct {
		ID        string `json:"id"`
		OutcomeID string `json:"outcome_id"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.ID == "" || req.OutcomeID == "" {
		jsonError(w, "missing id or outcome_id", http.StatusBadRequest)
		return
	}
	p, err := s.twitch.ResolvePrediction(req.ID, req.OutcomeID)
	if err != nil {
		jsonError(w, err.Error(), http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(p)
}

func (s *Server) handleCancel(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	var req struct {
		ID string `json:"id"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.ID == "" {
		jsonError(w, "missing id", http.StatusBadRequest)
		return
	}
	p, err := s.twitch.CancelPrediction(req.ID)
	if err != nil {
		jsonError(w, err.Error(), http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(p)
}

// --- HTML ---

func (s *Server) handleIndex(w http.ResponseWriter, r *http.Request) {
	type data struct {
		Authenticated bool
		Login         string
	}
	login := s.twitch.BroadcasterLogin()
	d := data{
		Authenticated: login != "",
		Login:         login,
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	if err := s.indexTmpl.Execute(w, d); err != nil {
		log.Printf("template error: %v", err)
	}
}

func validatePrediction(title string, outcomes []string, durationSecs int) error {
	if len(title) == 0 {
		return fmt.Errorf("нужен вопрос ставки")
	}
	if len([]rune(title)) > 45 {
		return fmt.Errorf("вопрос слишком длинный (макс. 45 символов)")
	}
	if len(outcomes) < 2 {
		return fmt.Errorf("нужно минимум 2 варианта")
	}
	if len(outcomes) > 10 {
		return fmt.Errorf("максимум 10 вариантов")
	}
	for _, o := range outcomes {
		if o == "" {
			return fmt.Errorf("вариант не может быть пустым")
		}
		if len([]rune(o)) > 25 {
			return fmt.Errorf("вариант %q слишком длинный (макс. 25 символов)", o)
		}
	}
	if durationSecs < 1 || durationSecs > 1800 {
		return fmt.Errorf("длительность должна быть от 1 до 1800 секунд")
	}
	return nil
}

func jsonError(w http.ResponseWriter, msg string, code int) {
	log.Printf("ERR %d: %s", code, msg)
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	fmt.Fprintf(w, `{"error":%q}`, msg)
}

const indexHTML = `<!DOCTYPE html>
<html lang="ru">
<head>
<meta charset="UTF-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<title>TwitchPredict</title>
<style>
* { box-sizing: border-box; margin: 0; padding: 0; }
body { font-family: system-ui, sans-serif; background: #0e0e10; color: #efeff1; min-height: 100vh; }

#toast {
  position: fixed; top: 16px; right: 16px; z-index: 999;
  padding: 11px 16px; border-radius: 8px; font-size: 0.86rem; font-weight: 500;
  opacity: 0; transition: opacity 0.2s; pointer-events: none; max-width: 340px;
}
#toast.show { opacity: 1; }
#toast.err { background: #3a1010; color: #e87070; border: 1px solid #5a2020; }
#toast.ok  { background: #0f3020; color: #60d890; border: 1px solid #1f5030; }

header { background: #1a1a1d; padding: 12px 22px; display: flex; align-items: center; gap: 10px; border-bottom: 1px solid #252528; }
header h1 { font-size: 1rem; color: #bf94ff; font-weight: 700; }
.pill { font-size: 0.76rem; padding: 2px 10px; border-radius: 20px; font-weight: 600; }
.pill-user { background: #252528; color: #adadb8; }
.pill-live { background: #6a0000; color: #ff8080; }
.pill-off  { background: #252528; color: #555; }
.hdr-right { margin-left: auto; display: flex; align-items: center; gap: 14px; }
.hdr-btn { font-size: 0.76rem; color: #555; text-decoration: none; background: none; border: none; cursor: pointer; padding: 0; font-family: inherit; }
.hdr-btn:hover { color: #adadb8; }

main { padding: 18px 22px; max-width: 860px; margin: 0 auto; display: flex; flex-direction: column; gap: 16px; }

.auth-box { text-align: center; padding: 80px 20px; }
.btn-twitch { background: #9147ff; color: #fff; border: none; padding: 13px 30px; border-radius: 8px; font-size: 0.95rem; cursor: pointer; text-decoration: none; display: inline-block; }
.btn-twitch:hover { background: #7a38e0; }

.card { background: #1a1a1d; border: 1px solid #252528; border-radius: 10px; padding: 16px 18px; }
.card-title { font-size: 0.66rem; text-transform: uppercase; letter-spacing: 0.1em; color: #555; margin-bottom: 14px; font-weight: 600; }

/* Active prediction */
#active-card { border-color: #7a38e0; display: none; }
.pred-hdr { display: flex; align-items: center; gap: 8px; margin-bottom: 4px; }
.pred-name { font-size: 0.98rem; font-weight: 600; }
.badge { font-size: 0.66rem; padding: 2px 8px; border-radius: 10px; font-weight: 700; }
.badge-ACTIVE { background: #0d3020; color: #55c878; }
.badge-LOCKED { background: #2e2600; color: #c8b855; }
.pred-meta { font-size: 0.78rem; color: #555; margin-bottom: 12px; }
.oc-row-view { display: flex; gap: 8px; flex-wrap: wrap; margin-bottom: 14px; }
.oc { flex: 1; min-width: 100px; background: #202024; border-radius: 6px; padding: 8px 11px; border-left: 3px solid; }
.oc0{border-color:#4a88c7}.oc1{border-color:#c74a8a}.oc2{border-color:#4ac77a}.oc3{border-color:#c7b84a}
.oc-t { font-weight: 600; font-size: 0.88rem; margin-bottom: 2px; }
.oc-s { font-size: 0.74rem; color: #888; }
.pred-actions { display: flex; flex-direction: column; gap: 8px; }
.pred-actions-row { display: flex; gap: 8px; flex-wrap: wrap; align-items: center; }
.pred-resolve-row { display: flex; gap: 8px; flex-wrap: wrap; align-items: center; padding-top: 6px; border-top: 1px solid #2a2a2e; }
.pred-resolve-row .lbl { font-size: 0.76rem; color: #555; }

.btn { border: none; padding: 7px 13px; border-radius: 6px; font-size: 0.83rem; cursor: pointer; font-weight: 500; }
.btn:disabled { opacity: 0.3; cursor: not-allowed; }
.btn:not(:disabled):hover { filter: brightness(1.18); }
.btn-lock    { background: #182840; color: #5b9bd5; }
.btn-cancel  { background: #2e1010; color: #e07070; }
.btn-resolve { background: #102820; color: #55c878; }
.btn-launch  { background: #9147ff; color: #fff; }
.btn-save    { background: #252528; border: 1px solid #333; color: #aaa; }
.btn-run     { background: #1a3a2a; color: #55c878; border: none; padding: 6px 12px; border-radius: 5px; font-size: 0.8rem; cursor: pointer; font-weight: 500; }
.btn-run:not(:disabled):hover { background: #1f4a34; }
.btn-del     { background: none; border: none; color: #444; cursor: pointer; font-size: 0.82rem; padding: 4px 7px; border-radius: 4px; line-height: 1; }
.btn-del:hover { color: #e07070; background: #2a1010; }

.form-row { display: flex; gap: 10px; flex-wrap: wrap; margin-bottom: 10px; }
.fg { display: flex; flex-direction: column; gap: 4px; flex: 1; min-width: 110px; }
.fg label { font-size: 0.7rem; color: #888; }
.inp { background: #202024; border: 1px solid #2e2e34; color: #efeff1; padding: 7px 10px; border-radius: 6px; font-size: 0.86rem; outline: none; width: 100%; }
.inp:focus { border-color: #9147ff; }
.inp::placeholder { color: #444; }
.oc-inputs { display: flex; flex-direction: column; gap: 5px; margin-bottom: 10px; }
.oc-input-row { display: flex; gap: 6px; align-items: center; }
.oc-input-row .inp { flex: 1; }
.add-oc { background: none; border: 1px dashed #2e2e34; color: #666; padding: 5px 12px; border-radius: 5px; cursor: pointer; font-size: 0.78rem; }
.add-oc:hover { border-color: #7a38e0; color: #bf94ff; }
.form-actions { display: flex; gap: 8px; flex-wrap: wrap; align-items: center; margin-top: 10px; }
.save-row { display: none; align-items: center; gap: 6px; flex: 1; min-width: 200px; }
.save-row.show { display: flex; }
.save-row .inp { flex: 1; min-width: 0; }

/* Template cards */
.tmpl-grid { display: grid; grid-template-columns: repeat(auto-fill, minmax(210px, 1fr)); column-gap: 10px; row-gap: 10px; }
.tmpl-card {
  background: #202024; border: 1px solid #2a2a30; border-radius: 8px; padding: 12px 14px;
  display: grid; grid-row: span 4; grid-template-rows: subgrid; row-gap: 4px;
  transition: border-color 0.15s;
}
.tmpl-card:hover { border-color: #3a3a46; }
.tmpl-top { display: flex; justify-content: space-between; align-items: flex-start; gap: 6px; }
.tmpl-top > div:first-child { min-width: 0; flex: 1; }
.tmpl-name { font-weight: 600; font-size: 0.9rem; word-break: break-word; }
.tmpl-question { font-size: 0.8rem; color: #888; margin-top: 2px; word-break: break-word; }
.tmpl-outcomes-list { font-size: 0.76rem; color: #5b9bd5; word-break: break-word; align-self: start; }
.tmpl-dur { font-size: 0.73rem; color: #555; align-self: start; }
.tmpl-footer { display: flex; align-items: center; gap: 6px; align-self: end; padding-top: 4px; }
.no-templates { color: #444; font-size: 0.82rem; padding: 16px 0; text-align: center; }
</style>
</head>
<body>
<div id="toast"></div>
<header>
  <h1>TwitchPredict</h1>
  {{if .Authenticated}}
    <span class="pill pill-user">{{.Login}}</span>
    <a href="/auth/logout" class="hdr-btn">выйти из аккаунта</a>
    <span class="pill pill-off" id="stream-badge">offline</span>
    <button class="hdr-btn" onclick="shutdownApp()" style="margin-left:auto;">завершить приложение</button>
  {{else}}
    <span class="pill pill-off">не авторизован</span>
  {{end}}
</header>
<main>
{{if not .Authenticated}}
  <div class="auth-box">
    <p style="color:#555;margin-bottom:20px;">Войдите через аккаунт стримера.</p>
    <a href="/auth" class="btn-twitch">Войти через Twitch</a>
  </div>
{{else}}

  <div class="card" id="active-card">
    <div class="card-title">Активная ставка</div>
    <div class="pred-hdr">
      <span class="pred-name" id="pred-title"></span>
      <span class="badge" id="pred-badge"></span>
    </div>
    <div class="pred-meta" id="pred-meta"></div>
    <div class="oc-row-view" id="pred-outcomes"></div>
    <div class="pred-actions" id="pred-actions"></div>
  </div>

  <div class="card">
    <div class="card-title">Шаблоны</div>
    <div class="tmpl-grid" id="tmpl-grid">
      <div class="no-templates">Загрузка...</div>
    </div>
  </div>

  <div class="card">
    <div class="card-title">Создать ставку</div>
    <div class="form-row">
      <div class="fg" style="flex:2;min-width:160px;">
        <label>Вопрос <span style="color:#555">(макс. 45 симв.)</span></label>
        <input class="inp" type="text" id="f-title" maxlength="45" placeholder="Победим в этой игре?">
      </div>
      <div class="fg" style="flex:0 0 120px;">
        <label>Длительность <span style="color:#555">(1–30 мин)</span></label>
        <input class="inp" type="number" id="f-dur" value="2" min="1" max="30">
      </div>
    </div>
    <div class="oc-inputs" id="oc-list"></div>
    <div style="display:flex;align-items:center;gap:10px;margin-bottom:10px;">
      <button class="add-oc" id="btn-add-oc" onclick="addOc()">+ добавить вариант</button>
      <span style="font-size:0.72rem;color:#555;" id="oc-hint"></span>
    </div>
    <div class="form-actions">
      <button class="btn btn-launch" id="btn-launch" onclick="launchCustom()">Запустить</button>
      <button class="btn btn-save" onclick="toggleSaveRow()">Сохранить шаблон</button>
      <div class="save-row" id="save-row">
        <input class="inp" type="text" id="f-tmpl-name" placeholder="Название шаблона" maxlength="40">
        <button class="btn btn-save" onclick="saveTemplate()" style="white-space:nowrap">Сохранить</button>
      </div>
    </div>
  </div>

{{end}}
</main>
<script>
// Toast
let _toastTimer;
function toast(msg, type) {
  type = type || 'err';
  const el = document.getElementById('toast');
  el.textContent = msg;
  el.className = 'show ' + type;
  clearTimeout(_toastTimer);
  _toastTimer = setTimeout(() => { el.className = ''; }, 3500);
}

// Outcome inputs
let ocN = 0;
function updateOcControls() {
  const btn = document.getElementById('btn-add-oc');
  const hint = document.getElementById('oc-hint');
  if (btn) btn.style.display = ocN >= 10 ? 'none' : '';
  if (hint) hint.textContent = ocN >= 10 ? 'максимум 10 вариантов' : (ocN >= 8 ? (10 - ocN) + ' вариантов осталось' : '');
}
function addOc(val) {
  if (ocN >= 10) return;
  ocN++;
  const id = 'oc' + ocN;
  const n = ocN;
  const row = document.createElement('div');
  row.className = 'oc-input-row';
  row.id = 'row-' + id;
  row.innerHTML = ` + "`" + `<input class="inp" type="text" id="${id}" maxlength="25" placeholder="Вариант ${n} (макс. 25 симв.)" value="${val||''}">
    <button class="btn-del" onclick="removeOc('${id}')" title="Удалить">✕</button>` + "`" + `;
  document.getElementById('oc-list').appendChild(row);
  updateOcControls();
}
function removeOc(id) {
  if (ocN <= 2) { toast('Минимум 2 варианта'); return; }
  document.getElementById('row-' + id).remove();
  ocN--;
  updateOcControls();
}
function getOcValues() {
  return [...document.querySelectorAll('#oc-list input')].map(i => i.value.trim()).filter(Boolean);
}
addOc('Да'); addOc('Нет');

// Save row toggle
function toggleSaveRow() {
  const r = document.getElementById('save-row');
  r.classList.toggle('show');
  if (r.classList.contains('show')) document.getElementById('f-tmpl-name').focus();
}

// Stream badge
async function pollStream() {
  try {
    const s = await fetch('/stream/status').then(r => r.json());
    const b = document.getElementById('stream-badge');
    if (!b) return;
    if (s && s.Live) {
      b.textContent = '🔴 ' + (s.ViewerCount||0).toLocaleString('ru') + ' viewers';
      b.className = 'pill pill-live';
    } else {
      b.textContent = 'offline';
      b.className = 'pill pill-off';
    }
  } catch(_) {}
}

// Templates
function fmtDur(sec) {
  const m = Math.floor(sec / 60), s = sec % 60;
  return s ? m + ' мин ' + s + ' сек' : m + ' мин';
}
function esc(s) {
  return String(s).replace(/&/g,'&amp;').replace(/</g,'&lt;').replace(/>/g,'&gt;');
}

async function loadTemplates() {
  try {
    const list = await fetch('/templates').then(r => r.json());
    renderTemplates(list || []);
  } catch(_) {
    document.getElementById('tmpl-grid').innerHTML = '<div class="no-templates">Не удалось загрузить шаблоны</div>';
  }
}

function renderTemplates(list) {
  const g = document.getElementById('tmpl-grid');
  if (!list.length) {
    g.innerHTML = '<div class="no-templates">Нет шаблонов. Создайте ставку выше и нажмите «Сохранить шаблон».</div>';
    return;
  }
  g.innerHTML = list.map(t => {
    const delBtn = '<button class="btn-del" onclick="deleteTmpl(' + t.index + ')" title="Удалить">✕</button>';
    return '<div class="tmpl-card">'
      + '<div class="tmpl-top"><div>'
      + '<div class="tmpl-name">' + esc(t.name) + '</div>'
      + '<div class="tmpl-question">&ldquo;' + esc(t.title) + '&rdquo;</div>'
      + '</div>' + delBtn + '</div>'
      + '<div class="tmpl-outcomes-list">' + (t.outcomes||[]).map(esc).join(' · ') + '</div>'
      + '<div class="tmpl-dur">' + fmtDur(t.duration_seconds) + '</div>'
      + '<div class="tmpl-footer"><button class="btn-run" onclick="startTmpl(' + t.index + ')" data-tmpl>Запустить</button></div>'
      + '</div>';
  }).join('');
}

async function saveTemplate() {
  const name = document.getElementById('f-tmpl-name').value.trim();
  const title = document.getElementById('f-title').value.trim();
  const outcomes = getOcValues();
  const dur = (parseInt(document.getElementById('f-dur').value)||2) * 60;
  if (!name)  { toast('Введи название шаблона'); return; }
  if (!title) { toast('Введи вопрос для ставки'); return; }
  if (outcomes.length < 2) { toast('Нужно минимум 2 варианта'); return; }
  try {
    await post('/templates/save', {name, title, outcomes, duration_seconds: dur});
    toast('Шаблон сохранён: ' + name, 'ok');
    loadTemplates();
  } catch(e) { toast('Ошибка: ' + e.message); }
}

async function deleteTmpl(index) {
  if (!confirm('Удалить шаблон?')) return;
  try {
    await post('/templates/delete', {user_index: index});
    toast('Шаблон удалён', 'ok');
    loadTemplates();
  } catch(e) { toast('Ошибка: ' + e.message); }
}

// Active prediction
function renderActive(p) {
  const card = document.getElementById('active-card');
  const busy = !!p;
  const lb = document.getElementById('btn-launch');
  if (lb) lb.disabled = busy;
  document.querySelectorAll('[data-tmpl]').forEach(b => b.disabled = busy);

  if (!p) { card.style.display = 'none'; return; }
  card.style.display = 'block';

  document.getElementById('pred-title').textContent = p.title;
  const badge = document.getElementById('pred-badge');
  badge.textContent = p.status === 'ACTIVE' ? 'открыта' : 'активна';
  badge.className = 'badge badge-' + p.status;

  const total = (p.outcomes||[]).reduce((s,o)=>s+(o.channel_points||0),0);
  const users = (p.outcomes||[]).reduce((s,o)=>s+(o.users||0),0);
  document.getElementById('pred-meta').textContent = users + ' участников · ' + total.toLocaleString('ru') + ' поинтов';

  document.getElementById('pred-outcomes').innerHTML = (p.outcomes||[]).map((o,i) =>
    ` + "`" + `<div class="oc oc${i%4}"><div class="oc-t">${esc(o.title)}</div><div class="oc-s">${o.users||0} чел · ${(o.channel_points||0).toLocaleString('ru')} pts</div></div>` + "`" + `
  ).join('');

  let row1 = '';
  row1 += ` + "`" + `<button class="btn btn-lock" onclick="lockPred('${p.id}')" ${p.status !== 'ACTIVE' ? 'disabled' : ''}>Стоп-приём</button>` + "`" + `;
  row1 += ` + "`" + `<button class="btn btn-cancel" onclick="cancelPred('${p.id}')">Отменить</button>` + "`" + `;

  let row2 = '<span class="lbl">Исход:</span>';
  row2 += (p.outcomes||[]).map(o =>
    ` + "`" + `<button class="btn btn-resolve" onclick="confirmResolve('${p.id}','${o.id}','${esc(o.title)}')">${esc(o.title)}</button>` + "`" + `
  ).join('');

  document.getElementById('pred-actions').innerHTML =
    ` + "`" + `<div class="pred-actions-row">${row1}</div><div class="pred-resolve-row">${row2}</div>` + "`" + `;
}

// API
async function post(url, body) {
  const r = await fetch(url, {method:'POST', headers:{'Content-Type':'application/json'}, body:JSON.stringify(body)});
  const d = await r.json();
  if (!r.ok || d.error) throw new Error(d.error || 'HTTP ' + r.status);
  return d;
}

async function shutdownApp() {
  if (!confirm('Завершить приложение?')) return;
  document.body.innerHTML = '<div style="display:flex;flex-direction:column;align-items:center;justify-content:center;height:100vh;gap:16px;font-family:system-ui,sans-serif;background:#0e0e10;color:#efeff1"><div style="font-size:1.2rem;font-weight:700;color:#bf94ff">TwitchPredict</div><div style="color:#adadb8">Приложение завершено. Можно закрыть вкладку.</div></div>';
  try { await fetch('/shutdown', {method:'POST'}); } catch {}
}

async function pollPrediction() {
  try {
    const r = await fetch('/predictions/active');
    renderActive(r.ok ? await r.json() : null);
  } catch(_) {}
}

async function launchCustom() {
  const title = document.getElementById('f-title').value.trim();
  const outcomes = getOcValues();
  const dur = (parseInt(document.getElementById('f-dur').value)||2) * 60;
  if (!title) { toast('Введи вопрос для ставки'); return; }
  if (outcomes.length < 2) { toast('Нужно минимум 2 варианта'); return; }
  try {
    renderActive(await post('/predictions/launch', {title, outcomes, duration_seconds: dur}));
    toast('Ставка запущена', 'ok');
  } catch(e) { toast('Ошибка запуска: ' + e.message); }
}

async function startTmpl(index) {
  try {
    renderActive(await post('/predictions/start', {index}));
    toast('Ставка запущена', 'ok');
  } catch(e) { toast('Ошибка: ' + e.message); }
}

async function lockPred(id) {
  try { renderActive(await post('/predictions/lock', {id})); }
  catch(e) { toast('Ошибка: ' + e.message); }
}
function confirmResolve(id, outcome_id, title) {
  if (!confirm('Засчитать исход: «' + title + '»?')) return;
  resolvePred(id, outcome_id);
}
async function resolvePred(id, outcome_id) {
  try { renderActive(await post('/predictions/resolve', {id, outcome_id})); toast('Ставка завершена', 'ok'); }
  catch(e) { toast('Ошибка: ' + e.message); }
}
async function cancelPred(id) {
  if (!confirm('Отменить ставку? Поинты вернутся участникам.')) return;
  try { renderActive(await post('/predictions/cancel', {id})); toast('Ставка отменена', 'ok'); }
  catch(e) { toast('Ошибка: ' + e.message); }
}


pollPrediction();
pollStream();
loadTemplates();
setInterval(pollPrediction, 5000);
setInterval(pollStream, 15000);
</script>
</body>
</html>
`
