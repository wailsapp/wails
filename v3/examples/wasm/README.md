# WebAssembly

The same application on the desktop and as a static web page.

```sh
go run .          # desktop
./build-web.sh    # web page in ./dist
```

Serve `dist` with any web server, for example `python3 -m http.server -d dist`.

`COMPILER=tinygo ./build-web.sh` uses [TinyGo](https://tinygo.org) 0.45 or later, which
makes a smaller module.

`store.go` shows how to replace a module that a browser does not have: the application
uses an interface, and `store_js.go` and `store_native.go` implement it.

[GUIDE.md](GUIDE.md) explains how to build your own application for the web, and the limits.
