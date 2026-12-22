const TOKEN_KEY = "token";
const USER_KEY = "user";

export function getToken() {
  return localStorage.getItem(TOKEN_KEY);
}

export function getUser() {
  try {
    return JSON.parse(localStorage.getItem(USER_KEY) || "null");
  } catch {
    return null;
  }
}

export function setAuth({ token, id, nickname, email, role }) {
  localStorage.setItem(TOKEN_KEY, token);
  const user = { nickname, role };
  if (id !== undefined) {
    user.id = id;
  }
  if (email !== undefined) {
    user.email = email;
  }
  localStorage.setItem(USER_KEY, JSON.stringify(user));
}

export function clearAuth() {
  localStorage.removeItem(TOKEN_KEY);
  localStorage.removeItem(USER_KEY);
}
