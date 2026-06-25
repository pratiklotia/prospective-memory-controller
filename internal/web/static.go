package web

import "net/http"

func handleStyles(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/css; charset=utf-8")
	_, _ = w.Write([]byte(stylesCSS))
}

const stylesCSS = `
:root {
  color-scheme: light;
  font-family: Inter, ui-sans-serif, system-ui, -apple-system, BlinkMacSystemFont, "Segoe UI", sans-serif;
  background: #f7f3eb;
  color: #202124;
}

* { box-sizing: border-box; }

body { margin: 0; }

.shell {
  min-height: 100vh;
  padding: 28px;
}

.hero {
  min-height: 170px;
  display: flex;
  flex-direction: column;
  justify-content: flex-end;
  border-bottom: 1px solid #d7cbb7;
  margin-bottom: 18px;
}

.eyebrow {
  margin: 0 0 8px;
  color: #6f5b3e;
  font-size: 13px;
  letter-spacing: 0.08em;
  text-transform: uppercase;
}

h1 {
  margin: 0;
  font-size: clamp(34px, 5vw, 62px);
  line-height: 1;
  letter-spacing: 0;
}

h2 {
  margin: 0 0 12px;
  font-size: 18px;
}

p {
  line-height: 1.5;
}

.subtitle {
  max-width: 820px;
  color: #4c463b;
  font-size: 18px;
}

.controls {
  display: flex;
  flex-wrap: wrap;
  gap: 10px;
  margin: 18px 0;
}

.controls a {
  text-decoration: none;
  border: 1px solid #263b54;
  background: #263b54;
  color: #fff;
  border-radius: 6px;
  padding: 10px 13px;
}

.controls a:first-child {
  background: transparent;
  color: #263b54;
}

.selected {
  margin: 14px 0;
}

.grid {
  display: grid;
  grid-template-columns: repeat(3, minmax(0, 1fr));
  gap: 14px;
}

.panel {
  min-height: 180px;
  border: 1px solid #d7cbb7;
  border-radius: 8px;
  background: #fffdfa;
  padding: 16px;
}

.output-panel, .note {
  margin-top: 14px;
}

.item {
  border-top: 1px solid #ece3d4;
  padding: 12px 0;
}

.item:first-of-type {
  border-top: 0;
}

.label {
  color: #6f5b3e;
  font-size: 12px;
  letter-spacing: 0.06em;
  margin-right: 8px;
  text-transform: uppercase;
}

.badge {
  display: inline-block;
  border-radius: 999px;
  padding: 2px 8px;
  background: #e8f0fe;
  color: #174ea6;
  font-size: 12px;
}

.badge.cancelled {
  background: #fce8e6;
  color: #a50e0e;
}

.badge.resolved {
  background: #e6f4ea;
  color: #137333;
}

.badge.ask_user {
  background: #fef7e0;
  color: #8a5a00;
}

.badge.soft_reminder {
  background: #e6f4ea;
  color: #137333;
}

.badge.no_interrupt {
  background: #f1f3f4;
  color: #3c4043;
}

dl {
  display: grid;
  grid-template-columns: 120px minmax(0, 1fr);
  gap: 6px 10px;
  margin: 10px 0 0;
  font-size: 14px;
}

dt {
  color: #6f5b3e;
}

dd {
  margin: 0;
}

@media (max-width: 900px) {
  .shell { padding: 18px; }
  .grid { grid-template-columns: 1fr; }
}
`
