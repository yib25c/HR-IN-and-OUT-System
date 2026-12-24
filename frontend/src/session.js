// 登入狀態的讀寫集中在這裡。權限一律由後端判斷，這裡只決定畫面要顯示什麼。
const KEYS = ["jwt", "userID", "userName", "isManager"];

export function saveSession(token, user) {
  localStorage.setItem("jwt", token);
  localStorage.setItem("userID", user.EmployeeID);
  localStorage.setItem("userName", user.LastName);
  localStorage.setItem("isManager", String(Boolean(user.IsManager)));
}

export function clearSession() {
  KEYS.forEach((key) => localStorage.removeItem(key));
}

export function isManager() {
  return localStorage.getItem("isManager") === "true";
}

export function isLoggedIn() {
  const token = localStorage.getItem("jwt");
  if (!token) return false;
  try {
    const payload = token.split(".")[1].replace(/-/g, "+").replace(/_/g, "/");
    return JSON.parse(atob(payload)).exp * 1000 > Date.now();
  } catch {
    return false;
  }
}
