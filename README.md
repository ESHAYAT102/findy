# findy

`findy` checks a curated list of public profile URLs for a username and prints the ones that exist.

## Usage

```bash
findy [username]
```

Example:

```bash
findy eshayat
```

Output:

```text
Instagram: https://www.instagram.com/eshayat
GitHub: https://github.com/eshayat
```

## Build

```bash
go build -o findy .
```

## Install

```bash
curl -fsSL https://raw.githubusercontent.com/ESHAYAT102/findy/main/scripts/install.sh | sh
```
