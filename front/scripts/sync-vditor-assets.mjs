import {
  cpSync,
  existsSync,
  mkdirSync,
  readFileSync,
  rmSync,
  writeFileSync,
} from "node:fs";
import { dirname, join } from "node:path";
import { fileURLToPath } from "node:url";

// 把 node_modules/vditor/dist 同步到 public/vditor/dist，供 Vditor 的 cdn 配置直接引用。
const root = join(dirname(fileURLToPath(import.meta.url)), "..");
const version = JSON.parse(
  readFileSync(join(root, "node_modules/vditor/package.json"), "utf8")
).version;
const destRoot = join(root, "public/vditor");
const dest = join(destRoot, "dist");
const versionFile = join(destRoot, ".version");

if (
  existsSync(dest) &&
  existsSync(versionFile) &&
  readFileSync(versionFile, "utf8") === version
) {
  process.exit(0);
}

mkdirSync(destRoot, { recursive: true });
rmSync(dest, { recursive: true, force: true });
cpSync(join(root, "node_modules/vditor/dist"), dest, { recursive: true });
writeFileSync(versionFile, version);
console.log(`已同步 Vditor ${version} 静态资源到 public/vditor/dist`);
