import { useState } from "react";
import {
  Button,
  Callout,
  Card,
  Checkbox,
  Elevation,
  FormGroup,
  H3,
  InputGroup,
  Intent,
} from "@blueprintjs/core";
import { api } from "./api.js";

export function Login({ base, csrf, brand }) {
  const [email, setEmail] = useState("");
  const [password, setPassword] = useState("");
  const [remember, setRemember] = useState(false);
  const [error, setError] = useState("");
  const [busy, setBusy] = useState(false);

  async function onSubmit(event) {
    event.preventDefault();
    setError("");
    setBusy(true);
    try {
      const data = await api(base, csrf, "POST", "/login", { email, password, remember });
      location.href = data.redirect || base + "/";
    } catch (err) {
      setError(err.message || "These credentials do not match our records.");
      setBusy(false);
    }
  }

  return (
    <div className="admin-login">
      <Card elevation={Elevation.TWO} className="admin-login-card">
        <H3>{brand}</H3>
        <form onSubmit={onSubmit}>
          <FormGroup label="Email" labelFor="email">
            <InputGroup
              id="email"
              type="email"
              large
              leftIcon="envelope"
              autoFocus
              autoComplete="username"
              value={email}
              onValueChange={setEmail}
              required
            />
          </FormGroup>
          <FormGroup label="Password" labelFor="password">
            <InputGroup
              id="password"
              type="password"
              large
              leftIcon="lock"
              autoComplete="current-password"
              value={password}
              onValueChange={setPassword}
              required
            />
          </FormGroup>
          <Checkbox label="Remember me" checked={remember} onChange={(e) => setRemember(e.target.checked)} />
          {error ? <Callout intent={Intent.DANGER}>{error}</Callout> : null}
          <Button
            type="submit"
            intent={Intent.PRIMARY}
            large
            fill
            text="Sign in"
            loading={busy}
            style={{ marginTop: 12 }}
          />
        </form>
      </Card>
    </div>
  );
}
