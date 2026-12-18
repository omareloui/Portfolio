import partytown from "@astrojs/partytown";
import sitemap from "@astrojs/sitemap";
import { defineConfig } from "astro/config";

const RESUME_URL = "https://docs.google.com/document/d/1bnDG2nmA_nEA9bUAqrBCYPAzzlWZh_vcDr4ts7ZApQo/export?format=pdf";

export default defineConfig({
  site: "https://omareloui.com",

  redirects: {
    "/resume": { status: 302, destination: RESUME_URL },
    "/cv": { status: 302, destination: RESUME_URL },
    "/posts": { status: 301, destination: "/" },
  },

  integrations: [partytown({ config: { forward: ["dataLayer.push"] } }), sitemap()],
});
