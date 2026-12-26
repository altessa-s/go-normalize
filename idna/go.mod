module github.com/altessa-s/go-normalize/idna

go 1.27.0

toolchain go1.27.5

require (
	github.com/altessa-s/go-normalize v0.2.1
	golang.org/x/net v0.65.0
)

require golang.org/x/text v0.45.0 // indirect

replace github.com/altessa-s/go-normalize => ../
