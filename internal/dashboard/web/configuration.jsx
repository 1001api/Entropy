import { useEffect, useState } from "react";
import { button, card, link, title } from "./common";
import { Personas, FeatureActions } from "./advanced";

const input =
  "mt-1 block w-full rounded-md border border-slate-300 bg-white px-3 py-2 text-sm text-slate-900";
const help = "mt-1.5 block text-xs font-normal text-slate-600";

async function request(path, options) {
  const response = await fetch(path, options);
  if (!response.ok) throw Error(`${response.status}: ${(await response.text()) || "Request failed"}`);
  return response.json();
}

export function Configuration({ current, selected, setDraftPath, readOnly }) {
  const query = "?current=" + encodeURIComponent(current);
  const [document, setDocument] = useState(null);
  const [draft, setDraft] = useState(null);
  const [changes, setChanges] = useState({});
  const [after, setAfter] = useState(null);
  const [message, setMessage] = useState("");
  const [error, setError] = useState("");
  const [busy, setBusy] = useState(false);

  async function reload() {
    setBusy(true);
    setError("");
    setMessage("");
    try {
      const next = await request("/api/config" + query);
      setDocument(next);
      setDraft(next.config);
      setChanges({});
      setAfter(null);
    } catch (e) {
      setError(e.message);
    } finally {
      setBusy(false);
    }
  }
  useEffect(() => {
    reload();
  }, []);

  function change(path, value) {
    setDraft((current) => {
      const next = structuredClone(current);
      let target = next;
      for (const part of path.slice(0, -1)) {
        target[part] ??= {};
        target = target[part];
      }
      Object.defineProperty(target, path.at(-1), {
        value,
        writable: true,
        enumerable: true,
        configurable: true,
      });
      return next;
    });
    setChanges((current) => ({ ...current, [JSON.stringify(path)]: { path, value } }));
    setAfter(null);
    setMessage("");
    setError("");
  }

  async function submit(path) {
    setBusy(true);
    setError("");
    setMessage("");
    try {
      const result = await request(path + query, {
        method: path.endsWith("validate") ? "POST" : "PUT",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify({ version: document.version, changes: Object.values(changes) }),
      });
      if (path.endsWith("validate")) {
        setAfter(result);
        setMessage("Configuration is valid. Review the YAML changes before saving.");
      } else {
        setDocument(result);
        setDraft(result.config);
        setChanges({});
        setAfter(null);
        setMessage("Saved. Choose Start or Restart to apply changes.");
      }
    } catch (e) {
      setError(
        e.message.startsWith("409:")
          ? "Configuration changed elsewhere. Reload the latest version before saving."
          : e.message.replace(/^\d+: /, ""),
      );
    } finally {
      setBusy(false);
    }
  }

  const changed = Object.keys(changes).length > 0;
  useEffect(() => {
    if (!changed) return;
    setDraftPath(current);
    return () => setDraftPath("");
  }, [changed, current, setDraftPath]);

  if (!document)
    return (
      <header>
        <h1 className={title}>Configuration</h1>
        <p
          role={error ? "alert" : "status"}
          className={error ? "mt-3 text-red-800" : "mt-3 text-slate-600"}
        >
          {error || (busy ? "Loading configuration…" : "Configuration unavailable.")}
        </p>
        <button className={button + " mt-4"} disabled={busy} onClick={reload}>
          Reload
        </button>
      </header>
    );

  if (readOnly)
    return (
      <section className={card}>
        <h1 className={title}>Configuration</h1>
        <pre className="mt-4 overflow-auto text-sm">{document.yaml}</pre>
      </section>
    );

  const primary = button + " enabled:bg-teal-100! enabled:text-teal-900!";
  return (
    <div className="space-y-5">
      <header>
        <h1 className={title}>Configuration</h1>
        <p className="mt-2 text-slate-600">
          Start and Restart load saved settings. Resume keeps the settings from the current run.
          {" "}<a className={link} href="#docs/yaml-reference" target="_blank" rel="noopener">YAML reference</a>
        </p>
        {!!document.warnings?.length && (
          <aside
            className="mt-4 rounded-lg border border-amber-300 bg-slate-50 p-3 text-sm text-amber-800"
            aria-label="Configuration warnings"
          >
            <ul className="list-disc space-y-1 pl-5">
              {document.warnings.map((warning, i) => (
                <li key={i}>{warning}</li>
              ))}
            </ul>
          </aside>
        )}
      </header>
      {current !== selected && (
        <div className="space-y-2 text-amber-800" role="alert">
          <p>These unsaved changes belong to {current}. Select that file again to keep editing.</p>
          <button className={button} onClick={() => setDraftPath("")}>
            Discard changes and open {selected}
          </button>
        </div>
      )}
      <fieldset disabled={busy || current !== selected} className="min-w-0 space-y-5 disabled:opacity-70">
        <section
          aria-labelledby="core-settings"
          className={card}
        >
          <h2 id="core-settings" className="mb-4 text-lg font-semibold text-slate-950">
            Simulation settings
          </h2>
          <div className="grid gap-x-5 gap-y-4 sm:grid-cols-2">
            <label className="block text-sm font-medium text-slate-900 sm:col-span-2">
              Base URL
              <input
                className={input}
                type="url"
                value={draft.base_url ?? ""}
                onChange={(e) => change(["base_url"], e.target.value)}
              />
              <span className={help}>
                Service address used to build requests. Editing this can affect how stored credentials
                are sent.
              </span>
            </label>
            <label className="block text-sm font-medium text-slate-900">
              Simulation timezone
              <input
                className={input}
                value={draft.simulation?.timezone ?? "UTC"}
                onChange={(e) => change(["simulation", "timezone"], e.target.value)}
              />
              <span className={help}>Timezone for simulation schedules, such as Asia/Jakarta.</span>
            </label>
            <label className="block text-sm font-medium text-slate-900">
              Time scale
              <input
                className={input}
                type="number"
                min="0"
                step="any"
                value={draft.simulation?.time_scale ?? 1}
                onChange={(e) =>
                  change(
                    ["simulation", "time_scale"],
                    e.target.value === "" ? "" : Number(e.target.value),
                  )
                }
              />
              <span className={help}>Higher values make simulation time advance faster.</span>
            </label>
          </div>
        </section>
        <section
          aria-labelledby="population-settings"
          className={card}
        >
          <h2 id="population-settings" className="mb-4 text-lg font-semibold text-slate-950">
            Population
          </h2>
          <div className="grid gap-x-5 gap-y-4 sm:grid-cols-2">
            <label className="block text-sm font-medium text-slate-900">
              Population size
              <input
                className={input}
                type="number"
                min="1"
                step="1"
                value={draft.population?.size ?? ""}
                onChange={(e) =>
                  change(["population", "size"], e.target.value === "" ? "" : Number(e.target.value))
                }
              />
              <span className={help}>Number of simulated people.</span>
            </label>
            <label className="block text-sm font-medium text-slate-900">
              Locale
              <input
                className={input}
                value={draft.population?.locale ?? ""}
                onChange={(e) => change(["population", "locale"], e.target.value)}
              />
              <span className={help}>
                Locale for generated names and visitor details, such as en-US.
              </span>
            </label>
          </div>
          <Personas personas={draft.population?.personas ?? []} change={change} />
        </section>
        <FeatureActions features={draft.features ?? {}} change={change} />
        <div className="grid gap-2 sm:flex sm:items-center">
          <button className={button + " sm:mr-auto"} disabled={busy} onClick={reload}>
            Reload
          </button>
          <button
            className={after ? button : primary}
            disabled={busy || !changed}
            onClick={() => submit("/api/config/validate")}
          >
            Validate changes
          </button>
          <button
            className={after ? primary : button}
            disabled={busy || !changed || !after}
            onClick={() => submit("/api/config")}
          >
            Save configuration
          </button>
        </div>
        {changes[JSON.stringify(["base_url"])] && (
          <p
            className="rounded-lg border border-amber-300 bg-slate-50 p-3 text-sm text-amber-800"
            role="status"
          >
            Base URL changed. Check that stored credentials are appropriate for this destination.
          </p>
        )}
        {error && (
          <p className="rounded-lg bg-slate-50 p-3 text-sm text-red-800" role="alert">
            {error}
          </p>
        )}
        {message && (
          <p className="rounded-lg bg-teal-100 p-3 text-sm text-teal-900" role="status">
            {message}
          </p>
        )}
        {!!after?.warnings?.length && (
          <aside
            className="rounded-lg border border-amber-300 bg-slate-50 p-3 text-sm text-amber-800"
            aria-label="Validation warnings"
          >
            <ul className="list-disc space-y-1 pl-5">
              {[...new Set(after.warnings)]
                .filter((warning) => !document.warnings?.includes(warning))
                .map((warning) => (
                  <li key={warning}>{warning}</li>
                ))}
            </ul>
          </aside>
        )}
      </fieldset>
      <section className={card}>
        <h2 className="text-lg font-semibold text-slate-950">YAML comparison</h2>
        <p className="mt-1 text-sm text-slate-600">
          Compare the loaded configuration with the validated result.
        </p>
        <div className="mt-4 grid gap-4 lg:grid-cols-2">
          <label className="block text-sm font-medium">
            Before
            <textarea className={input + " min-h-72 font-mono text-xs placeholder:text-slate-600"} readOnly value={document.yaml} />
          </label>
          <label className="block text-sm font-medium">
            After
            <textarea
              className={input + " min-h-72 font-mono text-xs placeholder:text-slate-600"}
              readOnly
              value={after?.yaml ?? ""}
              placeholder="Validate changes to preview the resulting YAML."
            />
          </label>
        </div>
      </section>
    </div>
  );
}
