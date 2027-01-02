import { useState } from "react";
import { L, button, card, tr } from "./common";

const input = "mt-1 block w-full rounded-md border border-slate-300 bg-white px-3 py-2 text-sm";
const note = "mt-1.5 block text-xs font-normal text-slate-600";

function Field({ label, help, children }) {
  return (
    <label className="block text-sm font-medium text-slate-800">
      {tr(label)}
      {children}
      <span className={note}>{tr(help)}</span>
    </label>
  );
}

function TextField({ label, help, value, onChange, type = "text", step }) {
  return (
    <Field label={label} help={help}>
      <input
        className={input}
        type={type}
        step={step}
        value={value ?? ""}
        onChange={(e) =>
          onChange(
            type === "number" ? (e.target.value === "" ? "" : Number(e.target.value)) : e.target.value,
          )
        }
      />
    </Field>
  );
}

export function Personas({ personas, change }) {
  const setPersonas = (next) => change(["population", "personas"], next);

  return (
    <section className="mt-5 border-t border-slate-200 pt-4" aria-labelledby="personas-heading">
      <header className="flex flex-wrap items-center justify-between gap-2">
        <h3 id="personas-heading" className="text-base font-semibold"><L>Population personas</L></h3>
        <button
          type="button"
          className={button}
          onClick={() => setPersonas([...personas, { name: "", share: 1, awake: [7, 23] }])}
        >
          <L>Add persona</L>
        </button>
      </header>
      <p className={note + " mb-4"}>
        <L>Shares are fractions of the population and must total at most 1. Awake hours use a 24-hour clock. A range may cross midnight.</L>
      </p>
      <div className="space-y-4">
        {personas.map((persona, i) => (
          <fieldset key={i} className="min-w-0 rounded-lg bg-slate-50 p-3 sm:p-4">
            <legend className="float-left mb-3 w-full text-sm font-semibold text-slate-950">
              {persona.name || tr('Persona {{id}}', { id: i + 1 })}
            </legend>
            <div className="clear-both grid gap-3 sm:grid-cols-2 lg:grid-cols-4">
              <TextField
                label={tr('Name')}
                help="Unique persona name."
                value={persona.name}
                onChange={(v) => {
                  const next = [...personas];
                  next[i] = { ...persona, name: v };
                  setPersonas(next);
                }}
              />
              <TextField
                label={tr('Share')}
                help="Relative population share."
                type="number"
                step="any"
                value={persona.share}
                onChange={(v) => {
                  const next = [...personas];
                  next[i] = { ...persona, share: v };
                  setPersonas(next);
                }}
              />
              <TextField
                label={tr('Awake from (hour)')}
                help="0–23, local time."
                type="number"
                value={persona.awake?.[0]}
                onChange={(v) => {
                  const next = [...personas];
                  next[i] = { ...persona, awake: [v, ...(persona.awake || [null, null]).slice(1)] };
                  setPersonas(next);
                }}
              />
              <TextField
                label={tr('Awake until (hour)')}
                help="0–23, local time."
                type="number"
                value={persona.awake?.[1]}
                onChange={(v) => {
                  const next = [...personas];
                  next[i] = { ...persona, awake: [(persona.awake || [null, null])[0], v] };
                  setPersonas(next);
                }}
              />
              {[
                ["arrival_spread", "First visit spread", "For example 90m. Applies to new visitors."],
                ["return_interval", "Return interval", "For example 2h. Leave blank for engagement-based timing."],
                ["return_action", "Return goal", "Optional action name, such as transit.vehicles."],
              ].map(([key, label, help]) => (
                <TextField key={key} label={label} help={help} value={persona[key]}
                  onChange={(value) => {
                    const next = { ...persona };
                    if (value) next[key] = value;
                    else delete next[key];
                    setPersonas(personas.with(i, next));
                  }}
                />
              ))}
              <TextField label={tr('Churn')} type="number" step="any" value={persona.churn}
                help="Baseline probability of permanently leaving after a visit, 0–1. Defaults to 0."
                onChange={(value) => {
                  const next = { ...persona };
                  if (value === "") delete next.churn;
                  else next.churn = value;
                  setPersonas(personas.with(i, next));
                }}
              />
              {persona.routine?.map((r, index) => (
                <TextField key={index} label={r.name + " return interval"}
                  help={r.between.join(" – ") + " · Leave blank to use the persona interval."}
                  value={r.return_interval}
                  onChange={(value) => {
                    const routine = { ...r };
                    if (value) routine.return_interval = value;
                    else delete routine.return_interval;
                    setPersonas(personas.with(i, { ...persona, routine: persona.routine.with(index, routine) }));
                  }}
                />
              ))}
            </div>
            <button
              type="button"
              className={button + " mt-3"}
              onClick={() => setPersonas(personas.filter((_, n) => n !== i))}
                aria-label={tr('Remove {{name}}', { name: persona.name || tr('persona {{id}}', { id: i + 1 }) })}
            >
              <L>Remove persona</L>
            </button>
          </fieldset>
        ))}
        {!personas.length && <p className="text-sm text-slate-600"><L>No personas configured.</L></p>}
      </div>
    </section>

  );
}

export function FeatureActions({ features, change }) {
  const [names, setNames] = useState({});
  return (
    <section className={card} aria-labelledby="features-heading">
      <h2 id="features-heading" className="mb-4 text-lg font-semibold text-slate-950">
        <L>Feature actions</L>
      </h2>
      <div className="space-y-6">
        {Object.entries(features).map(([feature, value]) => {
          if (typeof value === "string")
            return (
              <div key={feature} className="border-t border-slate-200 pt-5 first:border-0 first:pt-0">
                <h3 className="text-base font-semibold">{feature}</h3>
                <p className={note}>
                  <L>Defined in file</L> <code>{value}</code>. <L>Edit actions in that feature file.</L>
                </p>
              </div>
            );
          const actions = value?.actions || {};
          const update = (name, action) => change(["features", feature, "actions", name], action);
          return (
            <section
              key={feature}
              className="border-t border-slate-200 pt-5 first:border-0 first:pt-0"
              aria-label={`${feature} actions`}
            >
              <h3 className="mb-3 text-base font-semibold">{feature}</h3>
              <div className="space-y-3">
                {Object.entries(actions).map(([name, action]) => (
                  <fieldset key={name} className="min-w-0 rounded-lg bg-slate-50 p-3 sm:p-4">
                    <legend className="float-left mb-3 w-full text-sm font-semibold text-slate-950">{name}</legend>
                    <div className="clear-both grid gap-3 sm:grid-cols-2 lg:grid-cols-3">
                      {!action.steps && !action.parallel && (
                        <label className="block text-sm font-medium text-slate-800">
                          <L>Method</L>
                          <select
                            className={input}
                            value={action.method || "GET"}
                            onChange={(e) =>
                              change(["features", feature, "actions", name, "method"], e.target.value)
                            }
                          >
                            {["GET", "HEAD", "POST", "PUT", "PATCH", "DELETE", "OPTIONS"].map(
                              (method) => (
                                <option key={method}>{method}</option>
                              ),
                            )}
                          </select>
                          <span className={note}><L>HTTP method.</L></span>
                        </label>
                      )}
                      {!action.steps && !action.parallel && (
                        <TextField
                          label={tr('Path')}
                          help="Request path. Start with a single slash."
                          value={action.path}
                          onChange={(v) => change(["features", feature, "actions", name, "path"], v)}
                        />
                      )}
                      <TextField
                        label={tr('Weight')}
                        help="Relative selection weight. Defaults to 1."
                        type="number"
                        step="any"
                        value={action.weight ?? 1}
                        onChange={(v) => change(["features", feature, "actions", name, "weight"], v)}
                      />
                      <TextField
                        label={tr('Cooldown')}
                        help="Minimum interval, for example 30s, 5m or 1h30m. Clear it with 0s."
                        value={action.cooldown}
                        onChange={(v) =>
                          change(["features", feature, "actions", name, "cooldown"], v || "0s")
                        }
                      />
                      <label className="block text-sm font-medium text-slate-800">
                        <L>Once</L>
                        <select
                          className={input}
                          value={action.once || ""}
                          onChange={(e) =>
                            change(["features", feature, "actions", name, "once"], e.target.value)
                          }
                        >
                          <option value=""><L>No limit</L></option>
                          <option value="day"><L>Day</L></option>
                          <option value="lifetime"><L>Lifetime</L></option>
                        </select>
                        <span className={note}>
                          <L>Limit attempts per local day or across the visitor’s lifetime.</L>
                        </span>
                      </label>
                    </div>
                    <label className="mt-3 flex items-center gap-2 text-sm font-medium">
                      <input
                        type="checkbox"
                        checked={!!action.auth}
                        onChange={(e) =>
                          change(["features", feature, "actions", name, "auth"], e.target.checked)
                        }
                      />{" "}
                      <L>Requires authentication</L>
                    </label>
                  </fieldset>
                ))}
              </div>
              <div className="mt-4 grid gap-3 sm:flex sm:items-start">
                <label className="block min-w-0 text-sm font-medium text-slate-800">
                  <L>New action name</L>
                  <input
                    className={input}
                    value={Object.hasOwn(names, feature) ? names[feature] : ""}
                    onChange={(e) => setNames({ ...names, [feature]: e.target.value })}
                    aria-describedby={`action-name-help-${feature}`}
                  />
                  <span id={`action-name-help-${feature}`} className={note}>
                    <L>Use letters, numbers, _ or -, starting with a letter or _.</L>
                  </span>
                </label>
                <button
                  type="button"
                  className={button + " sm:mt-6"}
                  disabled={
                    !/^[a-zA-Z_][a-zA-Z0-9_-]*$/.test(
                      Object.hasOwn(names, feature) ? names[feature] : "",
                    ) || Object.hasOwn(actions, names[feature])
                  }
                  onClick={() => {
                    const n = names[feature];
                    update(n, { method: "GET", path: "/", weight: 1, once: "", auth: false });
                    setNames({ ...names, [feature]: "" });
                  }}
                >
                  <L>Add action</L>
                </button>
              </div>
            </section>
          );
        })}
        {!Object.keys(features).length && (
          <p className="text-sm text-slate-600"><L>No features configured.</L></p>
        )}
      </div>
    </section>
  );
}
