# certgen

A CLI tool to generate base64-encoded TLS certificates. Certificates can be either **self-signed** or **signed by a custom CA**, with support for **PKCS#1** and **PKCS#8** private key formats. The Common Name is automatically added as a Subject Alternative Name (SAN).

## Features

- Generate RSA TLS certificates
- Optionally sign with a custom CA
- Supports PKCS#1 and PKCS#8 formats for CA private keys
- Adds Common Name as a Subject Alternative Name (SAN)
- Outputs base64-encoded certificate and private key

## Usage

### Self-signed certificate

```bash
./certgen --common-name=example.com --days-valid=1825
```

### CA-signed certificate

```bash
./certgen --common-name=example.com --days-valid=1825 --ca-crt=./ca.crt --ca-key=./ca.key --pkcs-format=pkcs8
```

## Parameters

| Flag            | Description                                                                 |
|-----------------|-----------------------------------------------------------------------------|
| `--common-name` | Common Name (CN) for the certificate. Also added as a SAN. Default: `example.com` |
| `--days-valid`  | Number of days the certificate is valid. Default: `1825`                    |
| `--ca-crt`      | Path to CA certificate file (optional). If omitted, a self-signed cert is generated |
| `--ca-key`      | Path to CA private key file (optional). Must be provided with `--ca-crt`    |
| `--pkcs-format` | Format of the CA private key: `pkcs1` or `pkcs8`. Default: `pkcs1`          |

## Notes

- If `--ca-crt` and `--ca-key` are not provided, the tool will generate a self-signed certificate.
- The Common Name is automatically included as a Subject Alternative Name (SAN) to ensure compatibility with modern TLS clients.

## Disclaimer  
This code was generated using Microsoft Copilot.
