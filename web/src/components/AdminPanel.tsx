import { useCallback, useEffect, useState, type ReactElement } from "react";
import { api } from "../api";
import type { AdminProvider, CustomModel, Group, User } from "../types";
import {
  IconCheck,
  IconChevronLeft,
  IconChip,
  IconInfo,
  IconPencil,
  IconPlus,
  IconServer,
  IconSettings,
  IconTrash,
  IconUser,
  IconUsers,
} from "./icons";

type Section = "users" | "groups" | "providers" | "models" | "settings" | "info";

const inputCls =
  "w-full rounded-lg border border-line bg-canvas px-2.5 py-1.5 text-sm outline-none placeholder:text-faint focus:border-faint";
const primaryBtn =
  "rounded-full bg-ink px-3 py-1.5 text-xs font-medium text-canvas transition-opacity hover:opacity-80 disabled:opacity-40";
const ghostBtn = "rounded-full border border-line px-3 py-1.5 text-xs hover:bg-raised";

export function AdminPanel({
  onBack,
  instanceName,
}: {
  onBack: () => void;
  instanceName: string;
}) {
  const [section, setSection] = useState<Section>("users");

  const sections: { id: Section; label: string; Icon: (p: { className?: string }) => ReactElement }[] = [
    { id: "users", label: "Benutzer", Icon: IconUser },
    { id: "groups", label: "Gruppen", Icon: IconUsers },
    { id: "providers", label: "Anbieter & Modelle", Icon: IconServer },
    { id: "models", label: "Eigene Modelle", Icon: IconChip },
    { id: "settings", label: "Einstellungen", Icon: IconSettings },
    { id: "info", label: "Info", Icon: IconInfo },
  ];

  return (
    <div className="flex h-full flex-col bg-canvas">
      <header className="flex items-center gap-2 border-b border-line px-3 py-2.5">
        <button
          onClick={onBack}
          title="Zurück zum Chat"
          className="rounded-lg p-1.5 text-soft transition-colors hover:bg-raised hover:text-ink"
        >
          <IconChevronLeft />
        </button>
        <h1 className="text-sm font-semibold">Admin Panel</h1>
        {instanceName && <span className="truncate text-xs text-faint">— {instanceName}</span>}
      </header>
      <div className="flex min-h-0 flex-1">
        <nav className="w-52 shrink-0 space-y-0.5 border-r border-line bg-sidebar p-2">
          {sections.map(({ id, label, Icon }) => (
            <button
              key={id}
              onClick={() => setSection(id)}
              className={`flex w-full items-center gap-2 rounded-lg px-2 py-2 text-sm transition-colors ${
                section === id ? "bg-raised font-medium" : "text-soft hover:bg-raised hover:text-ink"
              }`}
            >
              <Icon className="h-4 w-4" /> {label}
            </button>
          ))}
        </nav>
        <div className="min-w-0 flex-1 overflow-y-auto">
          <div className="mx-auto w-full max-w-3xl p-6">
            {section === "users" && <UsersSection />}
            {section === "groups" && <GroupsSection />}
            {section === "providers" && <ProvidersSection />}
            {section === "models" && <CustomModelsSection />}
            {section === "settings" && <SettingsSection />}
            {section === "info" && <InfoSection />}
          </div>
        </div>
      </div>
    </div>
  );
}

// ---------------------------------------------------------------- Benutzer

function UsersSection() {
  const [users, setUsers] = useState<User[] | null>(null);
  const [error, setError] = useState<string | null>(null);
  const [adding, setAdding] = useState(false);
  const [editingId, setEditingId] = useState<string | null>(null);

  const load = useCallback(async () => {
    try {
      setUsers(await api.admin.users());
    } catch (e) {
      setError((e as Error).message);
    }
  }, []);
  useEffect(() => {
    load();
  }, [load]);

  const remove = async (u: User) => {
    if (!window.confirm(`„${u.name}“ wirklich löschen?`)) return;
    setError(null);
    try {
      await api.admin.deleteUser(u.id);
      await load();
    } catch (e) {
      setError((e as Error).message);
    }
  };

  return (
    <div>
      <div className="mb-4 flex items-center justify-between gap-3">
        <div>
          <h2 className="text-base font-semibold">Benutzer</h2>
          <p className="text-xs text-soft">Kontos und Rollen für den Zugriff auf aiui.</p>
        </div>
        <button
          onClick={() => {
            setAdding(true);
            setEditingId(null);
          }}
          className={`flex items-center gap-1.5 ${primaryBtn}`}
        >
          <IconPlus className="h-3.5 w-3.5" /> Benutzer hinzufügen
        </button>
      </div>
      {error && (
        <p className="mb-3 rounded-lg border border-line bg-raised px-3 py-2 text-xs text-danger">{error}</p>
      )}
      {adding && (
        <UserForm
          onClose={() => setAdding(false)}
          onSaved={() => {
            setAdding(false);
            load();
          }}
        />
      )}
      <div className="space-y-1">
        {(users ?? []).map((u) =>
          editingId === u.id ? (
            <UserForm
              key={u.id}
              user={u}
              onClose={() => setEditingId(null)}
              onSaved={() => {
                setEditingId(null);
                load();
              }}
            />
          ) : (
            <div
              key={u.id}
              className="group flex items-center gap-3 rounded-xl border border-line bg-surface px-3 py-2.5"
            >
              <span className="flex h-8 w-8 shrink-0 items-center justify-center rounded-full border border-line bg-sidebar text-xs font-semibold">
                {(u.name || "?").slice(0, 1).toUpperCase()}
              </span>
              <div className="min-w-0 flex-1">
                <div className="truncate text-sm font-medium">{u.name}</div>
                <div className="truncate text-xs text-soft">{u.email || "ohne E-Mail"}</div>
              </div>
              <span
                className={`rounded-full px-2 py-0.5 text-[11px] ${
                  u.role === "admin" ? "bg-raised font-medium" : "text-soft"
                }`}
              >
                {u.role === "admin" ? "Admin" : "Benutzer"}
              </span>
              <div className="flex gap-1 opacity-0 transition-opacity group-hover:opacity-100">
                <button
                  title="Bearbeiten"
                  onClick={() => {
                    setEditingId(u.id);
                    setAdding(false);
                  }}
                  className="rounded p-1.5 text-soft hover:bg-raised hover:text-ink"
                >
                  <IconPencil className="h-3.5 w-3.5" />
                </button>
                <button
                  title="Löschen"
                  onClick={() => remove(u)}
                  className="rounded p-1.5 text-soft hover:bg-raised hover:text-danger"
                >
                  <IconTrash className="h-3.5 w-3.5" />
                </button>
              </div>
            </div>
          ),
        )}
        {users?.length === 0 && (
          <p className="py-6 text-center text-xs text-faint">Keine Benutzer — die Instanz läuft offen.</p>
        )}
      </div>
    </div>
  );
}

function UserForm({
  user,
  onClose,
  onSaved,
}: {
  user?: User;
  onClose: () => void;
  onSaved: () => void;
}) {
  const [name, setName] = useState(user?.name ?? "");
  const [email, setEmail] = useState(user?.email ?? "");
  const [password, setPassword] = useState("");
  const [role, setRole] = useState<"admin" | "user">(user?.role ?? "user");
  const [error, setError] = useState<string | null>(null);
  const [busy, setBusy] = useState(false);

  const save = async () => {
    setBusy(true);
    setError(null);
    try {
      if (user) {
        await api.admin.updateUser(user.id, {
          name,
          email,
          role,
          ...(password ? { password } : {}),
        });
      } else {
        await api.admin.createUser({ name, email, password, role });
      }
      onSaved();
    } catch (e) {
      setError((e as Error).message);
    } finally {
      setBusy(false);
    }
  };

  return (
    <div className="mb-3 space-y-2 rounded-xl border border-line bg-surface p-3">
      <div className="grid gap-2 sm:grid-cols-2">
        <input value={name} onChange={(e) => setName(e.target.value)} placeholder="Name" className={inputCls} />
        <input
          value={email}
          onChange={(e) => setEmail(e.target.value)}
          placeholder="E-Mail (optional)"
          className={inputCls}
        />
        <input
          type="password"
          value={password}
          onChange={(e) => setPassword(e.target.value)}
          placeholder={user ? "Neues Passwort (leer = beibehalten)" : "Passwort"}
          className={inputCls}
        />
        <select value={role} onChange={(e) => setRole(e.target.value as "admin" | "user")} className={inputCls}>
          <option value="user">Benutzer</option>
          <option value="admin">Admin</option>
        </select>
      </div>
      {error && <p className="text-xs text-danger">{error}</p>}
      <div className="flex gap-2">
        <button
          onClick={save}
          disabled={busy || !name.trim() || (!user && !password)}
          className={primaryBtn}
        >
          Speichern
        </button>
        <button onClick={onClose} className={ghostBtn}>
          Abbrechen
        </button>
      </div>
    </div>
  );
}

// ---------------------------------------------------------------- Gruppen

function GroupsSection() {
  const [groups, setGroups] = useState<Group[] | null>(null);
  const [error, setError] = useState<string | null>(null);
  const [newName, setNewName] = useState("");
  const [adding, setAdding] = useState(false);
  const [openId, setOpenId] = useState<string | null>(null);

  const load = useCallback(async () => {
    try {
      setGroups(await api.admin.groups());
    } catch (e) {
      setError((e as Error).message);
    }
  }, []);
  useEffect(() => {
    load();
  }, [load]);

  const create = async () => {
    if (!newName.trim()) return;
    setError(null);
    try {
      await api.admin.createGroup(newName.trim());
      setNewName("");
      setAdding(false);
      await load();
    } catch (e) {
      setError((e as Error).message);
    }
  };

  const remove = async (g: Group) => {
    if (!window.confirm(`Gruppe „${g.name}" mit allen Mitgliedschaften löschen?`)) return;
    setError(null);
    try {
      await api.admin.deleteGroup(g.id);
      if (openId === g.id) setOpenId(null);
      await load();
    } catch (e) {
      setError((e as Error).message);
    }
  };

  return (
    <div>
      <div className="mb-4 flex items-center justify-between gap-3">
        <div>
          <h2 className="text-base font-semibold">Gruppen</h2>
          <p className="text-xs text-soft">
            Mitglieder und freigeschaltete Modelle pro Gruppe (wie bei Open WebUI).
          </p>
        </div>
        <button
          onClick={() => setAdding((v) => !v)}
          className={`flex items-center gap-1.5 ${primaryBtn}`}
        >
          <IconPlus className="h-3.5 w-3.5" /> Neue Gruppe
        </button>
      </div>
      {error && (
        <p className="mb-3 rounded-lg border border-line bg-raised px-3 py-2 text-xs text-danger">{error}</p>
      )}
      {adding && (
        <div className="mb-3 flex gap-2">
          <input
            autoFocus
            value={newName}
            onChange={(e) => setNewName(e.target.value)}
            onKeyDown={(e) => {
              if (e.key === "Enter") create();
            }}
            placeholder="Name der Gruppe"
            className={inputCls}
          />
          <button onClick={create} disabled={!newName.trim()} className={primaryBtn}>
            Anlegen
          </button>
        </div>
      )}
      <div className="space-y-2">
        {(groups ?? []).map((g) => (
          <GroupCard
            key={g.id}
            group={g}
            open={openId === g.id}
            onToggle={() => setOpenId(openId === g.id ? null : g.id)}
            onDelete={() => remove(g)}
            onChanged={load}
            onError={setError}
          />
        ))}
        {(groups ?? []).length === 0 && (
          <p className="py-6 text-center text-xs text-faint">
            Noch keine Gruppen — Nutzer ohne Gruppe haben Zugriff auf alle Modelle.
          </p>
        )}
      </div>
    </div>
  );
}

function GroupCard({
  group,
  open,
  onToggle,
  onDelete,
  onChanged,
  onError,
}: {
  group: Group;
  open: boolean;
  onToggle: () => void;
  onDelete: () => void;
  onChanged: () => void;
  onError: (msg: string) => void;
}) {
  const [users, setUsers] = useState<User[]>([]);
  const [members, setMembers] = useState<string[] | null>(null);
  const [models, setModels] = useState("");
  const [busy, setBusy] = useState(false);
  const [saved, setSaved] = useState(false);

  useEffect(() => {
    if (!open) return;
    (async () => {
      try {
        const [us, detail] = await Promise.all([api.admin.users(), api.admin.group(group.id)]);
        setUsers(us);
        setMembers(detail.members ?? []);
        setModels((detail.models ?? []).join("\n"));
      } catch (e) {
        onError((e as Error).message);
      }
    })();
  }, [open, group.id, onError]);

  const save = async () => {
    if (members === null) return;
    setBusy(true);
    onError("");
    try {
      await api.admin.updateGroup(group.id, {
        members,
        models: models
          .split("\n")
          .map((s) => s.trim())
          .filter(Boolean),
      });
      setSaved(true);
      setTimeout(() => setSaved(false), 2000);
      onChanged();
    } catch (e) {
      onError((e as Error).message);
    } finally {
      setBusy(false);
    }
  };

  return (
    <div className="rounded-xl border border-line bg-surface p-3">
      <div className="flex items-center gap-2">
        <span className="flex h-8 w-8 shrink-0 items-center justify-center rounded-full border border-line bg-sidebar">
          <IconUsers className="h-4 w-4 text-soft" />
        </span>
        <button onClick={onToggle} className="min-w-0 flex-1 text-left">
          <div className="truncate text-sm font-medium">{group.name}</div>
          <div className="text-xs text-soft">
            {group.memberCount} {group.memberCount === 1 ? "Mitglied" : "Mitglieder"}
            {group.modelCount > 0
              ? ` · ${group.modelCount} ${group.modelCount === 1 ? "Modell" : "Modelle"} freigeschaltet`
              : " · alle Modelle"}
          </div>
        </button>
        <button
          title="Gruppe löschen"
          onClick={onDelete}
          className="rounded p-1.5 text-soft hover:bg-raised hover:text-danger"
        >
          <IconTrash className="h-3.5 w-3.5" />
        </button>
      </div>
      {open && members !== null && (
        <div className="mt-3 space-y-3 border-t border-line pl-0 pt-3">
          <div>
            <div className="mb-1 text-xs font-medium text-soft">Mitglieder</div>
            {users.length === 0 && <p className="text-xs text-faint">Keine Benutzer vorhanden.</p>}
            <div className="grid gap-1 sm:grid-cols-2">
              {users.map((u) => (
                <label key={u.id} className="flex items-center gap-2 text-xs text-soft">
                  <input
                    type="checkbox"
                    checked={members.includes(u.id)}
                    onChange={(e) =>
                      setMembers(
                        e.target.checked
                          ? [...members, u.id]
                          : members.filter((x) => x !== u.id),
                      )
                    }
                  />
                  <span className="truncate">{u.name}</span>
                  {u.role === "admin" && (
                    <span className="rounded-full bg-raised px-1.5 text-[10px]">Admin</span>
                  )}
                </label>
              ))}
            </div>
          </div>
          <div>
            <div className="mb-1 text-xs font-medium text-soft">Freigeschaltete Modelle</div>
            <textarea
              value={models}
              onChange={(e) => setModels(e.target.value)}
              rows={3}
              placeholder={"z. B. qwen3*\nleer = alle Modelle erlaubt"}
              className={inputCls}
            />
            <p className="mt-1 text-xs text-faint">
              Ein Modell pro Zeile; Platzhalter mit * am Ende erlaubt (z. B. <code>qwen*</code>).
              Leer lassen = alle Modelle.
            </p>
          </div>
          <div className="flex items-center gap-2">
            <button onClick={save} disabled={busy} className={primaryBtn}>
              Speichern
            </button>
            {saved && (
              <span className="flex items-center gap-1 text-xs text-ink">
                <IconCheck className="h-3.5 w-3.5" /> Gespeichert
              </span>
            )}
          </div>
        </div>
      )}
    </div>
  );
}

// --------------------------------------------------- Anbieter & Modelle

function ProvidersSection() {
  const [providers, setProviders] = useState<AdminProvider[] | null>(null);
  const [error, setError] = useState<string | null>(null);
  const [adding, setAdding] = useState(false);
  const [editingId, setEditingId] = useState<string | null>(null);
  const [tests, setTests] = useState<Record<string, { models: string[]; error: string }>>({});

  const load = useCallback(async () => {
    try {
      setProviders(await api.admin.providers());
    } catch (e) {
      setError((e as Error).message);
    }
  }, []);
  useEffect(() => {
    load();
  }, [load]);

  const remove = async (p: AdminProvider) => {
    if (!window.confirm(`Anbieter „${p.name}“ wirklich löschen?`)) return;
    setError(null);
    try {
      await api.admin.deleteProvider(p.id);
      await load();
    } catch (e) {
      setError((e as Error).message);
    }
  };

  const test = async (p: AdminProvider) => {
    try {
      const res = await api.admin.testProvider(p.id);
      setTests((prev) => ({ ...prev, [p.id]: res }));
    } catch (e) {
      setTests((prev) => ({ ...prev, [p.id]: { models: [], error: (e as Error).message } }));
    }
  };

  return (
    <div>
      <div className="mb-4 flex items-center justify-between gap-3">
        <div>
          <h2 className="text-base font-semibold">Anbieter & Modelle</h2>
          <p className="text-xs text-soft">OpenAI-kompatible-APIs (z. B. Ollama, LM Studio, OpenRouter).</p>
        </div>
        <button
          onClick={() => {
            setAdding(true);
            setEditingId(null);
          }}
          className={`flex items-center gap-1.5 ${primaryBtn}`}
        >
          <IconPlus className="h-3.5 w-3.5" /> Anbieter hinzufügen
        </button>
      </div>
      {error && (
        <p className="mb-3 rounded-lg border border-line bg-raised px-3 py-2 text-xs text-danger">{error}</p>
      )}
      {adding && (
        <ProviderForm
          onClose={() => setAdding(false)}
          onSaved={() => {
            setAdding(false);
            load();
          }}
        />
      )}
      <div className="space-y-2">
        {(providers ?? []).map((p) =>
          editingId === p.id ? (
            <ProviderForm
              key={p.id}
              provider={p}
              onClose={() => setEditingId(null)}
              onSaved={() => {
                setEditingId(null);
                load();
              }}
            />
          ) : (
            <div key={p.id} className="rounded-xl border border-line bg-surface p-3">
              <div className="flex items-center gap-3">
                <span className="flex h-8 w-8 shrink-0 items-center justify-center rounded-full border border-line bg-sidebar">
                  <IconServer className="h-4 w-4 text-soft" />
                </span>
                <div className="min-w-0 flex-1">
                  <div className="truncate text-sm font-medium">{p.name}</div>
                  <div className="truncate text-xs text-soft">{p.baseUrl}</div>
                </div>
                <div className="flex items-center gap-1">
                  <button onClick={() => test(p)} className={ghostBtn}>
                    Testen
                  </button>
                  <button
                    title="Bearbeiten"
                    onClick={() => {
                      setEditingId(p.id);
                      setAdding(false);
                    }}
                    className="rounded p-1.5 text-soft hover:bg-raised hover:text-ink"
                  >
                    <IconPencil className="h-3.5 w-3.5" />
                  </button>
                  <button
                    title="Löschen"
                    onClick={() => remove(p)}
                    className="rounded p-1.5 text-soft hover:bg-raised hover:text-danger"
                  >
                    <IconTrash className="h-3.5 w-3.5" />
                  </button>
                </div>
              </div>
              <div className="mt-2 flex flex-wrap items-center gap-x-3 gap-y-1 pl-11 text-xs text-soft">
                <span>API-Key: {p.apiKey ? "gesetzt" : "ohne"}</span>
                {tests[p.id] &&
                  (tests[p.id].error ? (
                    <span className="text-danger">{tests[p.id].error}</span>
                  ) : (
                    <span className="flex items-center gap-1 text-ink">
                      <IconCheck className="h-3 w-3" /> {tests[p.id].models.length}{" "}
                      {tests[p.id].models.length === 1 ? "Modell" : "Modelle"}:{" "}
                      <span className="truncate text-soft">
                        {tests[p.id].models.slice(0, 5).join(", ")}
                        {tests[p.id].models.length > 5 ? " …" : ""}
                      </span>
                    </span>
                  ))}
              </div>
            </div>
          ),
        )}
        {providers?.length === 0 && (
          <p className="py-6 text-center text-xs text-faint">
            Noch keine Anbieter — über „Anbieter hinzufügen“ verbinden.
          </p>
        )}
      </div>
    </div>
  );
}

function ProviderForm({
  provider,
  onClose,
  onSaved,
}: {
  provider?: AdminProvider;
  onClose: () => void;
  onSaved: () => void;
}) {
  const [name, setName] = useState(provider?.name ?? "");
  const [baseUrl, setBaseUrl] = useState(provider?.baseUrl ?? "");
  const [apiKey, setApiKey] = useState("");
  const [error, setError] = useState<string | null>(null);
  const [busy, setBusy] = useState(false);

  const save = async () => {
    setBusy(true);
    setError(null);
    try {
      if (provider) {
        await api.admin.updateProvider(provider.id, {
          name,
          baseUrl,
          ...(apiKey ? { apiKey } : {}),
        });
      } else {
        await api.admin.createProvider({ name, baseUrl, apiKey });
      }
      onSaved();
    } catch (e) {
      setError((e as Error).message);
    } finally {
      setBusy(false);
    }
  };

  return (
    <div className="mb-3 space-y-2 rounded-xl border border-line bg-surface p-3">
      <div className="grid gap-2 sm:grid-cols-2">
        <input value={name} onChange={(e) => setName(e.target.value)} placeholder="Name" className={inputCls} />
        <input
          value={baseUrl}
          onChange={(e) => setBaseUrl(e.target.value)}
          placeholder="Basis-URL (z. B. http://127.0.0.1:11434/v1)"
          className={inputCls}
        />
      </div>
      <input
        type="password"
        value={apiKey}
        onChange={(e) => setApiKey(e.target.value)}
        placeholder={provider?.apiKey ? "Neuer API-Key (leer = beibehalten)" : "API-Key (optional)"}
        className={inputCls}
      />
      {error && <p className="text-xs text-danger">{error}</p>}
      <div className="flex gap-2">
        <button
          onClick={save}
          disabled={busy || !name.trim() || !baseUrl.trim() || (!provider && !apiKey)}
          className={primaryBtn}
        >
          Speichern
        </button>
        <button onClick={onClose} className={ghostBtn}>
          Abbrechen
        </button>
      </div>
    </div>
  );
}

// -------------------------------------------------------- Eigene Modelle

function CustomModelsSection() {
  const [models, setModels] = useState<CustomModel[] | null>(null);
  const [providers, setProviders] = useState<AdminProvider[]>([]);
  const [error, setError] = useState<string | null>(null);
  const [adding, setAdding] = useState(false);
  const [editingId, setEditingId] = useState<string | null>(null);

  const load = useCallback(async () => {
    try {
      const [m, p] = await Promise.all([api.admin.models(), api.admin.providers()]);
      setModels(m);
      setProviders(p);
    } catch (e) {
      setError((e as Error).message);
    }
  }, []);
  useEffect(() => {
    load();
  }, [load]);

  const remove = async (m: CustomModel) => {
    if (!window.confirm(`„${m.name}“ wirklich löschen?`)) return;
    setError(null);
    try {
      await api.admin.deleteModel(m.id);
      await load();
    } catch (e) {
      setError((e as Error).message);
    }
  };

  return (
    <div>
      <div className="mb-4 flex items-center justify-between gap-3">
        <div>
          <h2 className="text-base font-semibold">Eigene Modelle</h2>
          <p className="text-xs text-soft">
            Zusätzliche oder umbenannte Modelleinträge (wie bei Open WebUI) — sie erscheinen in der
            Modellauswahl des jeweiligen Anbieters.
          </p>
        </div>
        <button
          onClick={() => {
            setAdding(true);
            setEditingId(null);
          }}
          className={`flex items-center gap-1.5 ${primaryBtn}`}
        >
          <IconPlus className="h-3.5 w-3.5" /> Modell hinzufügen
        </button>
      </div>
      {error && (
        <p className="mb-3 rounded-lg border border-line bg-raised px-3 py-2 text-xs text-danger">{error}</p>
      )}
      {adding && (
        <CustomModelForm
          providers={providers}
          onClose={() => setAdding(false)}
          onSaved={() => {
            setAdding(false);
            load();
          }}
        />
      )}
      <div className="space-y-1">
        {(models ?? []).map((m) =>
          editingId === m.id ? (
            <CustomModelForm
              key={m.id}
              model={m}
              providers={providers}
              onClose={() => setEditingId(null)}
              onSaved={() => {
                setEditingId(null);
                load();
              }}
            />
          ) : (
            <div
              key={m.id}
              className="group flex items-center gap-3 rounded-xl border border-line bg-surface px-3 py-2.5"
            >
              <span className="flex h-8 w-8 shrink-0 items-center justify-center rounded-full border border-line bg-sidebar">
                <IconChip className="h-4 w-4 text-soft" />
              </span>
              <div className="min-w-0 flex-1">
                <div className="truncate text-sm font-medium">{m.name}</div>
                <div className="truncate text-xs text-soft">
                  <span className="font-mono">{m.modelId}</span> · {m.providerName || "Anbieter fehlt"}
                </div>
              </div>
              <div className="flex gap-1 opacity-0 transition-opacity group-hover:opacity-100">
                <button
                  title="Bearbeiten"
                  onClick={() => {
                    setEditingId(m.id);
                    setAdding(false);
                  }}
                  className="rounded p-1.5 text-soft hover:bg-raised hover:text-ink"
                >
                  <IconPencil className="h-3.5 w-3.5" />
                </button>
                <button
                  title="Löschen"
                  onClick={() => remove(m)}
                  className="rounded p-1.5 text-soft hover:bg-raised hover:text-danger"
                >
                  <IconTrash className="h-3.5 w-3.5" />
                </button>
              </div>
            </div>
          ),
        )}
        {models?.length === 0 && (
          <p className="py-6 text-center text-xs text-faint">
            Keine eigenen Modelle — über „Modell hinzufügen“ eigene oder umbenannte Einträge pflegen.
          </p>
        )}
      </div>
    </div>
  );
}

function CustomModelForm({
  model,
  providers,
  onClose,
  onSaved,
}: {
  model?: CustomModel;
  providers: AdminProvider[];
  onClose: () => void;
  onSaved: () => void;
}) {
  const [providerId, setProviderId] = useState(model?.providerId ?? providers[0]?.id ?? "");
  const [modelId, setModelId] = useState(model?.modelId ?? "");
  const [name, setName] = useState(model?.name ?? "");
  const [error, setError] = useState<string | null>(null);
  const [busy, setBusy] = useState(false);

  const save = async () => {
    setBusy(true);
    setError(null);
    try {
      if (model) {
        await api.admin.updateModel(model.id, { providerId, modelId: modelId.trim(), name });
      } else {
        await api.admin.createModel({ providerId, modelId: modelId.trim(), name });
      }
      onSaved();
    } catch (e) {
      setError((e as Error).message);
    } finally {
      setBusy(false);
    }
  };

  if (providers.length === 0) {
    return <p className="text-xs text-faint">Bitte zuerst einen Anbieter anlegen.</p>;
  }

  return (
    <div className="mb-3 space-y-2 rounded-xl border border-line bg-surface p-3">
      <div className="grid gap-2 sm:grid-cols-2">
        <select value={providerId} onChange={(e) => setProviderId(e.target.value)} className={inputCls}>
          {providers.map((p) => (
            <option key={p.id} value={p.id}>
              {p.name}
            </option>
          ))}
        </select>
        <input
          value={modelId}
          onChange={(e) => setModelId(e.target.value)}
          placeholder="Modell-ID (z. B. qwen3:32b)"
          className={inputCls}
        />
      </div>
      <input
        value={name}
        onChange={(e) => setName(e.target.value)}
        placeholder="Anzeigename (leer = Modell-ID)"
        className={inputCls}
      />
      {error && <p className="text-xs text-danger">{error}</p>}
      <div className="flex gap-2">
        <button onClick={save} disabled={busy || !providerId || !modelId.trim()} className={primaryBtn}>
          Speichern
        </button>
        <button onClick={onClose} className={ghostBtn}>
          Abbrechen
        </button>
      </div>
    </div>
  );
}

// --------------------------------------------------------- Einstellungen

function SettingsSection() {
  const [name, setName] = useState("");
  const [defaultTheme, setDefaultTheme] = useState("");
  const [signupEnabled, setSignupEnabled] = useState("true");
  const [embeddingModel, setEmbeddingModel] = useState("");
  const [webSearchUrl, setWebSearchUrl] = useState("");
  const [ttsModel, setTtsModel] = useState("");
  const [sttModel, setSttModel] = useState("");
  const [loaded, setLoaded] = useState(false);
  const [error, setError] = useState<string | null>(null);
  const [saved, setSaved] = useState(false);
  const [busy, setBusy] = useState(false);

  useEffect(() => {
    (async () => {
      try {
        const s = await api.admin.settings();
        setName(s.name ?? "");
        // Server verlangt light/dark — leeren Alt-Wert auf den Default dunkel normalisieren.
        setDefaultTheme(s.defaultTheme === "light" ? "light" : "dark");
        setSignupEnabled(s.signupEnabled ?? "true");
        setEmbeddingModel(s.embeddingModel ?? "");
        setWebSearchUrl(s.webSearchUrl ?? "");
        setTtsModel(s.ttsModel ?? "");
        setSttModel(s.sttModel ?? "");
      } catch (e) {
        setError((e as Error).message);
      } finally {
        setLoaded(true);
      }
    })();
  }, []);

  const save = async () => {
    setBusy(true);
    setError(null);
    setSaved(false);
    try {
      await api.admin.putSettings({
        name,
        defaultTheme,
        signupEnabled,
        embeddingModel,
        webSearchUrl,
        ttsModel,
        sttModel,
      });
      setSaved(true);
      setTimeout(() => setSaved(false), 2000);
    } catch (e) {
      setError((e as Error).message);
    } finally {
      setBusy(false);
    }
  };

  if (!loaded) return <p className="text-xs text-faint">Lade Einstellungen …</p>;

  return (
    <div>
      <h2 className="text-base font-semibold">Einstellungen</h2>
      <p className="mb-4 text-xs text-soft">Instanzweite Grundeinstellungen.</p>
      <div className="space-y-3 rounded-xl border border-line bg-surface p-4">
        <div>
          <label className="mb-1 block text-xs font-medium text-soft">Name der Instanz</label>
          <input
            value={name}
            onChange={(e) => setName(e.target.value)}
            placeholder="aiui"
            className={inputCls}
          />
        </div>
        <div>
          <label className="mb-1 block text-xs font-medium text-soft">Standard-Theme</label>
          <select
            value={defaultTheme}
            onChange={(e) => setDefaultTheme(e.target.value)}
            className={inputCls}
          >
            <option value="dark">Dunkel</option>
            <option value="light">Hell</option>
          </select>
        </div>
        <div>
          <label className="mb-1 block text-xs font-medium text-soft">Selbst-Registrierung</label>
          <select
            value={signupEnabled}
            onChange={(e) => setSignupEnabled(e.target.value)}
            className={inputCls}
          >
            <option value="true">Erlaubt</option>
            <option value="false">Deaktiviert</option>
          </select>
          <p className="mt-1 text-xs text-faint">
            Neue Konten können sich über die Anmeldeseite registrieren (Rolle: Benutzer).
          </p>
        </div>
        <div>
          <label className="mb-1 block text-xs font-medium text-soft">Embedding-Modell</label>
          <input
            value={embeddingModel}
            onChange={(e) => setEmbeddingModel(e.target.value)}
            placeholder="z. B. text-embedding-3-small"
            className={inputCls}
          />
          <p className="mt-1 text-xs text-faint">
            Wird für Wissensbasen (RAG) zum Einbetten von Texten und Fragen genutzt. Leer = Wissens-
            basen-Uploads sind deaktiviert.
          </p>
        </div>
        <div>
          <label className="mb-1 block text-xs font-medium text-soft">Websuche (SearxNG-URL)</label>
          <input
            value={webSearchUrl}
            onChange={(e) => setWebSearchUrl(e.target.value)}
            placeholder="z. B. http://searxng:8080"
            className={inputCls}
          />
          <p className="mt-1 text-xs text-faint">
            Basis-URL einer selbst gehosteten SearxNG-Instanz. Chats können die Websuche dann pro
            Chat aktivieren. Leer = deaktiviert.
          </p>
        </div>
        <div>
          <label className="mb-1 block text-xs font-medium text-soft">Sprachmodell (Read-Aloud)</label>
          <input
            value={ttsModel}
            onChange={(e) => setTtsModel(e.target.value)}
            placeholder="z. B. tts-1"
            className={inputCls}
          />
          <p className="mt-1 text-xs text-faint">
            Modell für die Vorlese-Schaltfläche an Assistenten-Antworten (Provider-Endpunkt
            /v1/audio/speech). Leer = Vorlesen ist deaktiviert.
          </p>
        </div>
        <div>
          <label className="mb-1 block text-xs font-medium text-soft">Transkriptionsmodell (Diktat)</label>
          <input
            value={sttModel}
            onChange={(e) => setSttModel(e.target.value)}
            placeholder="z. B. whisper-1"
            className={inputCls}
          />
          <p className="mt-1 text-xs text-faint">
            Modell für das Diktat im Eingabefeld (Provider-Endpunkt /v1/audio/transcriptions).
            Leer = Diktat ist deaktiviert.
          </p>
        </div>
        {error && <p className="text-xs text-danger">{error}</p>}
        <div className="flex items-center gap-2">
          <button onClick={save} disabled={busy} className={primaryBtn}>
            Speichern
          </button>
          {saved && (
            <span className="flex items-center gap-1 text-xs text-ink">
              <IconCheck className="h-3.5 w-3.5" /> Gespeichert
            </span>
          )}
        </div>
      </div>
    </div>
  );
}

// ------------------------------------------------------------------- Info

function InfoSection() {
  const [health, setHealth] = useState<boolean | null>(null);

  useEffect(() => {
    api
      .health()
      .then(() => setHealth(true))
      .catch(() => setHealth(false));
  }, []);

  const rows: { label: string; value: string }[] = [
    { label: "Version", value: "0.1.0" },
    { label: "Server", value: health === null ? "…" : health ? "erreichbar" : "nicht erreichbar" },
    { label: "Schnittstelle", value: "OpenAI-kompatibel (/v1/chat/completions)" },
    { label: "Daten", value: "SQLite unter AIUI_DATA_DIR" },
  ];

  return (
    <div>
      <h2 className="text-base font-semibold">Info</h2>
      <p className="mb-4 text-xs text-soft">Über aiui — die schlanke Selbst-gehostete Chat-UI.</p>
      <div className="divide-y divide-line rounded-xl border border-line bg-surface">
        {rows.map((r) => (
          <div key={r.label} className="flex items-center justify-between gap-4 px-4 py-2.5">
            <span className="text-xs text-soft">{r.label}</span>
            <span className="text-sm">{r.value}</span>
          </div>
        ))}
      </div>
      <p className="mt-4 text-xs text-faint">
        aiui folgt dem Design von Open Web UI, ohne deren Funktions-Erweiterungen — schnell, schlank,
        ein Binary, eine Datei.
      </p>
    </div>
  );
}