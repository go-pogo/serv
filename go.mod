module github.com/go-pogo/serv

go 1.25

// cors subpackage was not working properly, do not use it
retract v0.6.0

require (
	github.com/felixge/httpsnoop v1.1.0
	github.com/go-pogo/easytls v0.1.5
	github.com/go-pogo/errors v0.13.0-rc1
	github.com/go-pogo/rawconv v0.6.5
	github.com/stretchr/testify v1.12.1
)

require (
	go.yaml.in/yaml/v3 v3.0.6 // indirect
	golang.org/x/xerrors v0.0.0-20240903120638-7835f813f4da // indirect
)
