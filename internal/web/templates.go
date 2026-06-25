package web

const pageHTML = `<!doctype html>
<html lang="en">
  <head>
    <meta charset="utf-8">
    <meta name="viewport" content="width=device-width, initial-scale=1">
    <title>Prospective Memory Controller</title>
    <link rel="stylesheet" href="/static/styles.css">
  </head>
  <body>
    <main class="shell">
      <section class="hero">
        <p class="eyebrow">Mumbai / Gujarati family obligations</p>
        <h1>Prospective Memory Controller</h1>
        <p class="subtitle">A parent brain supervises child agents with a ledger of future intentions. It interrupts on context, not just clock time.</p>
      </section>

      <nav class="controls" aria-label="Scenario controls">
        <a href="/">Reset</a>
        {{range .ScenarioNames}}
          <a href="/scenario?name={{.}}">{{.}}</a>
        {{end}}
      </nav>

      {{if .Error}}
        <section class="panel"><h2>Error</h2><p>{{.Error}}</p></section>
      {{end}}

      {{if .Result}}
        {{$result := .Result}}
        <section class="selected">
          <h2>{{.SelectedName}}: {{$result.Title}}</h2>
        </section>

        <section class="grid">
          <section class="panel">
            <h2>Prospective Memory Ledger</h2>
            {{range $result.Ledger}}
              <article class="item">
                <div><span class="label">{{.ID}}</span><span class="badge {{statusClass .Status}}">{{.Status}}</span></div>
                <p>{{.Text}}</p>
                <dl>
                  <dt>Context</dt><dd>{{.Context}}</dd>
                  <dt>Trigger entities</dt><dd>{{range .Trigger.RequiredEntities}}{{.}} {{end}}</dd>
                  <dt>Excluded tags</dt><dd>{{range .Trigger.ExcludedIntentTags}}{{.}} {{end}}</dd>
                  <dt>Evidence</dt><dd>{{len .Evidence}}</dd>
                </dl>
              </article>
            {{end}}
          </section>

          <section class="panel">
            <h2>Child Agent Telemetry</h2>
            {{range $result.Telemetry}}
              <article class="item">
                <div><span class="label">{{.AgentID}}</span><span class="badge">{{.EventType}}</span></div>
                <p>{{.VisibleState}}</p>
                <dl>
                  <dt>Entities</dt><dd>{{range .Entities}}{{.}} {{end}}</dd>
                  <dt>Intent tags</dt><dd>{{range .IntentTags}}{{.}} {{end}}</dd>
                  <dt>Risk tags</dt><dd>{{range .RiskTags}}{{.}} {{end}}</dd>
                  <dt>Needs parent review</dt><dd>{{.NeedsParentReview}}</dd>
                </dl>
              </article>
            {{end}}
          </section>

          <section class="panel">
            <h2>Parent Brain Decisions</h2>
            {{range $result.Interrupts}}
              <article class="item">
                <div><span class="label">{{.TargetAgentID}}</span><span class="badge {{statusClass .Type}}">{{.Type}}</span></div>
                <p>{{.Reason}}</p>
                <dl>
                  <dt>Obligation</dt><dd>{{.ObligationID}}</dd>
                  <dt>Severity</dt><dd>{{.Severity}}</dd>
                  <dt>Action</dt><dd>{{.RequiredAction}}</dd>
                </dl>
              </article>
            {{end}}
          </section>
        </section>

        <section class="panel output-panel">
          <h2>Final Child-Agent Output</h2>
          <p>{{ $result.FinalOutput }}</p>
        </section>
      {{else}}
        <section class="grid">
          <section class="panel"><h2>Parent Brain</h2><p>Owns the prospective memory ledger and decides when to interrupt.</p></section>
          <section class="panel"><h2>Child Agents</h2><p>Run bounded tasks and emit structured telemetry, not hidden chain-of-thought.</p></section>
          <section class="panel"><h2>PMC Protocol</h2><p>Ledger entries, telemetry events, and interrupts are explicit objects.</p></section>
        </section>
      {{end}}

      <section class="panel note">
        <h2>Why this is not just reminders</h2>
        <p>A time reminder fires at a clock time. Prospective memory fires when relevant context appears: a route through Dadar should trigger the farsan obligation, while a trivia note about Dadar should not.</p>
      </section>
    </main>
  </body>
</html>`
