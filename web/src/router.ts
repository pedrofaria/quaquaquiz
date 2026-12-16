import { createRouter, createWebHistory } from "vue-router";
import Home from "./pages/Home.vue";
import AdminList from "./pages/AdminList.vue";
import AdminQuiz from "./pages/AdminQuiz.vue";
import AdminNew from "./pages/AdminNew.vue";
import Player from "./pages/Player.vue";

// Routes follow specs/05 §1: the SPA is served for /, /q/{id} and /admin.
export const router = createRouter({
  history: createWebHistory(),
  routes: [
    { path: "/", name: "home", component: Home },
    { path: "/admin", name: "admin", component: AdminList },
    { path: "/admin/novo", name: "admin-new", component: AdminNew },
    { path: "/admin/q/:id(\\d+)", name: "admin-quiz", component: AdminQuiz },
    { path: "/q/:id(\\d+)", name: "player", component: Player },
    { path: "/:pathMatch(.*)*", name: "fallback", component: Home },
  ],
});
