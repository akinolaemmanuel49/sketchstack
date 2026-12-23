import { useEffect, useMemo, useState } from "react";

interface DriverSpec {
  id: string;
  name: string;
  database: string;
  description: string;
}

interface OptionSpec {
  id: string;
  name: string;
  description: string;
  default: boolean;
}

interface FrameworkSpec {
  id: string;
  name: string;
  description: string;
  drivers: DriverSpec[];
  options?: OptionSpec[];
}

interface LanguageSpec {
  id: string;
  name: string;
  description: string;
  needsModulePath: boolean;
  frameworks: FrameworkSpec[];
}

interface FeatureSpec {
  id: string;
  name: string;
  description: string;
  dependsOn?: string[];
}

interface PreviewFile {
  path: string;
  content: string;
  size: number;
}

export default function App() {
  const [languages, setLanguages] = useState<LanguageSpec[]>([]);
  const [features, setFeatures] = useState<FeatureSpec[]>([]);

  const [language, setLanguage] = useState("go");
  const [framework, setFramework] = useState("fiber");
  const [projectName, setProjectName] = useState("my-backend");
  const [modulePath, setModulePath] = useState("github.com/acme/my-backend");
  const [database, setDatabase] = useState("postgres");
  const [driver, setDriver] = useState("sqlx");
  const [asyncMode, setAsyncMode] = useState(true);
  const [pydanticMode, setPydanticMode] = useState(false);
  const [drfMode, setDrfMode] = useState(false);
  const [enabledFeatures, setEnabledFeatures] = useState<Record<string, boolean>>({
    user: true,
    auth: false,
    docker: true,
  });

  const [files, setFiles] = useState<PreviewFile[]>([]);
  const [selectedPath, setSelectedPath] = useState<string>("");
  const [previewErr, setPreviewErr] = useState<string>("");

  const [showPublish, setShowPublish] = useState(false);
  const [repoName, setRepoName] = useState("my-backend");
  const [visibility, setVisibility] = useState<"private" | "public">("private");
  const [branch, setBranch] = useState("main");
  const [commitMessage, setCommitMessage] = useState("");
  const [githubToken, setGithubToken] = useState("");
  const [publishing, setPublishing] = useState(false);
  const [publishResult, setPublishResult] = useState<{ url?: string; error?: string }>({});

  useEffect(() => {
    fetch("/api/stacks")
      .then((r) => r.json())
      .then((data) => {
        setLanguages(data.languages ?? []);
        setFeatures(data.features ?? []);
      })
      .catch((err) => setPreviewErr(String(err)));
  }, []);

  const currentLang = useMemo(
    () => languages.find((l) => l.id === language),
    [languages, language]
  );

  const currentFramework = useMemo(
    () => currentLang?.frameworks.find((f) => f.id === framework),
    [currentLang, framework]
  );

  const validDrivers = useMemo(() => {
    if (!currentFramework || database === "none") return [];
    return currentFramework.drivers.filter((d) => d.database === database);
  }, [currentFramework, database]);

  useEffect(() => {
    if (!currentLang) return;
    if (!currentLang.frameworks.some((f) => f.id === framework)) {
      const nextFw = currentLang.frameworks[0];
      if (nextFw) setFramework(nextFw.id);
    }
  }, [currentLang, framework]);

  useEffect(() => {
    if (database === "none") {
      setDriver("");
      return;
    }
    if (validDrivers.length > 0 && !validDrivers.some((d) => d.id === driver)) {
      setDriver(validDrivers[0].id);
    }
  }, [database, validDrivers, driver]);

  useEffect(() => {
    if (!currentFramework?.options) return;
    for (const opt of currentFramework.options) {
      if (opt.id === "async") setAsyncMode(opt.default);
      if (opt.id === "pydantic") setPydanticMode(opt.default);
      if (opt.id === "drf") setDrfMode(opt.default);
    }
  }, [currentFramework?.id]);

  const payload = useMemo(
    () => ({
      projectName: projectName || "my-backend",
      modulePath: currentLang?.needsModulePath ? modulePath : "",
      language,
      framework,
      database,
      driver,
      async: asyncMode,
      pydantic: pydanticMode,
      drf: drfMode,
      features: enabledFeatures,
    }),
    [
      projectName,
      modulePath,
      currentLang,
      language,
      framework,
      database,
      driver,
      asyncMode,
      pydanticMode,
      drfMode,
      enabledFeatures,
    ]
  );

  useEffect(() => {
    const timer = setTimeout(() => {
      fetch("/api/preview", {
        method: "POST",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify(payload),
      })
        .then(async (r) => {
          const data = await r.json();
          if (!r.ok) throw new Error(data.error || "Preview failed");
          setPreviewErr("");
          const nextFiles: PreviewFile[] = data.files ?? [];
          setFiles(nextFiles);
          if (nextFiles.length > 0 && !nextFiles.some((f) => f.path === selectedPath)) {
            setSelectedPath(nextFiles[0].path);
          }
        })
        .catch((err) => setPreviewErr(String(err)));
    }, 180);
    return () => clearTimeout(timer);
  }, [payload]);

  const toggleFeature = (id: string) => {
    setEnabledFeatures((prev) => {
      const next = { ...prev, [id]: !prev[id] };
      if (id === "auth" && next.auth) {
        next.user = true;
      }
      return next;
    });
  };

  const handleDownloadZip = async () => {
    const res = await fetch("/api/generate", {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify(payload),
    });
    if (!res.ok) return;
    const blob = await res.blob();
    const url = URL.createObjectURL(blob);
    const a = document.createElement("a");
    a.href = url;
    a.download = `${payload.projectName}.zip`;
    a.click();
    URL.revokeObjectURL(url);
  };

  const openPublishModal = () => {
    setRepoName(payload.projectName);
    setCommitMessage(`chore: initial scaffold via sketchstack (${language}/${framework})`);
    setPublishResult({});
    setShowPublish(true);
  };

  const handlePublish = async () => {
    setPublishing(true);
    setPublishResult({});
    try {
      const res = await fetch("/api/publish", {
        method: "POST",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify({
          config: payload,
          repoName,
          visibility,
          branch: branch || "main",
          commitMessage,
          githubToken,
        }),
      });
      const data = await res.json();
      if (!res.ok) throw new Error(data.error || "Publish failed");
      setPublishResult({ url: data.repoUrl });
    } catch (err) {
      setPublishResult({ error: err instanceof Error ? err.message : String(err) });
    } finally {
      setPublishing(false);
    }
  };

  const activeFile = files.find((f) => f.path === selectedPath);

  return (
    <div className="app">
      <header className="topbar">
        <div>
          <h1>SketchStack</h1>
          <span className="subtitle">Multi-language Backend Scaffolder</span>
        </div>
        <div className="actions">
          <button className="btn secondary" onClick={handleDownloadZip}>
            Download ZIP
          </button>
          <button className="btn primary" onClick={openPublishModal}>
            Publish to GitHub
          </button>
        </div>
      </header>

      <main className="layout">
        <section className="panel config">
          <h2>1. Language &amp; Framework</h2>
          <div className="card-grid">
            {languages.map((l) => (
              <button
                key={l.id}
                className={`card ${language === l.id ? "active" : ""}`}
                onClick={() => setLanguage(l.id)}
              >
                <strong>{l.name}</strong>
                <span>{l.description}</span>
              </button>
            ))}
          </div>

          <label className="field">
            <span>Framework</span>
            <select value={framework} onChange={(e) => setFramework(e.target.value)}>
              {currentLang?.frameworks.map((fw) => (
                <option key={fw.id} value={fw.id}>
                  {fw.name} — {fw.description}
                </option>
              ))}
            </select>
          </label>

          <h2>2. Project Details</h2>
          <label className="field">
            <span>Project Name</span>
            <input value={projectName} onChange={(e) => setProjectName(e.target.value)} />
          </label>

          {currentLang?.needsModulePath && (
            <label className="field">
              <span>Go Module Path</span>
              <input value={modulePath} onChange={(e) => setModulePath(e.target.value)} />
            </label>
          )}

          <h2>3. Database &amp; Driver / ORM</h2>
          <div className="row">
            <label className="field">
              <span>Database</span>
              <select value={database} onChange={(e) => setDatabase(e.target.value)}>
                <option value="none">None (In-memory)</option>
                <option value="postgres">PostgreSQL</option>
                <option value="mongo">MongoDB</option>
              </select>
            </label>

            {database !== "none" && (
              <label className="field">
                <span>Driver / ORM</span>
                <select value={driver} onChange={(e) => setDriver(e.target.value)}>
                  {validDrivers.map((d) => (
                    <option key={d.id} value={d.id}>
                      {d.name}
                    </option>
                  ))}
                </select>
              </label>
            )}
          </div>

          <h2>4. Features &amp; Stack Options</h2>
          <div className="toggles">
            {features.map((f) => (
              <label key={f.id} className="toggle">
                <input
                  type="checkbox"
                  checked={!!enabledFeatures[f.id]}
                  onChange={() => toggleFeature(f.id)}
                />
                <div>
                  <strong>{f.name}</strong>
                  {f.dependsOn && f.dependsOn.length > 0 && (
                    <small className="dep">Depends on: {f.dependsOn.join(", ")}</small>
                  )}
                  <p>{f.description}</p>
                </div>
              </label>
            ))}

            {currentFramework?.options?.map((opt) => {
              let checked = drfMode;
              if (opt.id === "async") checked = asyncMode;
              if (opt.id === "pydantic") checked = pydanticMode;

              const onChange = () => {
                if (opt.id === "async") setAsyncMode(!asyncMode);
                if (opt.id === "pydantic") setPydanticMode(!pydanticMode);
                if (opt.id === "drf") setDrfMode(!drfMode);
              };
              return (
                <label key={opt.id} className="toggle">
                  <input
                    type="checkbox"
                    checked={checked}
                    onChange={onChange}
                    aria-label={`${opt.name}: ${opt.description}`} />
                  <div>
                    <strong>{opt.name}</strong>
                    <p>{opt.description}</p>
                  </div>
                </label>
              );
            })}
          </div>
        </section>

        <section className="panel preview">
          <div className="preview-header">
            <h2>Live Project Preview ({files.length} files)</h2>
            {previewErr && <span className="error">{previewErr}</span>}
          </div>
          <div className="preview-split">
            <aside className="file-tree">
              {files.map((f) => (
                <button
                  key={f.path}
                  className={`file-item ${f.path === selectedPath ? "active" : ""}`}
                  onClick={() => setSelectedPath(f.path)}
                >
                  {f.path}
                </button>
              ))}
            </aside>
            <pre className="code-view">
              <code>{activeFile?.content ?? "Select a file to preview"}</code>
            </pre>
          </div>
        </section>
      </main>

      {showPublish && (
        <dialog
          className="modal-backdrop"
          open
          aria-modal="true"
          onCancel={(event) => {
            event.preventDefault();
            setShowPublish(false);
          }}
        >
          <div className="modal">
            <h2>Publish to GitHub</h2>
            <label className="field">
              <span>Repository Name</span>
              <input value={repoName} onChange={(e) => setRepoName(e.target.value)} />
            </label>
            <div className="row">
              <label className="field">
                <span>Visibility</span>
                <select
                  value={visibility}
                  onChange={(e) => setVisibility(e.target.value as "private" | "public")}
                >
                  <option value="private">Private</option>
                  <option value="public">Public</option>
                </select>
              </label>
              <label className="field">
                <span>Initial Branch</span>
                <input value={branch} onChange={(e) => setBranch(e.target.value)} />
              </label>
            </div>
            <label className="field">
              <span>Initial Commit Message</span>
              <input value={commitMessage} onChange={(e) => setCommitMessage(e.target.value)} />
            </label>
            <label className="field">
              <span>GitHub Token (optional — uses server gh CLI if blank)</span>
              <input
                type="password"
                placeholder="ghp_..."
                value={githubToken}
                onChange={(e) => setGithubToken(e.target.value)}
              />
            </label>

            {publishResult.error && <p className="error">{publishResult.error}</p>}
            {publishResult.url && (
              <p className="success">
                Published!{" "}
                <a href={publishResult.url} target="_blank" rel="noreferrer">
                  {publishResult.url}
                </a>
              </p>
            )}

            <div className="modal-actions">
              <button className="btn secondary" onClick={() => setShowPublish(false)}>
                Close
              </button>
              <button className="btn primary" disabled={publishing} onClick={handlePublish}>
                {publishing ? "Publishing..." : "Create & Push Repo"}
              </button>
            </div>
          </div>
        </dialog>
      )}
    </div>
  );
}
