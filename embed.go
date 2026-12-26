// Package site holds the files the site shows about itself. It sits in the root because go:embed cannot reach parent directories.
package site

import "embed"

// Sources has the same files as ROOT_FILES and ROOT_DIRS in app/workbench/server.ts.
//
//go:embed all:.github all:app all:cmd all:internal all:public
//go:embed .dockerignore .gitignore .yarnrc.yml Dockerfile embed.go go.mod Jenkinsfile next.config.ts package.json ReadMe.md tsconfig.json
var Sources embed.FS
