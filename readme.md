# Lan-Scanner

A lightweight cross-platform network utility written in Go.

## Features

* View network interfaces
* Display IPv4 and IPv6 addresses
* Show MAC addresses
* View the local ARP cache
* Display the system routing table
* Perform DNS lookups
* Export interface information to JSON

## Requirements

* Go 1.22 or newer

## Build

```bash
go build -o lan-scanner
```

Windows:

```bash
go build -o lan-scanner.exe
```

## Usage

```bash
go run .
```

DNS lookup example:

```bash
go run . example.com
```

## License

MIT
