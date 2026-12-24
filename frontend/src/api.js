import axios from "axios";
import { clearSession } from "./session";

const api = axios.create({
  baseURL: import.meta.env.VUE_APP_API_BASE_URL,
});

api.interceptors.request.use((config) => {
  const token = localStorage.getItem("jwt");
  if (token) {
    config.headers.Authorization = `Bearer ${token}`;
  }
  return config;
});

let onSessionExpired = () => {};
export function setSessionExpiredHandler(handler) {
  onSessionExpired = handler;
}

api.interceptors.response.use(undefined, (error) => {
  // 登入失敗也是 401，但那是密碼錯誤，不是登入過期
  if (error.response?.status === 401 && error.config?.url !== "/auth/login") {
    clearSession();
    onSessionExpired();
  }
  return Promise.reject(error);
});

export default api;
