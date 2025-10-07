package main

import (
    "crypto/rand"
    "crypto/rsa"
    "crypto/x509"
    "crypto/x509/pkix"
    "encoding/base64"
    "encoding/pem"
    "errors"
    "flag"
    "fmt"
    "io/ioutil"
    "math/big"
    "time"
)

func main() {
    // Define CLI flags
    commonName := flag.String("common-name", "example.com", "Common Name for the certificate")
    daysValid := flag.Int("days-valid", 1825, "Number of days the certificate is valid")
    caCrtPath := flag.String("ca-crt", "", "Path to CA certificate file (optional)")
    caKeyPath := flag.String("ca-key", "", "Path to CA private key file (optional)")
    pkcsFormat := flag.String("pkcs-format", "pkcs1", "Private key format: pkcs1 or pkcs8")

    flag.Parse()

    var caCrtPEM, caKeyPEM []byte
    var err error

    // Load CA certificate and key if provided
    if *caCrtPath != "" && *caKeyPath != "" {
        caCrtPEM, err = ioutil.ReadFile(*caCrtPath)
        if err != nil {
            panic(fmt.Errorf("Failed to read CA certificate: %w", err))
        }
        caKeyPEM, err = ioutil.ReadFile(*caKeyPath)
        if err != nil {
            panic(fmt.Errorf("Failed to read CA key: %w", err))
        }
    }

    // Generate certificate
    crtPEM, keyPEM, err := generateCert(*commonName, *daysValid, caCrtPEM, caKeyPEM, *pkcsFormat)
    if err != nil {
        panic(err)
    }

    // Output base64-encoded certificate and key
    fmt.Println("tls.crt:", base64.StdEncoding.EncodeToString(crtPEM))
    fmt.Println("tls.key:", base64.StdEncoding.EncodeToString(keyPEM))
}

func generateCert(commonName string, daysValid int, caCrtPEM, caKeyPEM []byte, pkcsFormat string) ([]byte, []byte, error) {
    // Generate private key
    priv, err := rsa.GenerateKey(rand.Reader, 2048)
    if err != nil {
        return nil, nil, err
    }

    // Create certificate template
    serialNumber, _ := rand.Int(rand.Reader, big.NewInt(1<<62))
    template := x509.Certificate{
        SerialNumber: serialNumber,
        Subject: pkix.Name{
            CommonName: commonName,
        },
        DNSNames:              []string{commonName}, // Add CN as SAN
        NotBefore:             time.Now(),
        NotAfter:              time.Now().AddDate(0, 0, daysValid),
        KeyUsage:              x509.KeyUsageDigitalSignature | x509.KeyUsageKeyEncipherment,
        ExtKeyUsage:           []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth},
        BasicConstraintsValid: true,
    }

    var certBytes []byte

    if len(caCrtPEM) > 0 && len(caKeyPEM) > 0 {
        // Parse CA certificate
        caBlock, _ := pem.Decode(caCrtPEM)
        if caBlock == nil {
            return nil, nil, errors.New("failed to decode CA certificate PEM")
        }
        caCrt, err := x509.ParseCertificate(caBlock.Bytes)
        if err != nil {
            return nil, nil, err
        }

        // Parse CA key
        keyBlock, _ := pem.Decode(caKeyPEM)
        if keyBlock == nil {
            return nil, nil, errors.New("failed to decode CA key PEM")
        }

        var caKey interface{}
        switch pkcsFormat {
        case "pkcs1":
            caKey, err = x509.ParsePKCS1PrivateKey(keyBlock.Bytes)
        case "pkcs8":
            caKey, err = x509.ParsePKCS8PrivateKey(keyBlock.Bytes)
        default:
            return nil, nil, fmt.Errorf("unsupported PKCS format: %s", pkcsFormat)
        }
        if err != nil {
            return nil, nil, err
        }

        rsaKey, ok := caKey.(*rsa.PrivateKey)
        if !ok {
            return nil, nil, errors.New("CA key is not an RSA private key")
        }

        // Create signed certificate
        certBytes, err = x509.CreateCertificate(rand.Reader, &template, caCrt, &priv.PublicKey, rsaKey)
        if err != nil {
            return nil, nil, err
        }
    } else {
        // Self-signed certificate
        certBytes, err = x509.CreateCertificate(rand.Reader, &template, &template, &priv.PublicKey, priv)
        if err != nil {
            return nil, nil, err
        }
    }

    // Encode certificate and key
    crtPEM := pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: certBytes})
    keyPEM := pem.EncodeToMemory(&pem.Block{Type: "RSA PRIVATE KEY", Bytes: x509.MarshalPKCS1PrivateKey(priv)})

    return crtPEM, keyPEM, nil
}
