---
layout: default
title: Privacy policy
description: How nbxcli handles credentials, API tokens, saved profiles, and the data it sends to your NetBox servers.
permalink: /privacy.html
---

# nbxcli privacy policy

**Effective date:** December 31, 2026

This policy covers the `nbxcli` command-line application, published by John Blesener ("the publisher") for Windows, macOS, and Linux. It describes version 1.6.0 and later, however you installed it.

<div class="callout">
nbxcli has no telemetry, analytics, advertising, crash reporting, or update checks, and the publisher operates no service that receives your data. nbxcli stores data on your device and exchanges data with the NetBox servers you configure.
</div>

## Data nbxcli handles

| Data | How it is used | Where nbxcli saves it |
| --- | --- | --- |
| NetBox username and password | Sent to your NetBox server during `auth login` to create an API token | Not saved |
| NetBox API token | Authenticates requests to your NetBox server | Operating-system credential store |
| Profile name, server URL, token version, NetBox token ID, and current profile selection | Selects and connects to your server and manages its token | Local profile file |
| SHA-256 certificate thumbprint, if you choose to trust a certificate | Verifies later connections to that server | Local profile file |
| Resource names, record IDs, searches, filters, and JSON data you supply | Sent to your NetBox server to run your command | Not saved |
| Records returned by NetBox | Written to your terminal or wherever you redirect output | Not saved |

NetBox records and the data you supply can contain personal information, depending on what your organization keeps in NetBox.

## Credentials and tokens

Your password is read from an interactive prompt that does not display it. nbxcli uses your username and password to request a token and does not write either to disk.

The token is saved under the service name `nbxcli` and your profile name in:

- **Windows:** Credential Manager, as a generic credential named `nbxcli:PROFILE`
- **macOS:** Keychain
- **Linux:** the login collection of your Secret Service provider, such as GNOME Keyring

The operating system or credential provider controls how that store is protected, backed up, and synchronized. The `auth token show` command writes a token to standard output when you ask for it.

## Saved profiles

Profiles are saved in `config.json`, which does not contain passwords, usernames, or tokens. Its default location is:

- **Windows:** `%AppData%\nbxcli\config.json`
- **macOS:** `~/Library/Application Support/nbxcli/config.json`
- **Linux:** `$XDG_CONFIG_HOME/nbxcli/config.json`, or `~/.config/nbxcli/config.json`

Device backups or roaming user profiles, if you or your organization use them, may copy this file elsewhere.

## Data sent to configured servers

nbxcli contacts the server whose URL you enter, and only when you run a command that needs it. It sends the credentials or token, resource requests, and data described above. As with any network connection, the server can also see your IP address and standard request information.

- **HTTPS and HTTP:** HTTPS encrypts data in transit. If you configure an `http://` URL, credentials, tokens, and data are sent without encryption. Use HTTPS.
- **Certificates:** if certificate verification fails during login, nbxcli makes a separate connection to read the server's certificate, without sending credentials, and asks before trusting it.
- **Redirects:** versions after 1.6.0 refuse redirects to a different scheme, host, or port, so your credentials and data are not forwarded to another server. Version 1.6.0 follows such redirects, and some cause request data, including the username and password submitted at login, to be sent to the redirect destination. Upgrade, or configure the final URL of a server you trust.
- **Proxies:** nbxcli honors the standard `HTTP_PROXY`, `HTTPS_PROXY`, and `NO_PROXY` environment variables, so requests may pass through a proxy you or your organization configured.

The operator of each NetBox server controls the data it receives, including its logs, retention, and access. Contact that operator about data held there.

## Logs and diagnostics

nbxcli does not create log files or send diagnostics to anyone. Results and errors are written to your terminal. Error messages can include server URLs, search or filter values, file paths, and messages returned by NetBox.

Your shell, terminal, or CI system may separately record commands and output, including `--data` values, filters, and the output of `auth token show`. Those records are controlled by you or that system's operator.

## Retention and deletion

Saved profiles and tokens remain on your device until you remove them. **Uninstalling nbxcli does not delete them.** Before uninstalling, use one of these commands for each profile:

| Command | Local profile and token | Token on the NetBox server |
| --- | --- | --- |
| `nbxcli auth token revoke --profile NAME` | Deleted | Deleted (v2 tokens only) |
| `nbxcli auth profile remove NAME` | Deleted | **Remains valid** until it expires or is deleted in NetBox |

Logging in again to an existing profile replaces the local token but leaves the earlier token on the server. `auth token rotate` replaces a v2 token and deletes the earlier one from the server. Delete v1 tokens and any other leftover tokens in NetBox itself.

After the last profile is removed, `config.json` remains without any profiles; you can delete the `nbxcli` configuration directory. If you have already uninstalled nbxcli, delete that directory and the `nbxcli` entries in your credential store manually.

## Sharing

The publisher does not receive, sell, or share the data nbxcli handles, and so holds no nbxcli user data to access, correct, or delete.

Services you use around nbxcli have their own privacy practices. These include GitHub, which hosts the source code, downloads, issues, and this website, and package managers such as Windows Package Manager, Homebrew, and Go. Anything you post in a GitHub issue is public.

## Changes and contact

Changes to this policy are published at this address with a new effective date. Earlier versions are available in the [revision history]({{ site.repository }}/commits/main/docs/privacy.md).

For privacy questions, [open a GitHub issue]({{ site.repository }}/issues). Do not include passwords, tokens, or confidential NetBox data.
