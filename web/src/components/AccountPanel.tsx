import { useEffect, useState } from "react";
import { api } from "../api";
import type { User } from "../types";
import { IconChevronLeft, IconUser } from "./icons";

const inputCls =
  "w-full rounded-lg border border-line bg-canvas px-2.5 py-1.5 text-sm outline-none placeholder:text-faint focus:border-faint";
const primaryBtn =
  "rounded-full bg-ink px-3 py-1.5 text-xs font-medium text-canvas transition-opacity hover:opacity-80 disabled:opacity-40";

// Konto-Seite (Self-Service): eigenes Name/E-Mail und Passwort ändern,
// analog zur Account-Seite von Open WebUI.
export function AccountPanel({ onBack, onSaved }: { onBack: () => void; onSaved: (name: string) => void }) {
  const [me, setMe] = useState<User | null>(null);
  const [name, setName] = useState("");
  const [email, setEmail] = useState("");
  const [current, setCurrent] = useState("");
  const [next, setNext] = useState("");
  const [confirm, setConfirm] = useState("");
  const [error, setError] = useState<string | null>(null);
  const [info, setInfo] = useState<string | null>(null);
  const [busy, setBusy] = useState(false);

  useEffect(() => {
    api.account.get().then((u) => {
      setMe(u);
      setName(u.name);
      setEmail(u.email);
    });
  }, []);

  const saveProfile = async () => {
    setBusy(true);
    setError(null);
    setInfo(null);
    try {
      const u = await api.account.update({ name, email });
      setMe(u);
      onSaved(u.name);
      setInfo("Profil gespeichert.");
    } catch (e) {
      setError((e as Error).message);
    } finally {
      setBusy(false);
    }
  };

  const savePassword = async () => {
    if (next !== confirm) {
      setError("Die neuen Passwörter stimmen nicht überein.");
      return;
    }
    setBusy(true);
    setError(null);
    setInfo(null);
    try {
      await api.account.update({ currentPassword: current, newPassword: next });
      setCurrent("");
      setNext("");
      setConfirm("");
      setInfo("Passwort geändert.");
    } catch (e) {
      setError((e as Error).message);
    } finally {
      setBusy(false);
    }
  };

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
        <h1 className="text-sm font-semibold">Konto</h1>
      </header>
      <div className="min-h-0 flex-1 overflow-y-auto">
        <div className="mx-auto w-full max-w-3xl space-y-4 p-6">
          <div className="flex items-center gap-3">
            <span className="flex h-10 w-10 items-center justify-center rounded-full border border-line bg-sidebar">
              <IconUser className="h-5 w-5 text-soft" />
            </span>
            <div>
              <div className="text-sm font-medium">{me?.name || "…"}</div>
              <div className="text-xs text-soft">
                {me?.role === "admin" ? "Administrator" : "Benutzer"}
              </div>
            </div>
          </div>

          {error && (
            <p className="rounded-lg border border-line bg-raised px-3 py-2 text-xs text-danger">{error}</p>
          )}
          {info && (
            <p className="rounded-lg border border-line bg-raised px-3 py-2 text-xs text-soft">{info}</p>
          )}

          <section className="space-y-2 rounded-xl border border-line bg-surface p-4">
            <h2 className="text-sm font-medium">Profil</h2>
            <label className="block text-xs text-soft">
              Name
              <input value={name} onChange={(e) => setName(e.target.value)} className={`mt-1 ${inputCls}`} />
            </label>
            <label className="block text-xs text-soft">
              E-Mail
              <input value={email} onChange={(e) => setEmail(e.target.value)} className={`mt-1 ${inputCls}`} />
            </label>
            <button onClick={saveProfile} disabled={busy || !name.trim()} className={primaryBtn}>
              Profil speichern
            </button>
          </section>

          <section className="space-y-2 rounded-xl border border-line bg-surface p-4">
            <h2 className="text-sm font-medium">Passwort ändern</h2>
            <label className="block text-xs text-soft">
              Aktuelles Passwort
              <input
                type="password"
                value={current}
                onChange={(e) => setCurrent(e.target.value)}
                autoComplete="current-password"
                className={`mt-1 ${inputCls}`}
              />
            </label>
            <div className="grid gap-2 sm:grid-cols-2">
              <label className="block text-xs text-soft">
                Neues Passwort
                <input
                  type="password"
                  value={next}
                  onChange={(e) => setNext(e.target.value)}
                  autoComplete="new-password"
                  className={`mt-1 ${inputCls}`}
                />
              </label>
              <label className="block text-xs text-soft">
                Neues Passwort bestätigen
                <input
                  type="password"
                  value={confirm}
                  onChange={(e) => setConfirm(e.target.value)}
                  autoComplete="new-password"
                  className={`mt-1 ${inputCls}`}
                />
              </label>
            </div>
            <button
              onClick={savePassword}
              disabled={busy || !current || !next || !confirm}
              className={primaryBtn}
            >
              Passwort ändern
            </button>
          </section>
        </div>
      </div>
    </div>
  );
}