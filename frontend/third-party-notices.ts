import fs from "node:fs";
import path from "node:path";
import type { Plugin } from "vite";

const NODE_MODULES = `${path.sep}node_modules${path.sep}`;
const LICENSE_FILE = /^(licen[sc]e|copying|notice|third[-_]party[-_]notices)(\..*)?$/i;

// License texts copied from the source repository of packages whose npm
// archive does not contain one.
const LICENSES_DIR = path.join(import.meta.dirname, "licenses");
const COPIED_LICENSES: Record<string, string> = {
  "@uiw/codemirror-extensions-basic-setup": "uiw-codemirror.txt",
  "@uiw/react-codemirror": "uiw-codemirror.txt",
  "react-remove-scroll-bar": "react-remove-scroll-bar.txt",
};

interface Pkg {
  name: string;
  version: string;
  license: string;
  author: string;
  dir: string;
}

// Resolves the npm package root that owns a module id, or null for app code.
function packageRoot(id: string): string | null {
  const clean = id.replace(/^\0/, "").split("?")[0];
  const at = clean.lastIndexOf(NODE_MODULES);
  if (at === -1) return null;
  const parts = clean.slice(at + NODE_MODULES.length).split(path.sep);
  const depth = parts[0].startsWith("@") ? 2 : 1;
  return clean.slice(0, at + NODE_MODULES.length) + parts.slice(0, depth).join(path.sep);
}

function readPkg(dir: string): Pkg {
  const json = JSON.parse(fs.readFileSync(path.join(dir, "package.json"), "utf8"));
  const license =
    typeof json.license === "string" ? json.license : (json.license?.type ?? "UNKNOWN");
  const a = json.author;
  const author = (typeof a === "string" ? a : (a?.name ?? "")).replace(/\s*<[^>]*>/, "");
  return { name: json.name, version: json.version, license, author, dir };
}

function licenseText(pkg: Pkg): string {
  const files = fs
    .readdirSync(pkg.dir)
    .filter((f) => LICENSE_FILE.test(f))
    .sort();
  if (files.length === 0 && COPIED_LICENSES[pkg.name]) {
    return fs.readFileSync(path.join(LICENSES_DIR, COPIED_LICENSES[pkg.name]), "utf8").trim();
  }
  if (files.length === 0) {
    const by = pkg.author ? ` Author: ${pkg.author}.` : "";
    return `(no license file shipped; package.json declares ${pkg.license}.${by})`;
  }
  return files.map((f) => fs.readFileSync(path.join(pkg.dir, f), "utf8").trim()).join("\n\n");
}

// Emits THIRD_PARTY_NOTICES.txt listing every npm package whose code ended up
// in the bundle, with its license text. Output is deterministic so the CI
// `git diff` check on frontend/build also guards this file.
export function thirdPartyNotices(): Plugin {
  return {
    name: "makereport-third-party-notices",
    apply: "build",
    generateBundle(_options, bundle) {
      const roots = new Set<string>();
      for (const chunk of Object.values(bundle)) {
        if (chunk.type !== "chunk") continue;
        for (const [id, mod] of Object.entries(chunk.modules)) {
          if (mod.renderedLength === 0) continue;
          const root = packageRoot(id);
          if (root) roots.add(root);
        }
      }
      const pkgs = [...roots]
        .map(readPkg)
        .sort((a, b) => a.name.localeCompare(b.name) || a.version.localeCompare(b.version));

      const out = [
        "THIRD-PARTY NOTICES",
        "",
        "The makereport designer widget (widget.js) bundles the npm packages below.",
        "Generated at build time by third-party-notices.ts; do not edit by hand.",
        "",
      ];
      for (const pkg of pkgs) {
        out.push(
          "=".repeat(72),
          `${pkg.name}@${pkg.version} (${pkg.license})`,
          "=".repeat(72),
          "",
          licenseText(pkg),
          "",
        );
      }
      this.emitFile({
        type: "asset",
        fileName: "THIRD_PARTY_NOTICES.txt",
        source: out.join("\n"),
      });
    },
  };
}
