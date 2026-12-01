# webpa-common

[![Build Status](https://github.com/rdkcentral/webpa-common/actions/workflows/ci.yml/badge.svg)](https://github.com/rdkcentral/webpa-common/actions/workflows/ci.yml)
[![Go Report Card](https://goreportcard.com/badge/github.com/rdkcentral/webpa-common)](https://goreportcard.com/report/github.com/rdkcentral/webpa-common)
[![Apache V2 License](http://img.shields.io/badge/license-Apache%20V2-blue.svg)](https://github.com/rdkcentral/webpa-common/blob/main/LICENSE)
[![GitHub Release](https://img.shields.io/github/release/rdkcentral/webpa-common.svg)](https://github.com/rdkcentral/webpa-common/releases)
[![GoDoc](https://pkg.go.dev/badge/github.com/rdkcentral/webpa-common)](https://pkg.go.dev/github.com/rdkcentral/webpa-common)

> [!NOTE]
> This repository moved from [xmidt-org/webpa-common](https://github.com/xmidt-org/webpa-common).
> The Go module path is now `github.com/rdkcentral/webpa-common`. To migrate, change
> imports of `github.com/xmidt-org/webpa-common` to `github.com/rdkcentral/webpa-common`.

## Table of Contents

- [Code of Conduct](#code-of-conduct)
- [Environment Requirements](#environment-requirements)
- [Testing The Library](#testing-the-library)
- [Contributing](#contributing)

## Code of Conduct

This project and everyone participating in it are governed by the [XMiDT Code Of Conduct](https://xmidt.io/code_of_conduct/). 
By participating, you agree to this Code.

## Environment Requirements

  - Go with version >= 1.12 https://golang.org/dl/

## Testing the Library

To run the tests, `git clone` the repository, then from within the repo directory run:
  ```
  go test ./... -race -coverprofile=coverage.txt
  ```

## Contributing

Refer to [CONTRIBUTING.md](CONTRIBUTING.md).  
