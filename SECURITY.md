# Security policy

## Deployment boundary

WebClip is designed for a trusted private network or for deployment behind authentication supplied by a reverse proxy. The application itself does not currently authenticate users. Treat all clipboard content and uploaded artifacts as readable and writable by anyone who can reach the service.

Never commit a real runtime configuration, `.env` file, data directory, reverse-proxy credential, or machine-specific deployment note. The repository ignore rules cover the conventional local filenames, but operators remain responsible for secrets stored elsewhere.

## Updates

Release binaries verify downloaded archives using the SHA-256 checksum file attached to the same GitHub Release. Binary automatic updates are disabled by default. Container deployments should update by pulling a new immutable image rather than enabling binary replacement inside a container.

## Reporting a vulnerability

Use GitHub's private vulnerability reporting feature when it is enabled for the repository. Do not include clipboard data, credentials, or other sensitive deployment information in a public issue.
