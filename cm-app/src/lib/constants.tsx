export const LOGIN_BASE = import.meta.env.DEV
  ? "http://localhost:8000/apis"
  : `http://${window.location.host}/apis`;

export const API_BASE = import.meta.env.DEV
  ? "http://localhost:8000/apis/api"
  : `http://${window.location.host}/apis/api`;

export const PUBLIC_API_BASE = import.meta.env.DEV
  ? "http://localhost:8000/apis"
  : `http://${window.location.host}/apis`;

export const LOGS_WEBSOCKET = import.meta.env.DEV
  ? "ws://localhost:8000/apis/logs/ws"
  : `ws://${window.location.host}/apis/logs/ws`;



export const SHELL_WEBSOCKET = import.meta.env.DEV
  ? "ws://localhost:8000/apis/shell/ws"
  : `ws://${window.location.host}/apis/shell/ws`;

export const REDIRECT_GITHUB = import.meta.env.DEV
  ? "http://localhost:8000/apis/github/to-github"
  : `http://${window.location.host}/apis/github/to-github`

export const REDIRECT_GITHUB_OAUTH = import.meta.env.DEV
  ? "http://localhost:8000/apis/auth/github/redirect/"
  : `http://${window.location.host}/apis/auth/github/redirect/`