import { beforeEach, describe, expect, it, vi } from "vitest";
import { clearSession, isLoggedIn, isManager, saveSession } from "@/session";

const token = (exp) => `h.${btoa(JSON.stringify({ exp }))}.s`;
const future = Date.now() / 1000 + 3600;
const user = { EmployeeID: "id-1", LastName: "Chen", IsManager: false };

beforeEach(() => localStorage.clear());

describe("session", () => {
  it("accepts only an unexpired token", () => {
    expect(isLoggedIn()).toBe(false);
    localStorage.setItem("jwt", "garbage");
    expect(isLoggedIn()).toBe(false);
    saveSession(token(1), user);
    expect(isLoggedIn()).toBe(false);
    saveSession(token(future), user);
    expect(isLoggedIn()).toBe(true);
  });

  it("clears everything on logout", () => {
    saveSession(token(future), { ...user, IsManager: true });
    expect(isManager()).toBe(true);
    clearSession();
    expect(localStorage.length).toBe(0);
  });
});

describe("route guard", () => {
  it("sends visitors to login and staff away from manager pages", async () => {
    const { default: router } = await import("@/router");
    await router.push("/today");
    expect(router.currentRoute.value.name).toBe("UserLogin");
    saveSession(token(future), user);
    await router.push("/myTeam");
    expect(router.currentRoute.value.name).toBe("TodayAttendence");
    saveSession(token(future), { ...user, IsManager: true });
    await router.push("/myTeam");
    expect(router.currentRoute.value.name).toBe("MyTeam");
  });
});

describe("api", () => {
  const failWith401 = (config) =>
    Promise.reject(Object.assign(new Error("401"), { config, response: { status: 401 } }));

  it("ends the session on 401, except for a failed login", async () => {
    const { default: api, setSessionExpiredHandler } = await import("@/api");
    const expired = vi.fn();
    setSessionExpiredHandler(expired);
    saveSession(token(future), user);

    await expect(api.post("/auth/login", {}, { adapter: failWith401 })).rejects.toThrow();
    expect(expired).not.toHaveBeenCalled();
    await expect(api.get("/report/x", { adapter: failWith401 })).rejects.toThrow();
    expect(expired).toHaveBeenCalledOnce();
    expect(isLoggedIn()).toBe(false);
  });
});
