// Thin bridge to the separately built music-lib helper. Each call is isolated:
// a broken platform parser cannot take down MusMe's JavaScript runtime.
function fail(code, message) {
  const e = new Error(message);
  e.code = code;
  return e;
}

function helperPath() {
  const ext = host.platform === "windows" ? ".exe" : "";
  return `bin/musicdl-netease-${host.platform}-${host.arch}${ext}`;
}

async function call(action, params = {}) {
  const proc = host.spawn(helperPath(), []);
  const request = {
    ...params,
    action,
    cookie: host.setting("cookie") || "",
  };
  proc.write(JSON.stringify(request) + "\n");
  proc.closeStdin();

  const line = await proc.readLine();
  const code = await proc.wait();
  if (line === null) {
    const detail = proc.errorOutput();
    throw fail("unavailable", `NetEase helper exited (${code})${detail ? `: ${detail}` : ""}`);
  }

  let response;
  try {
    response = JSON.parse(line);
  } catch {
    throw fail("unavailable", "NetEase helper returned an invalid response");
  }
  if (response.error) {
    const allowed = new Set(["signIn", "setup", "unavailable", "unsupported"]);
    throw fail(allowed.has(response.error.code) ? response.error.code : "unavailable", response.error.message);
  }
  return response;
}

export async function search(params) {
  return call("search", params);
}

export async function home() {
  const response = await call("home");
  return response.browse;
}

export async function album({ id }) {
  const response = await call("album", { id });
  return response.albumPage;
}

export async function playlist({ id }) {
  const response = await call("playlist", { id });
  return response.playlistPage;
}

export async function lyrics({ id }) {
  const response = await call("lyrics", { id });
  return response.lyrics;
}

export async function stream({ id, quality }) {
  const response = await call("stream", { id, quality });
  return response.stream;
}
