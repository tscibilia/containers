import type { PluginServerContext } from "@getpaseo/plugin/server";

const WRAP: [string, ...string[]] = ["/usr/local/bin/paseo-mise-ensure", "--"];

export default function contribute(server: PluginServerContext) {
  server.addHook("agent.open.before", async ({ request }) => ({
    ...request,
    wrap: WRAP,
  }));

  server.addHook("terminal.create.before", async ({ request }) => ({
    ...request,
    wrap: WRAP,
  }));

  return () => {};
}
