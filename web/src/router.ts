import { createRouter, createWebHistory } from "vue-router";
import Home from "./pages/Home.vue";

export const router = createRouter({
  history: createWebHistory(),
  routes: [
    { path: "/", name: "home", component: Home },
    // Real screens arrive in later milestones (specs/13).
    { path: "/:pathMatch(.*)*", name: "fallback", component: Home },
  ],
});
