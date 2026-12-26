import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { type FormEvent, useEffect, useState } from "react";
import { Alert, Button, Form } from "react-bootstrap";
import { useIntl } from "react-intl";
import { useNavigate } from "react-router-dom";
import { RequiredMark } from "src/components/Shared/RequiredMark";
import { ApiError, apiFetch, apiJSON, getSession, setCsrfToken } from "src/core/api";
import { useErrorMessage } from "src/core/i18n";

type LoginResult = { authenticated: true; username: string; csrf_token: string };

export function LoginPage() {
  const intl = useIntl();
  const errorMessage = useErrorMessage();
  const navigate = useNavigate();
  const queryClient = useQueryClient();
  const session = useQuery({ queryKey: ["session"], queryFn: getSession });
  const setupStatus = useQuery({
    queryKey: ["setup-status"],
    queryFn: () => apiFetch<{ configured: boolean }>("/api/v1/setup/status"),
  });
  const [username, setUsername] = useState("");
  const [password, setPassword] = useState("");

  useEffect(() => {
    if (session.data?.authenticated) navigate("/", { replace: true });
  }, [navigate, session.data]);

  useEffect(() => {
    if (setupStatus.data?.configured === false) navigate("/setup", { replace: true });
  }, [navigate, setupStatus.data]);

  const mutation = useMutation({
    mutationFn: () => apiJSON<LoginResult>("/api/v1/auth/login", "POST", { username, password }),
    onSuccess: async (data) => {
      setCsrfToken(data.csrf_token);
      await queryClient.invalidateQueries({ queryKey: ["session"] });
      navigate("/", { replace: true });
    },
  });

  const submit = (event: FormEvent) => {
    event.preventDefault();
    mutation.mutate();
  };
  const error = mutation.error instanceof ApiError ? mutation.error : null;

  return (
    <main className="hb-auth-page">
      <section className="hb-card hb-auth-card">
        <h1>{intl.formatMessage({ id: "login.title" })}</h1>
        <p>{intl.formatMessage({ id: "login.description" })}</p>
        {error && <Alert variant="danger">{errorMessage(error.code, error.message)}</Alert>}
        <Form onSubmit={submit}>
          <Form.Group className="mb-3" controlId="login-username">
            <Form.Label>
              {intl.formatMessage({ id: "login.username" })}
              <RequiredMark />
            </Form.Label>
            <Form.Control
              value={username}
              onChange={(event) => setUsername(event.target.value)}
              autoComplete="username"
              required
            />
          </Form.Group>
          <Form.Group className="mb-3" controlId="login-password">
            <Form.Label>
              {intl.formatMessage({ id: "login.password" })}
              <RequiredMark />
            </Form.Label>
            <Form.Control
              type="password"
              value={password}
              onChange={(event) => setPassword(event.target.value)}
              autoComplete="current-password"
              required
            />
          </Form.Group>
          <Button type="submit" disabled={mutation.isPending}>
            {intl.formatMessage({ id: mutation.isPending ? "login.submitting" : "login.submit" })}
          </Button>
        </Form>
      </section>
    </main>
  );
}
