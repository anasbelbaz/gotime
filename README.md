# gotime

Convert between Unix timestamps and human-readable dates.

## Install

```sh
go install ./...
```

Or build a local binary:

```sh
go build -o gotime .
```

## Usage

```sh
gotime             # now
gotime 1700000000  # ts -> date
gotime -u 1700000000
```

## License

MIT
