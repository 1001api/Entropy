import { useEffect, useRef, useState } from "react";
import { FilePlus2, Pause, Play, RefreshCw, RotateCcw, Settings2, SkipForward, Square } from "lucide-react";
import { button, card, link, title } from "./common";
import { dateTime } from "./metrics";

const iconSize = " h-9 w-8 shrink-0 p-0! sm:w-9";
const speeds = [1, 5, 10, 30, 60, 120];
const icons = { Start: Play, Resume: Play, Pause, Restart: RefreshCw, Skip: SkipForward, Stop: Square };
const controls = {
    stopped: ["Start"],
    running: ["Skip", "Pause", "Restart", "Stop"],
    paused: ["Resume", "Restart", "Stop"],
};
const primary = button + " enabled:bg-teal-100! enabled:text-teal-900! enabled:hover:bg-teal-100/75!";

export async function simulation(action, query) {
    const response = await fetch(
        action ? "/api/simulation/" + action.toLowerCase() + "?" + new URLSearchParams(query) : "/api/simulation",
        { method: action ? "POST" : "GET" },
    );
    if (!response.ok) throw Error((await response.text()) || "Simulation unavailable");
    return response.json();
}

export function SimulationControls({ world, onSelection, onTransition, editing }) {
    const resetDialog = useRef(null);
    const [status, setStatus] = useState({});
    const [pending, setPending] = useState("");
    const [error, setError] = useState("");
    const { state, path, configs, locked } = status;
    useEffect(() => {
        if (pending) return;
        let active = true;
        let timer;
        async function refresh() {
            try {
                const result = await simulation();
                if (active) {
                    setStatus(result);
                    onSelection(result);
                }
            } catch (e) {
                if (active) setStatus((last) => ({ path: last.path, error: e.message }));
            }
            if (active) timer = setTimeout(refresh, 5000);
        }
        refresh();
        return () => {
            active = false;
            clearTimeout(timer);
        };
    }, [pending, onSelection]);

    async function transition(action, selection) {
        setPending(action);
        setError("");
        try {
            const query = { current: path };
            if (action === "Reset") query.confirm = true;
            if (action === "Speed") query.scale = selection;
            else if (selection) query.path = selection;
            const result = await simulation(action, query);
            setStatus(result);
            onSelection(result);
            onTransition();
        } catch (e) {
            setError(selection ? selection + " - " + e.message : e.message);
        } finally {
            setPending("");
        }
    }

    if (status.demo) return (
        <section className={card + " flex flex-wrap items-center gap-3"} aria-label="Live demo">
            <strong className="text-teal-800">Live demo</strong>
            <span>{status.demo.toLocaleString()} riders · {world?.scale ?? 1}× speed</span>
            <a className={link} href="#world">Manage events</a>
            {status.target && <a className={link} href="#target">Target application</a>}
            <a className={link} href="#configuration">View configuration</a>
            {world?.simulation_time && <span className="ml-auto">{dateTime(world.simulation_time, world.timezone)} {world.timezone}</span>}
        </section>
    );

    const canSelect = state === "stopped" && !locked;
    return (
        <section className={card} aria-label="Simulation controls">
            {!state ? (
                <p role="status">{status.error ? "Simulation unavailable" : "Connecting…"}</p>
            ) : !path && !configs.length ? (
                <>
                    <h1 className={title}>Create your first configuration</h1>
                    <p className="mt-2 max-w-prose text-slate-600">
                        Create a starter <code>entropy.yaml</code> in the current directory.
                        Review the target URL and visitor settings before you start the simulation.
                    </p>
                    <button className={primary + " mt-4"} disabled={!!pending} onClick={() => transition("Create")}>
                        <FilePlus2 size={16} aria-hidden="true" />
                        {pending ? "Creating…" : "Create configuration"}
                    </button>
                    <a className={link + " ml-3 inline-block"} href="#docs/your-first-request">Run the starter</a>
                </>
            ) : (
                <>
                    {!path && (
                        <header className="mb-4">
                            <h1 className={title}>Choose a configuration</h1>
                            <p className="mt-2 text-slate-600">
                                Select a file to view its reports and settings. Traffic starts when you choose Start.
                            </p>
                        </header>
                    )}
                    {path && world?.simulation_time && (
                        <div className="mb-3 flex flex-wrap items-center gap-x-4 gap-y-1 text-xs text-slate-600">
                            <b className="font-semibold text-slate-900">{world.target}</b>
                            <span>Simulation time {dateTime(world.simulation_time, world.timezone)} {world.timezone}{state !== "running" && " · Clock frozen"}</span>
                        </div>
                    )}
                    <div className="flex flex-wrap items-center gap-3">
                        {path && (
                            <div className="flex items-center gap-2.5">
                                <span className="font-semibold">Simulation</span>
                                <span
                                    className={"rounded-full px-2.5 py-1 text-xs font-semibold capitalize " +
                                        (state === "running" ? "bg-teal-100 text-teal-900" : "bg-slate-100 text-slate-800")}
                                    role="status"
                                >
                                    {state}
                                </span>
                            </div>
                        )}
                        <select
                            aria-label="Configuration file"
                            className="min-w-0 max-w-full flex-[1_1_16rem] rounded-md border border-slate-300 bg-white px-3 py-2 text-sm enabled:cursor-pointer enabled:hover:bg-slate-50 disabled:bg-slate-50 disabled:text-slate-700"
                            value={path}
                            title={canSelect ? path : locked ? "Configuration fixed for this run" : "Stop the simulation to switch configurations"}
                            disabled={!canSelect || !!pending}
                            onChange={(e) => transition("Select", e.target.value)}
                        >
                            {!path && <option value="" disabled>Select a file…</option>}
                            {configs.map((file) => <option key={file}>{file}</option>)}
                        </select>
                        {pending === "Select" && <span role="status">Opening…</span>}
                        {path && (
                            <div className="flex items-center gap-1 sm:gap-2">
                                {state === "running" && (
                                    <select className={button + " h-9 pl-2!"} aria-label="Simulation speed" title="Simulation speed"
                                        value={world?.scale || ""} disabled={!!pending || !world?.scale}
                                        onChange={e => transition("Speed", e.target.value)}>
                                        {!speeds.includes(world?.scale) && <option value={world?.scale || ""}>{world?.scale ? world.scale + "×" : "…"}</option>}
                                        {speeds.map(n => <option key={n} value={n}>{n}×</option>)}
                                    </select>
                                )}
                                {controls[state].map((action) => {
                                    const Icon = icons[action];
                                    const label = action === "Skip" ? "Skip to next decision" : action + " simulation";
                                    return (
                                        <button
                                            key={action}
                                            className={(action === "Start" || action === "Resume" ? primary : button) + iconSize}
                                            disabled={!!pending}
                                            aria-label={label}
                                            title={label}
                                            onClick={() => transition(action)}
                                        >
                                            <Icon size={16} aria-hidden="true" />
                                        </button>
                                    );
                                })}
                                {!editing && state === "stopped" && (
                                    <a href="#configuration" className={button + iconSize} aria-label="Edit configuration" title="Edit configuration">
                                        <Settings2 size={16} aria-hidden="true" />
                                    </a>
                                )}
                                <button
                                    className={button + iconSize + " enabled:text-red-800!"}
                                    disabled={!!pending}
                                    aria-label="Reset simulation"
                                    title="Reset simulation"
                                    aria-haspopup="dialog"
                                    onClick={() => resetDialog.current.showModal()}
                                >
                                    <RotateCcw size={16} aria-hidden="true" />
                                </button>
                                <dialog
                                    key={path}
                                    ref={resetDialog}
                                    aria-labelledby="reset-title"
                                    aria-describedby="reset-details"
                                    className="m-auto w-[calc(100%-2rem)] max-w-md rounded-2xl bg-white p-5 text-slate-900 shadow-xl backdrop:bg-black/60 sm:p-6"
                                >
                                    <h2 id="reset-title" className="text-xl font-semibold">Reset simulation?</h2>
                                    <div id="reset-details" className="mt-3 space-y-3 text-sm leading-6 text-slate-700">
                                        <p>
                                            This permanently deletes all visitors, sessions, stored credentials, pending writes, history and metrics
                                            in the local world <strong>{status.world}</strong>. You can’t undo this.
                                        </p>
                                        <p>
                                            The new world will stay paused with the saved settings from <strong>{path}</strong> until you choose Resume.
                                            The target API keeps its data, so writes may repeat.
                                        </p>
                                    </div>
                                    <div className="mt-6 flex flex-wrap justify-end gap-3">
                                        <button className={button} onClick={() => resetDialog.current.close()}>Cancel</button>
                                        <button
                                            className={button + " border-transparent! bg-red-800! text-white! enabled:hover:bg-red-700!"}
                                            onClick={() => {
                                                resetDialog.current.close();
                                                transition("Reset");
                                            }}
                                        >
                                            Reset
                                        </button>
                                    </div>
                                </dialog>
                            </div>
                        )}
                    </div>
                </>
            )}
            {(error || status.error) && <p className="mt-3 text-sm text-red-800" role="alert">{error || status.error}</p>}
        </section>
    );
}
