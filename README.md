# topsi-supervisor

One module of [topsinoty.com](https://github.com/topsinoty/portfolio), the supervisor. It is the init: the kernel spawns it with the plan as arguments (`--start <module>`, `--run '<module> <arguments>'`, `--open-desktop`), and it carries them out in order. It also watches processes, stops a hung one and spawns its module again.

It provides `os.supervisor#Supervisor` and `os.program#Program`, and calls `os.process#Process`, `os.displaymanager#DisplayManager`, `os.journal#Journal`. Those contracts are all it shares with the system, so a module in any language that provides the same ones can take its place.

It is an [oscli](https://github.com/topsinoty/oscli) project:

- `manifest.toml` says which contracts it calls and serves, what it needs, and its limits.
- `contracts/` holds the contracts it owns: `supervisor.smithy`. A tag publishes them, so other modules can call them.
- `bindings/` is Go generated from the contracts by `go generate`, kept in Git so a clone builds with Go alone.

Once, to say where the contracts come from:

```sh
oscli system https://topsinoty.com/assets/system
oscli remote add host https://topsinoty.com/assets/system
oscli remote add display-manager https://topsinoty.github.io/topsi-display-manager
oscli remote add journal https://topsinoty.github.io/topsi-journal
oscli remote add kernel https://topsinoty.github.io/topsi-kernel
```

Then:

```sh
oscli sync
go generate
go test ./...
tinygo build -target=wasm-unknown -gc=precise -no-debug -opt=z -o module.wasm .
oscli pack module.wasm
```

`oscli pack` writes `artifact.wasm`. A tag `v<version>` publishes it as a release, and publishes the contracts it owns.
