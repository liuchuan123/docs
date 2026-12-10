// Package openapisign implements the merchant OpenAPI signing rules shared by
// all white-label brands.
package openapisign

import (
	"bytes"
	"crypto"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"crypto/x509"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"encoding/pem"
	"errors"
	"fmt"
	"io"
	"sort"
	"strconv"
	"strings"
)

// CanonicalBody recursively flattens a JSON body as documented by the merchant OpenAPI:
// keys are sorted at each object level, nested keys have no parent prefix,
// arrays retain their input order, and null is omitted.
func CanonicalBody(body []byte) (string, error) {
	if len(body) == 0 {
		return "", nil
	}

	decoder := json.NewDecoder(bytes.NewReader(body))
	decoder.UseNumber() // Preserve the number token because numeric normalization is undocumented.

	var root any
	if err := decoder.Decode(&root); err != nil {
		return "", fmt.Errorf("decode JSON body: %w", err)
	}
	if err := ensureJSONEOF(decoder); err != nil {
		return "", err
	}

	parts := make([]string, 0)
	if err := flatten(root, &parts); err != nil {
		return "", err
	}
	return strings.Join(parts, "&"), nil
}

func BodyHash(body []byte) (string, error) {
	if len(body) == 0 {
		// The document explicitly says a GET request without a body keeps this line empty.
		return "", nil
	}
	canonical, err := CanonicalBody(body)
	if err != nil {
		return "", err
	}
	sum := sha256.Sum256([]byte(canonical))
	return hex.EncodeToString(sum[:]), nil
}

func SortedQuery(query map[string]string) string {
	keys := make([]string, 0, len(query))
	for key := range query {
		keys = append(keys, key)
	}
	sort.Strings(keys)

	parts := make([]string, 0, len(keys))
	for _, key := range keys {
		// The authentication document specifies key=value joining but does not
		// specify an escaping/URL-encoding algorithm. Keep the supplied text.
		parts = append(parts, key+"="+query[key])
	}
	return strings.Join(parts, "&")
}

// BuildCanonical builds the documented six-line signing text. uri is the
// request path only (for example /api/merchant/payment/create), without host
// or query string.
func BuildCanonical(method, uri string, query map[string]string, body []byte, timestamp int64, nonce string) (string, error) {
	bodyHash, err := BodyHash(body)
	if err != nil {
		return "", err
	}
	return strings.Join([]string{
		strings.ToUpper(method),
		uri,
		SortedQuery(query),
		bodyHash,
		strconv.FormatInt(timestamp, 10),
		nonce,
	}, "\n"), nil
}

// Sign calculates SHA256withRSA (RSASSA-PKCS1-v1_5 with SHA-256) and returns Base64.
func Sign(canonical string, privateKeyPEM []byte) (string, error) {
	privateKey, err := parsePrivateKey(privateKeyPEM)
	if err != nil {
		return "", err
	}
	digest := sha256.Sum256([]byte(canonical))
	signature, err := rsa.SignPKCS1v15(rand.Reader, privateKey, crypto.SHA256, digest[:])
	if err != nil {
		return "", fmt.Errorf("RSA sign: %w", err)
	}
	return base64.StdEncoding.EncodeToString(signature), nil
}

func flatten(node any, parts *[]string) error {
	switch value := node.(type) {
	case map[string]any:
		keys := make([]string, 0, len(value))
		for key := range value {
			keys = append(keys, key)
		}
		sort.Strings(keys)

		for _, key := range keys {
			child := value[key]
			if child == nil {
				continue
			}
			switch child.(type) {
			case map[string]any, []any:
				if err := flatten(child, parts); err != nil {
					return fmt.Errorf("field %q: %w", key, err)
				}
			default:
				text, err := scalarText(child)
				if err != nil {
					return fmt.Errorf("field %q: %w", key, err)
				}
				*parts = append(*parts, key+"="+text)
			}
		}
		return nil

	case []any:
		for index, item := range value {
			if item == nil {
				continue
			}
			switch item.(type) {
			case map[string]any:
				if err := flatten(item, parts); err != nil {
					return fmt.Errorf("array index %d: %w", index, err)
				}
			default:
				// The current OpenAPI rule only processes object elements in arrays.
				continue
			}
		}
		return nil

	default:
		return errors.New("JSON body root must be an object or array")
	}
}

func scalarText(value any) (string, error) {
	switch v := value.(type) {
	case string:
		return v, nil
	case json.Number:
		return v.String(), nil
	case bool:
		return strconv.FormatBool(v), nil
	default:
		return "", fmt.Errorf("unsupported JSON scalar type %T", value)
	}
}

func ensureJSONEOF(decoder *json.Decoder) error {
	var extra any
	err := decoder.Decode(&extra)
	if errors.Is(err, io.EOF) {
		return nil
	}
	if err == nil {
		return errors.New("JSON body contains more than one value")
	}
	return fmt.Errorf("decode trailing JSON data: %w", err)
}

func parsePrivateKey(privateKeyPEM []byte) (*rsa.PrivateKey, error) {
	block, _ := pem.Decode(privateKeyPEM)
	if block == nil {
		return nil, errors.New("invalid private key PEM")
	}
	if key, err := x509.ParsePKCS8PrivateKey(block.Bytes); err == nil {
		rsaKey, ok := key.(*rsa.PrivateKey)
		if !ok {
			return nil, errors.New("private key is not RSA")
		}
		return rsaKey, nil
	}
	if key, err := x509.ParsePKCS1PrivateKey(block.Bytes); err == nil {
		return key, nil
	}
	return nil, errors.New("unsupported RSA private key format; expected PKCS#8 or PKCS#1 PEM")
}
