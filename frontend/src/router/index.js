import { createRouter, createWebHistory } from "vue-router";
import { setSessionExpiredHandler } from "../api";
import { isLoggedIn, isManager } from "../session";
import AttendenceLog from "../views/AttendenceLog.vue";
import MyTeam from "../views/MyTeam.vue";
import TodayAttendence from "../views/TodayLog.vue";
import UserLogin from "../views/UserLogin.vue";

const manager = { manager: true };
const routes = [
  { path: "/", name: "UserLogin", component: UserLogin },
  { path: "/today", name: "TodayAttendence", component: TodayAttendence },
  { path: "/attendenceLog", name: "AttendenceLog", component: AttendenceLog, meta: manager },
  { path: "/myTeam", name: "MyTeam", component: MyTeam, meta: manager },
];

const router = createRouter({
  history: createWebHistory(),
  routes,
});

router.beforeEach((to) => {
  if (to.name === "UserLogin") return true;
  if (!isLoggedIn()) return { name: "UserLogin" };
  if (to.meta.manager && !isManager()) return { name: "TodayAttendence" };
  return true;
});

setSessionExpiredHandler(() => router.push({ name: "UserLogin" }));

export default router;
