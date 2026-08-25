import { access, mkdir, copyFile } from "node:fs/promises";

const files = ["index.html", "styles.css", "app.js"];
await mkdir("web-dist", { recursive: true });
for (const file of files) {
  const source = `internal/httpapi/web/${file}`;
  await access(source);
  await copyFile(source, `web-dist/${file}`);
}
console.log("frontend assets ready");
