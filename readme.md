# updater3000

A lightweight, secure auto-updater DLL written in C. The host application calls a single export, which runs a Lua script that drives the update logic — downloading files, verifying Ed25519 signatures, and applying updates. The cryptographic layer is handled by [Monocypher](https://monocypher.org/), a small, audited C crypto library.

## How it works

```
host app
  └── updater_init("config.lua")
        ├── verify config.lua signature        (release builds only)
        ├── init LuaJIT VM (sandboxed)
        └── run config.lua
              ├── updater.download(url, path)
              ├── updater.verify_signature(file, sig)
              └── apply update
```

The Lua script is the only thing you need to change between releases. The DLL exposes two functions to Lua and nothing else.

## Project structure

```
updater3000/
├── src/
│   ├── main.c                  # DLL entry point (updater_init export)
│   ├── lua_manger.c            # LuaJIT VM setup and sandboxing
│   ├── verify.c                # Ed25519 signature verification
│   ├── download.c              # libcurl file download
│   ├── monocypher.c            # Monocypher crypto
│   └── monocypher-ed25519.c    # Ed25519 (SHA-512 variant)
├── include/
│   ├── flushlua.h              # Shared Lua includes, PUB_KEY definition
│   ├── lua_manger.h            # VM interface
│   ├── monocypher.h
│   └── monocypher-ed25519.h
├── tools/
│   ├── keygen.c                # Dev tool: generate Ed25519 keypair
│   ├── signer.c                # Dev tool: sign a file
│   └── test_host.c             # Test harness: loads DLL and runs tests
├── config.lua                  # Update script (customise this)
└── xmake.lua                   # Build configuration
```

## Building

### Requirements

- [xmake](https://xmake.io)
- MSVC (Visual Studio 2019 or later)
- Git (for xmake package resolution)

### First time setup

Install dependencies:

```powershell
xmake require --yes luajit
xmake require --yes libcurl
```

Generate a keypair:

```powershell
xmake build keygen
xmake run keygen
```

This prints a `PUBLIC_KEY` and `SECRET_KEY`. Copy the `PUBLIC_KEY` value into `xmake.lua`:

```lua
local pub_key = "YOUR_64_CHAR_HEX_HERE"
```

Keep the `SECRET_KEY` private. Never commit it. Use it only to sign release files.

### Release build

```powershell
xmake f -m release
xmake build
```

Output: `build/windows/x64/release/updater3000.dll`

### Debug build

In debug mode, script signature verification is skipped so you can run unsigned Lua scripts during development.

```powershell
xmake f -m debug
xmake build
```

## Signing a release

Sign your update payload and Lua script before shipping:

```powershell
xmake run signer path\to\update.dat <SECRET_KEY>
xmake run signer config.lua <SECRET_KEY>
```

Each produces a `.sig` file alongside the original. Ship both the file and its `.sig`.

To avoid the secret key appearing in your shell history, pass it via environment variable instead:

```powershell
$env:SECRET_KEY = "your_128_char_hex_secret_key"
xmake run signer path\to\update.dat $env:SECRET_KEY
```

## Lua API

The DLL exposes one global table to the Lua script: `updater`.

### `updater.download(url, path)`

Downloads a file from `url` and saves it to `path`. Returns `true` on success, `false` on failure. Partial files are deleted on failure.

```lua
local ok = updater.download("https://example.com/update.dat", "update.dat")
if not ok then
    print("Download failed")
    return
end
```

### `updater.verify_signature(file, sig_file)`

Verifies the Ed25519 signature of `file` against `sig_file` using the public key baked into the DLL at compile time. Returns `true` if valid, `false` otherwise.

```lua
local ok = updater.verify_signature("update.dat", "update.dat.sig")
if not ok then
    print("Signature invalid — aborting")
    return
end
```

Always verify before applying an update. Never apply a file that hasn't passed verification.

## Sandbox

The Lua VM is restricted to a safe subset of the standard library. The following are available:

- `string` — string manipulation
- `table` — table utilities  
- `math` — math functions
- `print`, `ipairs`, `pairs`, `type`, `tostring`, `tonumber` — basic builtins

The following are explicitly blocked:

- `os` — no shell execution
- `io` — no direct file access
- `dofile`, `loadfile`, `load`, `loadstring` — no dynamic code loading
- `require` — no loading of external modules
- `debug` — no debug introspection

## Testing

Copy your signed test files to the debug build output folder, then run:

```powershell
xmake f -m debug
xmake build
copy dummy.dat build\windows\x64\debug\
copy dummy.dat.sig build\windows\x64\debug\
xmake run test_host
```

Expected output:

```
=== updater3000 test host ===
[test] bad script path -> PASS
[test] sandbox blocks os.execute -> PASS
[test] download file -> PASS
[test] verify valid signature -> PASS
[test] verify tampered file -> PASS
5/5 tests passed
```

## Security notes

- The public key is baked into the DLL at compile time via `-DPUB_KEY`. There is no key file that can be swapped at runtime.
- In release builds, `config.lua` itself must be signed. The DLL will refuse to run an unsigned script.
- TLS certificate verification is enforced on all downloads. Redirects are followed up to a maximum of 5 hops.
- Partial downloads are deleted automatically on failure so a corrupt file is never left on disk for the script to act on.
- There is no rollback protection. If you need to prevent downgrade attacks, embed a minimum version number in your signed payload and check it in `config.lua` before applying.

## Design direction

The intended evolution is a reusable, opinionated client-side updater library embedded by each application—not a hosted updater service. See [docs/project-direction.md](docs/project-direction.md) for the architecture, security requirements, deployment model, API direction, current gaps, and implementation plan.
