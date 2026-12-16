package templates

// Recorded output of the current implementation; see compareSnapshot.
var snapshots = map[string]string{
	"catalogue": `ios typescript=false "Vanilla + Vite with iOS-friendly styling and bundled Puppertino"
react typescript=true "React + TypeScript + Vite"
react-js typescript=false "React + JavaScript + Vite"
svelte typescript=true "Svelte + TypeScript + Vite"
svelte-js typescript=false "Svelte + JavaScript + Vite"
vanilla typescript=true "Vanilla + TypeScript + Vite — the default template"
vanilla-js typescript=false "Vanilla + JavaScript + Vite"
vue typescript=true "Vue + TypeScript + Vite"
vue-js typescript=false "Vue + JavaScript + Vite"
`,
	"generated_template_yaml": `# yaml-language-server: $schema=https://v3.wails.io/schemas/template.v3.json
name: u
shortname: ""
author: A
description: ""
helpurl: ""
version: ""
wailsVersion: 3
typescript: false
`,
	"install_ios": `README.md 6277847d0ae328e3
Taskfile.yml 7417a86e85ac7b06
frontend/Inter Font License.txt 6e6410f2892d6181
frontend/index.html b3044a01beb8d59c
frontend/main.js b4020a05dd25a0ff
frontend/npmrc 15f75ddd2ccf5181
frontend/package.json 86a263ddf8be3c85
frontend/public/Inter-Medium.ttf 2e4695c2c1ca3505
frontend/public/bg-desktop.jpg 4731467e89cd68f1
frontend/public/bg-mobile.jpg 203e90fca2d480b4
frontend/public/javascript.svg 8dac53799104214c
frontend/public/puppertino/LICENSE a82239687742375c
frontend/public/puppertino/css/actions.css 504311492c9516ec
frontend/public/puppertino/css/buttons.css b884b915d91e3837
frontend/public/puppertino/css/cards.css dc26bad80c157bae
frontend/public/puppertino/css/color_palette.css 9b1af752938c5b1b
frontend/public/puppertino/css/dark_mode.css f141c703c1e39524
frontend/public/puppertino/css/forms.css 94b5a5c1046b3ba1
frontend/public/puppertino/css/layout.css 278c147c7a1f540e
frontend/public/puppertino/css/modals.css 318f969af79b555f
frontend/public/puppertino/css/newfull.css 47a5dd7284afc1b8
frontend/public/puppertino/css/segmented-controls.css 668f52a174de13dd
frontend/public/puppertino/css/shadows.css b22d19e4866a7039
frontend/public/puppertino/css/tabs.css 795143e5385ccc83
frontend/public/puppertino/puppertino.css 8f864fae02c929c6
frontend/public/style.css b67495d0b3075a9d
frontend/public/wails.png b3ee321dfb0a156c
frontend/vite.config.js f103a9bbe6e3ec20
gitignore 88c720f2682f77a1
go.mod -
go.sum -
greetservice.go b56c06fc93302fc6
main.go e61a14e981e7ba7c
`,
	"install_react": `README.md 6277847d0ae328e3
Taskfile.yml 7417a86e85ac7b06
frontend/Inter Font License.txt 6e6410f2892d6181
frontend/index.html 7a63296406807cd2
frontend/npmrc 15f75ddd2ccf5181
frontend/package.json df993f4a4ae1a6e2
frontend/public/Inter-Medium.ttf 2e4695c2c1ca3505
frontend/public/bg-desktop.jpg 4731467e89cd68f1
frontend/public/bg-mobile.jpg 203e90fca2d480b4
frontend/public/react.svg 35ef61ed53b323ae
frontend/public/style.css cd7cda01b6f7331e
frontend/public/wails.png b3ee321dfb0a156c
frontend/src/App.tsx d0e362401173e2fa
frontend/src/main.tsx 03a975cd48403a07
frontend/src/vite-env.d.ts 65996936fbb04291
frontend/tsconfig.json 05a2c8ba5d548f14
frontend/vite.config.ts 2088d90f4b537704
gitignore 88c720f2682f77a1
go.mod -
go.sum -
greetservice.go b56c06fc93302fc6
main.go e61a14e981e7ba7c
`,
	"install_react-js": `README.md 6277847d0ae328e3
Taskfile.yml 7417a86e85ac7b06
frontend/Inter Font License.txt 6e6410f2892d6181
frontend/index.html a4b6e0489ca60eba
frontend/npmrc 15f75ddd2ccf5181
frontend/package.json 0b79d3ce87b8fe0a
frontend/public/Inter-Medium.ttf 2e4695c2c1ca3505
frontend/public/bg-desktop.jpg 4731467e89cd68f1
frontend/public/bg-mobile.jpg 203e90fca2d480b4
frontend/public/react.svg 35ef61ed53b323ae
frontend/public/style.css cd7cda01b6f7331e
frontend/public/wails.png b3ee321dfb0a156c
frontend/src/App.jsx 8d3e1c6f043b4e95
frontend/src/main.jsx 2d7ff0174599e696
frontend/src/vite-env.d.ts 65996936fbb04291
frontend/tsconfig.json 79bb35e20db44a56
frontend/vite.config.js 2088d90f4b537704
gitignore 88c720f2682f77a1
go.mod -
go.sum -
greetservice.go b56c06fc93302fc6
main.go e61a14e981e7ba7c
`,
	"install_svelte": `README.md 6277847d0ae328e3
Taskfile.yml 7417a86e85ac7b06
frontend/Inter Font License.txt 6e6410f2892d6181
frontend/index.html c0d9b86bda5c2607
frontend/npmrc 15f75ddd2ccf5181
frontend/package.json 205dafc79f11858d
frontend/public/Inter-Medium.ttf 2e4695c2c1ca3505
frontend/public/bg-desktop.jpg 4731467e89cd68f1
frontend/public/bg-mobile.jpg 203e90fca2d480b4
frontend/public/style.css cd7cda01b6f7331e
frontend/public/svelte.svg a39f39b750325270
frontend/public/wails.png b3ee321dfb0a156c
frontend/src/App.svelte 2aed9c615fbe8f3b
frontend/src/main.ts 50b0731bbd20fecd
frontend/src/vite-env.d.ts cc9c01ab82cd866d
frontend/svelte.config.js a7e0a6ef9b206009
frontend/tsconfig.json 1c002ac28f5e68f2
frontend/vite.config.ts 69d3e53e1691a131
gitignore 88c720f2682f77a1
go.mod -
go.sum -
greetservice.go b56c06fc93302fc6
main.go e61a14e981e7ba7c
`,
	"install_svelte-js": `README.md 6277847d0ae328e3
Taskfile.yml 7417a86e85ac7b06
frontend/Inter Font License.txt 6e6410f2892d6181
frontend/index.html 0c1dc8e8ee9aee5e
frontend/npmrc 15f75ddd2ccf5181
frontend/package.json 01e647d9126fb51a
frontend/public/Inter-Medium.ttf 2e4695c2c1ca3505
frontend/public/bg-desktop.jpg 4731467e89cd68f1
frontend/public/bg-mobile.jpg 203e90fca2d480b4
frontend/public/style.css cd7cda01b6f7331e
frontend/public/svelte.svg a39f39b750325270
frontend/public/wails.png b3ee321dfb0a156c
frontend/src/App.svelte 228f41aab8658925
frontend/src/main.js 3ad749b5f008a96e
frontend/src/vite-env.d.ts cc9c01ab82cd866d
frontend/svelte.config.js a7e0a6ef9b206009
frontend/tsconfig.json 79bb35e20db44a56
frontend/vite.config.js 69d3e53e1691a131
gitignore 88c720f2682f77a1
go.mod -
go.sum -
greetservice.go b56c06fc93302fc6
main.go e61a14e981e7ba7c
`,
	"install_vanilla": `README.md 6277847d0ae328e3
Taskfile.yml 7417a86e85ac7b06
frontend/Inter Font License.txt 6e6410f2892d6181
frontend/index.html 3fd84d1179bb1170
frontend/npmrc 15f75ddd2ccf5181
frontend/package.json 646af82fcfb0768a
frontend/public/Inter-Medium.ttf 2e4695c2c1ca3505
frontend/public/bg-desktop.jpg 4731467e89cd68f1
frontend/public/bg-mobile.jpg 203e90fca2d480b4
frontend/public/style.css cd7cda01b6f7331e
frontend/public/typescript.svg f6ead1af17acc3f5
frontend/public/wails.png b3ee321dfb0a156c
frontend/src/main.ts c620169920347562
frontend/src/vite-env.d.ts 65996936fbb04291
frontend/tsconfig.json 99f02dbdf3396a95
frontend/vite.config.ts f103a9bbe6e3ec20
gitignore 88c720f2682f77a1
go.mod -
go.sum -
greetservice.go b56c06fc93302fc6
main.go e61a14e981e7ba7c
`,
	"install_vanilla-js": `README.md 6277847d0ae328e3
Taskfile.yml 7417a86e85ac7b06
frontend/Inter Font License.txt 6e6410f2892d6181
frontend/index.html fc63eb1028de4dcd
frontend/npmrc 15f75ddd2ccf5181
frontend/package.json 86a263ddf8be3c85
frontend/public/Inter-Medium.ttf 2e4695c2c1ca3505
frontend/public/bg-desktop.jpg 4731467e89cd68f1
frontend/public/bg-mobile.jpg 203e90fca2d480b4
frontend/public/javascript.svg 8dac53799104214c
frontend/public/style.css cd7cda01b6f7331e
frontend/public/wails.png b3ee321dfb0a156c
frontend/src/main.js 8da59d38e09d3c56
frontend/tsconfig.json c931564c24d7325b
frontend/vite.config.js f103a9bbe6e3ec20
gitignore 88c720f2682f77a1
go.mod -
go.sum -
greetservice.go b56c06fc93302fc6
main.go e61a14e981e7ba7c
`,
	"install_vue": `README.md 6277847d0ae328e3
Taskfile.yml 7417a86e85ac7b06
frontend/Inter Font License.txt 6e6410f2892d6181
frontend/README.md 10ab459c1316197d
frontend/index.html 2d5f3a07225a8a1a
frontend/npmrc 15f75ddd2ccf5181
frontend/package.json c73e5dc83b778e71
frontend/public/Inter-Medium.ttf 2e4695c2c1ca3505
frontend/public/bg-desktop.jpg 4731467e89cd68f1
frontend/public/bg-mobile.jpg 203e90fca2d480b4
frontend/public/style.css cd7cda01b6f7331e
frontend/public/vue.svg 5532db34f1c52841
frontend/public/wails.png b3ee321dfb0a156c
frontend/src/App.vue 4ad5094a4bdca037
frontend/src/components/HelloWorld.vue a6e1a0e06a279f78
frontend/src/main.ts 50cb9f18b1c71157
frontend/src/vite-env.d.ts 65996936fbb04291
frontend/tsconfig.json 1c5deb59fed26d07
frontend/vite.config.ts 000e02d7d52637e8
gitignore 88c720f2682f77a1
go.mod -
go.sum -
greetservice.go b56c06fc93302fc6
main.go e61a14e981e7ba7c
`,
	"install_vue-js": `README.md 6277847d0ae328e3
Taskfile.yml 7417a86e85ac7b06
frontend/Inter Font License.txt 6e6410f2892d6181
frontend/README.md 10ab459c1316197d
frontend/index.html 0323374add7afb4b
frontend/npmrc 15f75ddd2ccf5181
frontend/package.json 96b0aaa8d8921db2
frontend/public/Inter-Medium.ttf 2e4695c2c1ca3505
frontend/public/bg-desktop.jpg 4731467e89cd68f1
frontend/public/bg-mobile.jpg 203e90fca2d480b4
frontend/public/style.css cd7cda01b6f7331e
frontend/public/vue.svg 5532db34f1c52841
frontend/public/wails.png b3ee321dfb0a156c
frontend/src/App.vue 10e38230639e6305
frontend/src/components/HelloWorld.vue 127de4d3ecc3868c
frontend/src/main.js 50cb9f18b1c71157
frontend/src/vite-env.d.ts 65996936fbb04291
frontend/tsconfig.json 79bb35e20db44a56
frontend/vite.config.js 000e02d7d52637e8
gitignore 88c720f2682f77a1
go.mod -
go.sum -
greetservice.go b56c06fc93302fc6
main.go e61a14e981e7ba7c
`,
}
