import { createHash } from "node:crypto";
import { execFileSync } from "node:child_process";
import {
  chmodSync,
  cpSync,
  existsSync,
  mkdirSync,
  mkdtempSync,
  readFileSync,
  readdirSync,
  renameSync,
  rmSync,
  writeFileSync,
} from "node:fs";
import { basename, dirname, join, resolve } from "node:path";

const url = "https://github.com/lohanidamodar/tusakit";
const platforms = ["windows", "darwin", "linux"];
const architectures = ["amd64", "arm64"];

function command(program, args, cwd = process.cwd()) {
  return execFileSync(program, args, { cwd, encoding: "utf8" }).trim();
}

function checksum(file) {
  return createHash("sha256").update(readFileSync(file)).digest("hex");
}

function copyLicenses(destination) {
  mkdirSync(destination);
  const goRoot = command("go", ["env", "GOROOT"]);
  cpSync(join(goRoot, "LICENSE"), join(destination, "go-LICENSE"));
  command("go", ["mod", "download", "gopkg.in/yaml.v3"]);
  const yamlRoot = command("go", ["list", "-m", "-f", "{{.Dir}}", "gopkg.in/yaml.v3"]);
  for (const file of ["LICENSE", "NOTICE"]) {
    cpSync(join(yamlRoot, file), join(destination, "yaml-v3-" + file));
  }
  cpSync("templates/assets/fonts/OFL.txt", join(destination, "noto-devanagari-OFL.txt"));
  for (const skill of readdirSync("templates/skills")) {
    cpSync(join("templates/skills", skill, "LICENSE"), join(destination, skill + "-LICENSE"));
  }
}

function makeArchive(platform, archive, stage, binaryName) {
  const contents = [binaryName, "README.md", "CHANGELOG.md", "licenses"];
  if (platform !== "windows") {
    command("tar", ["-czf", archive, ...contents], stage);
  } else if (process.platform === "win32") {
    command("tar.exe", ["-a", "-cf", archive, ...contents], stage);
  } else {
    command("zip", ["-qr", archive, ...contents], stage);
  }
}

function writeManifests(output, version, archives) {
  const lookup = (target) => archives.find((archive) => archive.target === target);
  const scoop = {
    version,
    description: "Generate Godot game projects from the terminal",
    homepage: url,
    architecture: Object.fromEntries(
      [["64bit", "amd64"], ["arm64", "arm64"]].map(([name, arch]) => {
        const file = lookup("windows-" + arch);
        return [name, { url: file.url, hash: file.sha256 }];
      }),
    ),
    bin: "tusakit.exe",
  };
  writeFileSync(join(output, "tusakit.scoop.json"), JSON.stringify(scoop, null, 2) + "\n");

  const formula = [
    "class Tusakit < Formula",
    '  desc "Generate Godot game projects from the terminal"',
    '  homepage "' + url + '"',
    '  version "' + version + '"',
    "",
  ];
  for (const [os, platform] of [["macos", "darwin"], ["linux", "linux"]]) {
    formula.push("  on_" + os + " do");
    for (const [cpu, arch] of [["arm", "arm64"], ["intel", "amd64"]]) {
      const file = lookup(platform + "-" + arch);
      formula.push("    on_" + cpu + " do", '      url "' + file.url + '"',
        '      sha256 "' + file.sha256 + '"', "    end");
    }
    formula.push("  end", "");
  }
  formula.push(
    "  def install",
    '    bin.install "tusakit"',
    '    pkgshare.install "licenses"',
    "  end",
    "",
    "  test do",
    '    assert_equal version.to_s, shell_output("#{bin}/tusakit --version").strip',
    "  end",
    "end",
    "",
  );
  writeFileSync(join(output, "tusakit.rb"), formula.join("\n"));
}

function npmPack(stage) {
  // npm_execpath is supplied by npm when run through npm exec. An explicit
  // path also avoids launching a .cmd wrapper without a shell on Windows.
  if (process.env.npm_execpath) {
    command(process.execPath, [process.env.npm_execpath, "pack", "--ignore-scripts"], stage);
  } else if (process.platform === "win32") {
    const npmCLI = join(dirname(process.execPath), "node_modules", "npm", "bin", "npm-cli.js");
    command(process.execPath, [npmCLI, "pack", "--ignore-scripts"], stage);
  } else {
    command("npm", ["pack", "--ignore-scripts"], stage);
  }
}

function packageRelease(binaries, output, tag) {
  const version = command("go", ["run", ".", "--version"]);
  if (!/^\d+\.\d+\.\d+$/.test(version) || (tag && tag !== "v" + version)) {
    throw new Error("release tag must match the CLI version (v" + version + ")");
  }
  if (existsSync(output)) {
    throw new Error("release output must be a new directory: " + output);
  }
  const parent = dirname(output);
  mkdirSync(parent, { recursive: true });
  const scratch = mkdtempSync(join(parent, ".tusakit-package-"));
  try {
    const assets = join(scratch, "assets");
    mkdirSync(assets);
    const npm = join(scratch, "npm");
    cpSync("packaging/npm", npm, { recursive: true });
    const packageJson = join(npm, "package.json");
    const metadata = JSON.parse(readFileSync(packageJson, "utf8"));
    metadata.version = version;
    delete metadata.private;
    writeFileSync(packageJson, JSON.stringify(metadata, null, 2) + "\n");
    cpSync("README.md", join(npm, "README.md"));
    copyLicenses(join(npm, "licenses"));

    const native = join(scratch, "native");
    mkdirSync(native);
    for (const name of ["README.md", "CHANGELOG.md"]) {
      cpSync(name, join(native, name));
    }
    cpSync(join(npm, "licenses"), join(native, "licenses"), { recursive: true });

    const archives = [];
    for (const platform of platforms) {
      for (const arch of architectures) {
        const target = platform + "-" + arch;
        const suffix = platform === "windows" ? ".exe" : "";
        const binaryName = "tusakit" + suffix;
        const binary = join(binaries, "tusakit-" + target + suffix);
        const npmTarget = join(npm, "native", target);
        mkdirSync(npmTarget, { recursive: true });
        const stagedBinary = join(npmTarget, binaryName);
        cpSync(binary, stagedBinary);
        chmodSync(stagedBinary, 0o755);
        cpSync(stagedBinary, join(native, binaryName));
        chmodSync(join(native, binaryName), 0o755);
        const extension = platform === "windows" ? ".zip" : ".tar.gz";
        const name = "tusakit-" + version + "-" + target + extension;
        const archive = join(assets, name);
        makeArchive(platform, archive, native, binaryName);
        archives.push({
          target,
          sha256: checksum(archive),
          url: url + "/releases/download/v" + version + "/" + name,
        });
      }
    }
    writeManifests(assets, version, archives);
    chmodSync(join(npm, "bin", "tusakit.cjs"), 0o755);
    npmPack(npm);
    const npmArchive = "tusakit-" + version + ".tgz";
    renameSync(join(npm, npmArchive), join(assets, npmArchive));
    const sums = readdirSync(assets).sort().map((name) => checksum(join(assets, name)) + "  " + name);
    writeFileSync(join(assets, "SHA256SUMS"), sums.join("\n") + "\n");
    renameSync(assets, output);
    console.log("Packaged TusaKit " + version + " in " + output);
  } finally {
    if (dirname(scratch) === parent && basename(scratch).startsWith(".tusakit-package-")) {
      rmSync(scratch, { recursive: true, force: true });
    }
  }
}

try {
  const [binaries, output, tag] = process.argv.slice(2);
  if (!binaries || !output) {
    throw new Error("Usage: node packaging/package-release.mjs BINARIES OUTPUT [vX.Y.Z]");
  }
  packageRelease(resolve(binaries), resolve(output), tag);
} catch (error) {
  console.error(error.message);
  process.exitCode = 1;
}
