import { useState } from "react";
import { api } from "../api";
import { IconBolt } from "./icons";

export function Login({ onSuccess, signup }: { onSuccess: () => void; signup: boolean }) {
  const [username, setUsername] = useState("");
  const [password, setPassword] = useState("");
  const [error, setError] = useState<string | null>(null);
  const [busy, setBusy] = useState(false);
  const [registering, setRegistering] = useState(false);
  const [regName, setRegName] = useState("");
  const [regEmail, setRegEmail] = useState("");
  const [regPassword, setRegPassword] = useState("");
  const [regConfirm, setRegConfirm] = useState("");

  const submit = async (e: React.FormEvent) => {
    e.preventDefault();
    setBusy(true);
    setError(null);
    try {
      await api.login(username.trim(), password);
      onSuccess();
    } catch (err) {
      setError((err as Error).message);
    } finally {
      setBusy(false);
    }
  };

  const submitRegister = async (e: React.FormEvent) => {
    e.preventDefault();
    if (regPassword !== regConfirm) {
      setError("Die Passwörter stimmen nicht überein.");
      return;
    }
    setBusy(true);
    setError(null);
    try {
      await api.register(regName.trim(), regEmail.trim(), regPassword);
      onSuccess();
    } catch (err) {
      setError((err as Error).message);
    } finally {
      setBusy(false);
    }
  };

  return (
    <div className="flex h-full items-center justify-center bg-canvas">
      <form
        onSubmit={registering ? submitRegister : submit}
        className="w-80 space-y-4 rounded-2xl border border-line bg-surface p-6 shadow-sm"
      >
        <div className="flex flex-col items-center gap-2 text-center">
          <div className="flex h-12 w-12 items-center justify-center rounded-full border border-line bg-sidebar">
            <IconBolt className="h-5 w-5" />
          </div>
          <h1 className="text-lg font-semibold">aiui</h1>
          <p className="text-sm text-soft">
            {registering ? "Konto registrieren." : "Melden Sie sich an, um fortzufahren."}
          </p>
        </div>
        {registering ? (
          <>
            <input
              autoFocus
              value={regName}
              onChange={(e) => setRegName(e.target.value)}
              placeholder="Name"
              autoComplete="name"
              className="w-full rounded-xl border border-line bg-canvas px-3 py-2 text-sm outline-none placeholder:text-faint focus:border-faint"
            />
            <input
              type="email"
              value={regEmail}
              onChange={(e) => setRegEmail(e.target.value)}
              placeholder="E-Mail"
              autoComplete="email"
              className="w-full rounded-xl border border-line bg-canvas px-3 py-2 text-sm outline-none placeholder:text-faint focus:border-faint"
            />
            <input
              type="password"
              value={regPassword}
              onChange={(e) => setRegPassword(e.target.value)}
              placeholder="Passwort (min. 6 Zeichen)"
              autoComplete="new-password"
              className="w-full rounded-xl border border-line bg-canvas px-3 py-2 text-sm outline-none placeholder:text-faint focus:border-faint"
            />
            <input
              type="password"
              value={regConfirm}
              onChange={(e) => setRegConfirm(e.target.value)}
              placeholder="Passwort bestätigen"
              autoComplete="new-password"
              className="w-full rounded-xl border border-line bg-canvas px-3 py-2 text-sm outline-none placeholder:text-faint focus:border-faint"
            />
          </>
        ) : (
          <>
            <input
              autoFocus
              value={username}
              onChange={(e) => setUsername(e.target.value)}
              placeholder="Benutzername oder E-Mail"
              autoComplete="username"
              className="w-full rounded-xl border border-line bg-canvas px-3 py-2 text-sm outline-none placeholder:text-faint focus:border-faint"
            />
            <input
              type="password"
              value={password}
              onChange={(e) => setPassword(e.target.value)}
              placeholder="Passwort"
              autoComplete="current-password"
              className="w-full rounded-xl border border-line bg-canvas px-3 py-2 text-sm outline-none placeholder:text-faint focus:border-faint"
            />
          </>
        )}
        {error && <p className="text-sm text-danger">{error}</p>}
        <button
          type="submit"
          disabled={
            busy ||
            (registering
              ? !regName.trim() || !regEmail.trim() || !regPassword || !regConfirm
              : !username.trim() || !password)
          }
          className="w-full rounded-full bg-ink px-3 py-2 text-sm font-medium text-canvas transition-opacity hover:opacity-80 disabled:opacity-50"
        >
          {registering ? "Registrieren" : "Anmelden"}
        </button>
        {signup && (
          <button
            type="button"
            onClick={() => {
              setRegistering((v) => !v);
              setError(null);
            }}
            className="w-full text-center text-xs text-soft underline-offset-2 hover:text-ink hover:underline"
          >
            {registering ? "Zurück zur Anmeldung" : "Konto registrieren"}
          </button>
        )}
      </form>
    </div>
  );
}