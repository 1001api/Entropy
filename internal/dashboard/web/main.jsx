import { Target } from "./target";
import { Schedule } from "./schedule";
import {
    Activity,
    Globe,
    BookOpen,
    Route,
    Funnel,
    Contact,
    CalendarDays,
    ChartScatter,
    TriangleAlert,
    GitCompare,
    Timer,
    Ban,
    ChartNoAxesCombined,
    CircleAlert,
    History,
    Layers,
    LayoutDashboard,
    List,
    Network,
    Menu,
    PanelLeftClose,
    PanelLeftOpen,
    Waypoints,
    X,
    Moon,
    Sun,
    Server,
    Settings,
    Users,
    Zap,
} from "lucide-react";
import {
    button,
    card,
    link,
    table,
    title,
    number,
    percent,
    ms,
    useRows,
    useStream,
    Message,
    Visitor,
    Grains,
    Summary,
    Expand,
} from "./common";
import { useEffect, useRef, useState } from "react";
import { createRoot } from "react-dom/client";
import { wib } from "./metrics";
import { Overview, Endpoints } from "./overview";
import { Configuration } from "./configuration";
import { Behavior } from "./behavior";
import { Runs } from "./runs";
import { Insights } from "./insights";
import { Filters } from "./filters";
import { Explorer } from "./explorer";
import { WorldPage } from "./world";
import { SimulationControls } from "./simulation";
import { Docs } from "./docs";

const groups = {
    Monitor: {
        overview: "Overview",
        world: "World events",
        live: "Live activity",
        target: "Target application",
        health: "Worker health",
    },
    Behavior: {
        journeys: "Visitor journeys",
        funnels: "Conversion funnels",
        personas: "Personas",
        patterns: "Activity patterns",
    },
    Visitors: { users: "People", sessions: "Sessions", events: "Events" },
    Performance: {
        insights: "Load and latency",
        metrics: "Time series",
        features: "Features",
        actions: "Actions",
        endpoints: "Endpoints",
    },
    Diagnostics: {
        errors: "Errors",
        blocked: "Blocked actions",
        anomalies: "Anomalies",
    },
    Experiments: { runs: "Run history", compare: "Compare runs" },
    Help: { docs: "Docs" },
};
const pages = Object.assign({ configuration: "Configuration" }, ...Object.values(groups));
const icons = {
    journeys: Route,
    funnels: Funnel,
    personas: Contact,
    patterns: CalendarDays,
    insights: ChartScatter,
    anomalies: TriangleAlert,
    runs: Timer,
    compare: GitCompare,
    overview: LayoutDashboard,
    world: Globe,
    live: Activity,
    target: Network,
    health: Server,
    users: Users,
    sessions: History,
    events: List,
    metrics: ChartNoAxesCombined,
    features: Layers,
    actions: Zap,
    endpoints: Network,
    errors: CircleAlert,
    blocked: Ban,
    configuration: Settings,
    docs: BookOpen,
};
function Icon({ name }) {
    const Glyph = icons[name];
    return <Glyph aria-hidden="true" size={18} strokeWidth={1.75} />;
}

function Timeline({ rows }) {
    return (
        <ol className="space-y-5">
            {rows.map((e, i) => (
                <li className="space-y-1.5 text-slate-600" key={i}>
                    <b className="font-semibold text-slate-900">
                        {[e.action, e.method, e.endpoint, e.status, e.outcome]
                            .filter(Boolean)
                            .join(" · ")}
                    </b>
                    <div>
                        Visitor <Visitor id={e.user_id} /> · {wib(e.wall)} WIB ·{" "}
                        {ms(e.duration_ms)}
                    </div>
                    <details className="group space-y-2">
                        <Summary
                            meta={
                                e.requests?.length > 0 &&
                                "parallel requests (" + e.requests.length + ")"
                            }
                        >
                            Event details
                        </Summary>
                        {e.requests?.map((r, j) => (
                            <div key={j}>
                                {[
                                    [r.method, r.endpoint]
                                        .filter(Boolean)
                                        .join(" "),
                                    r.status,
                                    r.outcome,
                                    ms(r.duration_ms),
                                ].join(" · ")}
                            </div>
                        ))}
                        {Object.entries(e)
                            .filter(
                                ([k]) =>
                                    ![
                                        "requests",
                                        "action",
                                        "endpoint",
                                        "method",
                                        "outcome",
                                        "user_id",
                                    ].includes(k),
                            )
                            .map(([k, v]) => {
                                const value = timestamp(k)
                                    ? wib(v) + " WIB"
                                    : v;
                                return k.replaceAll("_", " ") + ": " + value;
                            })
                            .join(" · ")}
                    </details>
                </li>
            ))}
        </ol>
    );
}

function timestamp(k, page) {
    return (
        ["wall", "virtual", "due", "started_at", "ended_at"].includes(k) ||
        (k === "label" && page === "metrics")
    );
}
function cell(k, v, page) {
    if (v == null) return "-";
    if (k === "active" && typeof v === "boolean") return v ? "Yes" : "No";
    if (timestamp(k, page)) return wib(v);
    if (k === "user_id") return <Visitor id={v} />;
    if (k.endsWith("_rate") || k === "participation") return percent(v);
    if (k === "counters")
        return Object.entries(v).map(([key, n]) => (
            <div key={key}>
                {key}: {number(n)}
            </div>
        ));
    if (typeof v === "number" && !k.endsWith("_id")) return number(v);
    return String(v);
}
function Table({ rows, page }) {
    const first = [
        "user_id",
        "session_id",
        "label",
        "executions",
        "users",
        "sessions",
        "success_rate",
        "rejection_rate",
        "p50_ms",
        "p95_ms",
        "p99_ms",
    ];
    const keys = [...new Set([...first, ...Object.keys(rows[0])])].filter((k) =>
        Object.hasOwn(rows[0], k),
    );
    return (
        <div className="overflow-auto" tabIndex={0}>
            <table
                className={
                    table +
                    " whitespace-nowrap [&_tr>*:first-child]:sticky [&_tr>*:first-child]:left-0 [&_tr>*:first-child]:min-w-20 [&_tr>*:first-child]:bg-slate-50"
                }
            >
                <thead>
                    <tr>
                        {keys.map((k) => (
                            <th
                                scope="col"
                                key={k}
                                className="first-letter:uppercase"
                            >
                                {k === "label" && page === "metrics"
                                    ? "Interval"
                                    : k
                                          .replace("_id", " ID")
                                          .replaceAll("_", " ")}
                                {timestamp(k, page) && " (WIB)"}
                            </th>
                        ))}
                    </tr>
                </thead>
                <tbody>
                    {rows.map((row, i) => (
                        <tr key={i}>
                            {keys.map((k) => (
                                <td
                                    key={k}
                                    className={
                                        [
                                            "label",
                                            "action",
                                            "counters",
                                        ].includes(k) && !timestamp(k, page)
                                            ? "min-w-28 max-w-44 whitespace-normal sm:min-w-48 sm:max-w-80"
                                            : undefined
                                    }
                                >
                                    {cell(k, row[k], page)}
                                </td>
                            ))}
                        </tr>
                    ))}
                </tbody>
            </table>
        </div>
    );
}

function Report({ path, page, filters }) {
    const [offset, move] = useState(0);
    const [refresh, reload] = useState(0);
    const state = useRows(
        path +
            (path.includes("?") ? "&" : "?") +
            new URLSearchParams({ ...filters, limit: 20, offset }),
        refresh,
    );
    const { rows, loading } = state;
    const [url, setURL] = useState();
    useEffect(() => {
        if (!rows?.length) return;
        const href = URL.createObjectURL(
            new Blob([JSON.stringify(rows, null, 2)], {
                type: "application/json",
            }),
        );
        setURL(href);
        return () => URL.revokeObjectURL(href);
    }, [rows]);
    return (
        <>
            <div className="mb-5 flex flex-wrap items-center gap-2.5">
                {page === "metrics" && (
                    <Grains
                        value={path.split("=")[1] || "minute"}
                        change={(g) => (location.hash = "metrics?grain=" + g)}
                    />
                )}
                <button
                    className={button}
                    disabled={loading}
                    onClick={() => reload(refresh + 1)}
                >
                    Refresh
                </button>
                {!!rows?.length && (
                    <a
                        className={link}
                        href={url}
                        download={
                            "entropy-" +
                            path.replaceAll(/[^a-z0-9]+/g, "-") +
                            "-" +
                            offset +
                            ".json"
                        }
                    >
                        Download page as JSON
                    </a>
                )}
            </div>
            {!rows?.length ? (
                <Message state={state} />
            ) : "wall" in rows[0] ? (
                <Timeline key={state.updated} rows={rows} />
            ) : (
                <Table rows={rows} page={page} />
            )}
            {(offset > 0 || rows?.length === 20) && (
                <div className="mt-5 flex flex-wrap items-center gap-2.5">
                    <button
                        className={button}
                        disabled={!offset || loading}
                        onClick={() => move(offset - 20)}
                    >
                        Previous
                    </button>
                    Page {offset / 20 + 1}
                    <button
                        className={button}
                        disabled={rows?.length !== 20 || loading}
                        onClick={() => move(offset + 20)}
                    >
                        Next
                    </button>
                </div>
            )}
        </>
    );
}

function RequestDetails({ path, back }) {
    const state = useRows(path, 0);
    const q = new URLSearchParams(path.slice(7));
    const r = state.rows;
    const href = (filters) =>
        "#report?" +
        new URLSearchParams({
            ...Object.fromEntries(q),
            end: q.get("end") || r.end,
            ...filters,
        });
    const labels = [...q]
        .filter(([key]) => !["minutes", "bucket", "end"].includes(key))
        .map(([key, value]) => (key === "failed" ? "Failures" : value));
    return (
        <>
            <a className={link} href={back}>
                Back to Overview
            </a>
            <h1 className={title}>{labels.join(" · ") || "Request details"}</h1>
            {!r ? (
                <Message state={state} />
            ) : (
                <>
                    <section className={card}>
                        <p>
                            {wib(r.start)} – {wib(r.end)} WIB
                        </p>
                        <p className="mt-2">
                            {number(r.current.requests)} attempts ·{" "}
                            {number(r.current.errors)} failures ·{" "}
                            {number(r.current.rejected)} rejected · P95{" "}
                            {ms(r.current.p95_ms)}
                        </p>
                        {Date.now() - Date.parse(r.start) > 21600000 && (
                            <p className="text-amber-800">
                                Some of this window is outside the six-hour
                                retention period.
                            </p>
                        )}
                    </section>
                    <Endpoints report={r} href={href} />
                    <section className={card}>
                        <h2 className="mb-4 text-base font-semibold">
                            Latest {r.attempts.length} matching attempts
                        </h2>
                        <Timeline rows={r.attempts} />
                    </section>
                </>
            )}
        </>
    );
}

function ThemeToggle() {
    const root = document.documentElement;
    const [light, setLight] = useState(root.classList.contains("light"));
    const Icon = light ? Moon : Sun;
    const label = light ? "Switch to dark mode" : "Switch to light mode";
    function toggle() {
        const next = root.classList.toggle("light");
        setLight(next);
        try {
            localStorage.setItem("sim.theme", next ? "light" : "dark");
        } catch {
            // Storage may be blocked. Keep the selection for this page.
        }
    }
    return (
        <button
            className="sidebar-button"
            onClick={toggle}
            aria-label={label}
            title={label}
        >
            <Icon size={18} aria-hidden="true" />
        </button>
    );
}

const desktop = window.matchMedia("(min-width: 48rem)");

function Sidebar({ page, counts, target }) {
    const drawer = useRef(null);
    const [mobile, setMobile] = useState(!desktop.matches);
    const [collapsed, setCollapsed] = useState(() => {
        try {
            return localStorage.getItem("sim.collapsed") === "true";
        } catch {
            return false;
        }
    });
    const compact = !mobile && collapsed;
    useEffect(() => {
        const resize = () => setMobile(!desktop.matches);
        const close = () => drawer.current?.close();
        desktop.addEventListener("change", resize);
        window.addEventListener("hashchange", close);
        return () => {
            desktop.removeEventListener("change", resize);
            window.removeEventListener("hashchange", close);
        };
    }, []);

    function toggle() {
        if (mobile) return drawer.current.close();
        setCollapsed(!collapsed);
        try {
            localStorage.setItem("sim.collapsed", String(!collapsed));
        } catch {
            // Storage may be blocked. Keep the selection for this page.
        }
    }

    function item(id) {
        const count = counts[id];
        const detail = count
            ? number(count) + (id === "errors" ? " in the past minute" : " currently blocked")
            : "";
        const label = pages[id] + (detail ? ", " + detail : "");
        return (
            <a
                key={id}
                className="sidebar-link"
                href={"#" + id}
                target={id === "docs" && page === "configuration" ? "_blank" : undefined}
                aria-current={id === page ? "page" : undefined}
                aria-label={label}
                title={compact ? label : detail || undefined}
                onClick={() => drawer.current?.close()}
            >
                <Icon name={id} />
                {!compact && pages[id]}
                {!!count && (
                    <span className={compact
                        ? "absolute top-1 right-1 size-2 rounded-full bg-amber-600"
                        : "ml-auto rounded bg-amber-600/10 px-1.5 text-xs text-amber-800"}>
                        {!compact && number(count)}
                    </span>
                )}
            </a>
        );
    }

    const brand = (
        <span className="flex items-center gap-2.5 text-xl font-semibold tracking-tight">
            <Waypoints className="text-teal-700" size={26} aria-hidden="true" />
            Entropy
        </span>
    );
    const action = mobile ? "Close menu" : compact ? "Expand sidebar" : "Collapse sidebar";
    const sidebar = (
        <div className="flex h-full flex-col">
            <header className="flex h-16 shrink-0 items-center justify-between px-3.5">
                {!compact && <div className="pl-1.5">{brand}</div>}
                <button className="sidebar-button group" onClick={toggle} title={action} aria-label={action}>
                    {mobile ? <X size={20} /> : compact ? (
                        <>
                            <Waypoints className="text-teal-700 group-hover:hidden group-focus-visible:hidden" size={26} />
                            <PanelLeftOpen className="hidden group-hover:block group-focus-visible:block" size={18} />
                        </>
                    ) : <PanelLeftClose size={18} />}
                </button>
            </header>
            <nav className="min-h-0 flex-1 overflow-y-auto overscroll-contain px-3 pt-2 pb-4" aria-label="Dashboard">
                {Object.entries(groups).map(([group, links]) => (
                    <section key={group} aria-label={group}
                        className={compact ? "mt-2 border-t border-slate-200 pt-2 first:mt-0 first:border-0 first:pt-0" : "mt-5 first:mt-0"}>
                        {!compact && <h2 className="mb-1 px-3 text-[11px] font-semibold tracking-widest text-slate-600 uppercase">{group}</h2>}
                        {Object.keys(links).map(id => id === "target" && !target ? null : item(id))}
                    </section>
                ))}
            </nav>
            <footer className={"flex shrink-0 items-center justify-between gap-1 border-t border-slate-200 p-3 " + (compact ? "flex-col" : "")}>
                {item("configuration")}
                <ThemeToggle />
            </footer>
        </div>
    );
    if (!mobile) return (
        <aside className={"sidebar fixed inset-y-0 left-0 z-20 border-r border-slate-200 bg-white " + (compact ? "compact" : "")}>
            {sidebar}
        </aside>
    );
    return (
        <>
            <header className="flex items-center justify-between border-b border-slate-200 bg-white px-5 py-3">
                {brand}
                <button className="sidebar-button" aria-label="Open menu" aria-haspopup="dialog" onClick={() => drawer.current.showModal()}>
                    <Menu size={20} />
                </button>
            </header>
            <dialog ref={drawer} aria-label="Dashboard menu"
                className="sidebar-drawer m-0 h-dvh max-h-none w-72 max-w-[90vw] bg-white text-slate-900 backdrop:bg-black/50"
                onClick={event => {
                    if (event.target === event.currentTarget) drawer.current.close();
                }}>
                {sidebar}
            </dialog>
        </>
    );
}

function Diagnostics({ page, filters }) {
    const [refresh, reload] = useState(0);
    const state = useRows("report?" + new URLSearchParams(filters), refresh);
    return (
        <section className="space-y-4 fullscreen:overflow-auto fullscreen:bg-(--canvas) fullscreen:p-5">
            <header className="flex items-center gap-2">
                <h1 className={title + " mr-auto"}>{pages[page]}</h1>
                <Expand label={pages[page]} />
                <button
                    className={button}
                    disabled={state.loading}
                    onClick={() => reload(refresh + 1)}
                >
                    Refresh
                </button>
            </header>
            {state.rows ? (
                <Insights report={state.rows} page={page} filters={filters} />
            ) : (
                <Message state={state} />
            )}
        </section>
    );
}

const filteredPages = [
    ...Object.keys(groups.Behavior),
    ...Object.keys(groups.Performance),
    "events",
    "errors",
    "anomalies",
];

function App() {
    const [hash, route] = useState(location.hash.slice(1));
    const [{ path: configPath = "", state: runState, demo, target }, selectConfig] = useState({});
    const [draftPath, setDraftPath] = useState("");
    const [simulationRefresh, refreshSimulation] = useState(0);
    const [filters, setFilters] = useState({ minutes: "1" });
    const [overviewRange, setOverviewRange] = useState(() => ({
        minutes: hash.match(/^overview[?]minutes=(1|5|15|60|360)$/)?.[1] || "1",
    }));
    const query = new URLSearchParams(filters).toString();
    const path =
        (Object.hasOwn(pages, hash) && (hash !== "target" || target)) ||
        (target && /^target\/\d+$/.test(hash)) ||
        hash.startsWith("docs/") ||
        /^overview\?minutes=(1|5|15|60|360)$/.test(hash) ||
        hash.startsWith("report?") ||
        /^(users\/\d+\/events|metrics\?grain=(minute|hour|day))$/.test(hash)
            ? hash
            : "overview";
    const page = path.split(/[/?]/)[0];
    const filtered = filteredPages.includes(page);
    const viewKey = [
        configPath,
        path,
        simulationRefresh,
        filtered ? query : "",
    ].join(":");
    const stream = useStream(configPath + simulationRefresh, !!configPath);
    const [behaviorRefresh, refreshBehavior] = useState(0);
    const [minute, tick] = useState(0);
    useEffect(() => {
        const timer = setInterval(() => {
            if (!document.hidden) tick((n) => n + 1);
        }, 60000);
        return () => clearInterval(timer);
    }, []);
    const health = useRows(
        configPath ? "health" : "",
        configPath + ":" + minute + ":" + simulationRefresh,
    );
    const counts = {
        errors: stream.data.errors,
        blocked: health.rows?.[0]?.blocked,
    };
    const heading = path.startsWith("users/")
        ? "Visitor " + path.split("/")[1] + " history"
        : pages[page];
    useEffect(() => {
        function navigate() {
            const next = location.hash.slice(1);
            const range = next.match(/^overview[?]minutes=(1|5|15|60|360)$/);
            if (range) setOverviewRange({ minutes: range[1] });
            route(next);
            window.scrollTo(0, 0);
        }
        window.addEventListener("hashchange", navigate);
        return () => window.removeEventListener("hashchange", navigate);
    }, []);
    return (
        <>
            <Sidebar target={target} page={page} counts={counts} />
            <main className="space-y-4 px-3 sm:space-y-5 pt-5 pb-16 wrap-anywhere sm:px-8 md:pt-7 xl:px-14">
                {target && (
                    <aside aria-label="Simulation notice" className="flex items-start gap-3 rounded-xl border border-amber-600/40 bg-amber-600/10 px-4 py-3 text-amber-800">
                        <TriangleAlert aria-hidden="true" size={18} className="mt-0.5 shrink-0" />
                        <p>
                            <strong>Simulated TransJakarta API.</strong>{" "}
                            Entropy sends requests to a local replica. This demo has no connection to TransJakarta’s official systems. Do not use it for travel planning.
                        </p>
                    </aside>
                )}
                <SimulationControls
                    world={stream.data.world}
                    onSelection={selectConfig}
                    onTransition={() => refreshSimulation((n) => n + 1)}
                    editing={page === "configuration"}
                />
                {configPath && page === "overview" && <Schedule key={configPath} path={configPath} runState={runState} refresh={simulationRefresh} />}
                {configPath && filtered && (
                    <Filters
                        key={configPath}
                        configPath={configPath}
                        filters={filters}
                        change={setFilters}
                    />
                )}
                {page === "docs" ? <Docs path={path} /> : !configPath ? null : page === "target" ? <Target key={path} visitor={path.split("/")[1]} /> : page === "configuration" ? (
                    <Configuration
                        key={draftPath || configPath}
                        current={draftPath || configPath}
                        selected={configPath}
                        readOnly={!!demo}
                        setDraftPath={setDraftPath}
                    />
                ) : page === "world" ? (
                    <WorldPage key={viewKey} readOnly={!!demo} current={configPath} state={runState} stream={stream} />
                ) : page === "overview" ? (
                    <Overview
                        key={viewKey}
                        filters={overviewRange}
                        changeRange={setOverviewRange}
                        configPath={configPath}
                        stream={stream}
                        health={health}
                        refreshHealth={() => tick((n) => n + 1)}
                    />
                ) : page === "report" ? (
                    <RequestDetails
                        key={viewKey}
                        path={path}
                        back="#overview"
                    />
                ) : page === "insights" || page === "anomalies" ? (
                    <Diagnostics key={viewKey} page={page} filters={filters} />
                ) : Object.hasOwn(groups.Behavior, page) ||
                  Object.hasOwn(groups.Experiments, page) ? (
                    <section className="space-y-4 fullscreen:overflow-auto fullscreen:bg-(--canvas) fullscreen:p-5">
                        <header className="flex items-center justify-between gap-2">
                            <h1 className={title}>{heading}</h1>
                            {page !== "journeys" && Object.hasOwn(groups.Behavior, page) && (
                                <button
                                    className={button + " ml-auto"}
                                    onClick={() =>
                                        refreshBehavior((n) => n + 1)
                                    }
                                >
                                    Refresh
                                </button>
                            )}
                            <Expand label={heading} />
                        </header>
                        {Object.hasOwn(groups.Behavior, page) ? (
                            <Behavior
                                refresh={behaviorRefresh}
                                configPath={configPath}
                                key={viewKey}
                                page={page}
                                filters={filters}
                            />
                        ) : (
                            <Runs key={viewKey} page={page} />
                        )}
                    </section>
                ) : page === "live" || Object.hasOwn(groups.Visitors, page) ? (
                    <Explorer target={target} key={viewKey} page={page} path={path} heading={heading}
                        stream={stream} health={health} filters={filtered ? filters : undefined} />
                ) : (
                    <>
                        <h1 className={title}>{heading}</h1>
                        <div className={card}>
                            <Report
                                filters={filtered ? filters : undefined}
                                key={viewKey}
                                page={page}
                                path={path}
                            />
                        </div>
                    </>
                )}
            </main>
        </>
    );
}
createRoot(document.getElementById("root")).render(<App />);
