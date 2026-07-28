import express from "express";
import { httpServerHandler } from "cloudflare:node";
import { OAuth2Client } from "google-auth-library";
import { Octokit } from "@octokit/rest";

const SESSION_COOKIE = "ca_session";
const SESSION_TTL = 7 * 24 * 60 * 60;

/** @type {Record<string, string | D1Database | KVNamespace>} */
let envRef = {};

const app = express();
app.use(express.json());
app.use(express.urlencoded({ extended: true }));

function appBaseUrl() {
  return String(envRef.APP_BASE_URL || "http://localhost:8787");
}

function authBaseUrl() {
  return String(envRef.AUTH_BASE_URL || "http://localhost:8788");
}

function randomSessionId() {
  const bytes = new Uint8Array(32);
  crypto.getRandomValues(bytes);
  return [...bytes].map((b) => b.toString(16).padStart(2, "0")).join("");
}

async function upsertUser(provider, providerUserId, email, displayName) {
  const db = envRef.DB;
  const now = Math.floor(Date.now() / 1000);
  await db.prepare(
    `INSERT INTO users (provider, provider_user_id, email, display_name, created_at)
     VALUES (?, ?, ?, ?, ?)
     ON CONFLICT(provider, provider_user_id) DO UPDATE SET email = excluded.email, display_name = excluded.display_name`,
  )
    .bind(provider, providerUserId, email, displayName, now)
    .run();

  const row = await db.prepare(
    `SELECT id FROM users WHERE provider = ? AND provider_user_id = ?`,
  )
    .bind(provider, providerUserId)
    .first();
  return row?.id;
}

async function issueSession(userId) {
  const sessionId = randomSessionId();
  const expiresAt = Math.floor(Date.now() / 1000) + SESSION_TTL;
  const payload = JSON.stringify({ user_id: userId, expires_at: expiresAt });
  await envRef.SESSIONS.put(`session:${sessionId}`, payload, {
    expirationTtl: SESSION_TTL,
  });
  return { sessionId, expiresAt };
}

function sessionCookieHeader(sessionId) {
  const secure = appBaseUrl().startsWith("https") ? " Secure;" : "";
  return `${SESSION_COOKIE}=${sessionId}; Path=/; HttpOnly;${secure} SameSite=Lax; Max-Age=${SESSION_TTL}`;
}

function redirectWithSession(res, sessionId) {
  res.setHeader("Set-Cookie", sessionCookieHeader(sessionId));
  res.redirect(302, appBaseUrl());
}

app.get("/health", (_req, res) => {
  res.json({ ok: true });
});

app.get("/auth/google", (_req, res) => {
  const client = new OAuth2Client(
    envRef.GOOGLE_CLIENT_ID,
    envRef.GOOGLE_CLIENT_SECRET,
    `${authBaseUrl()}/auth/google/callback`,
  );
  const url = client.generateAuthUrl({
    access_type: "online",
    scope: ["openid", "email", "profile"],
    prompt: "consent",
  });
  res.redirect(url);
});

app.get("/auth/google/callback", async (req, res) => {
  try {
    const client = new OAuth2Client(
      envRef.GOOGLE_CLIENT_ID,
      envRef.GOOGLE_CLIENT_SECRET,
      `${authBaseUrl()}/auth/google/callback`,
    );
    const code = req.query.code;
    if (!code || Array.isArray(code)) {
      res.status(400).send("missing code");
      return;
    }
    const { tokens } = await client.getToken(String(code));
    const ticket = await client.verifyIdToken({
      idToken: tokens.id_token,
      audience: envRef.GOOGLE_CLIENT_ID,
    });
    const payload = ticket.getPayload();
    if (!payload?.sub) {
      res.status(400).send("invalid google profile");
      return;
    }
    const userId = await upsertUser(
      "google",
      payload.sub,
      payload.email || "",
      payload.name || payload.email || "Google user",
    );
    const { sessionId } = await issueSession(userId);
    redirectWithSession(res, sessionId);
  } catch (err) {
    console.error(err);
    res.status(500).send("google auth failed");
  }
});

app.get("/auth/github", (_req, res) => {
  const params = new URLSearchParams({
    client_id: String(envRef.GITHUB_CLIENT_ID),
    redirect_uri: `${authBaseUrl()}/auth/github/callback`,
    scope: "read:user user:email",
  });
  res.redirect(`https://github.com/login/oauth/authorize?${params}`);
});

app.get("/auth/github/callback", async (req, res) => {
  try {
    const code = req.query.code;
    if (!code || Array.isArray(code)) {
      res.status(400).send("missing code");
      return;
    }
    const tokenRes = await fetch("https://github.com/login/oauth/access_token", {
      method: "POST",
      headers: {
        Accept: "application/json",
        "Content-Type": "application/json",
      },
      body: JSON.stringify({
        client_id: envRef.GITHUB_CLIENT_ID,
        client_secret: envRef.GITHUB_CLIENT_SECRET,
        code: String(code),
        redirect_uri: `${authBaseUrl()}/auth/github/callback`,
      }),
    });
    const tokenJson = await tokenRes.json();
    if (!tokenJson.access_token) {
      res.status(400).send("github token exchange failed");
      return;
    }
    const octokit = new Octokit({ auth: tokenJson.access_token });
    const { data: profile } = await octokit.users.getAuthenticated();
    const email = profile.email || `${profile.login}@users.noreply.github.com`;
    const userId = await upsertUser(
      "github",
      String(profile.id),
      email,
      profile.name || profile.login,
    );
    const { sessionId } = await issueSession(userId);
    redirectWithSession(res, sessionId);
  } catch (err) {
    console.error(err);
    res.status(500).send("github auth failed");
  }
});

const handler = httpServerHandler({ port: 8788, app });

export default {
  fetch(request, env, ctx) {
    envRef = env;
    return handler(request, env, ctx);
  },
};
