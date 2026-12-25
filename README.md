# findy

`findy` checks a curated list of public profile URLs for a username and prints the ones that exist.

## Before you start

- **A match is not proof of identity.** Different people use the same username on
  different sites. Do not treat a list of results as one person's accounts.
- Look up your own usernames, or those of people who have agreed to it. Do not use
  results to track, contact, or expose anyone.
- Each lookup sends the username to every site on the list. Avoid saving results
  you do not need.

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

```powershell
irm https://raw.githubusercontent.com/ESHAYAT102/findy/main/scripts/install.ps1 | iex
```

## Uninstall

```bash
curl -fsSL https://raw.githubusercontent.com/ESHAYAT102/findy/main/scripts/uninstall.sh | sh
```

```powershell
irm https://raw.githubusercontent.com/ESHAYAT102/findy/main/scripts/uninstall.ps1 | iex
```
