import { createApp } from "vue";
import ui from "@nuxt/ui/vue-plugin";
import App from "./App.vue";
import { router } from "./router";
import "./styles/main.css";

// `use(ui)` registers Nuxt UI auto-imports/theme and requires <UApp> at the root (F-02).
createApp(App).use(router).use(ui).mount("#app");
