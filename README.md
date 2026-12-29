# topsi-supervisor

One module of [topsinoty.com](https://github.com/topsinoty/portfolio), the supervisor: it watches processes, stops a hung one and has its role started again.

It is a WebAssembly component that provides `os.supervisor#Supervisor@0.5.0` and calls `os.process#Process@0.5.0`, `os.loader#Loader@0.5.0`, `os.journal#Journal@0.5.0`. Those contracts are all it shares with the system: it knows neither which module provides what it calls nor which language that module is written in, and any component that provides the same contracts can take its place.

The contracts it brings are written in `supervisor.smithy`. `wit/` holds the contracts it uses in the form a component is built from, generated from the contracts' Smithy files.

- `mise run check` generates the bindings, then vets, lints and tests.
- `mise run release` also builds the component and collects `dist/module.tar.gz`. A tag `v<version>` publishes that file as a GitHub release.
