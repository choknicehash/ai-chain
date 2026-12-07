
package chain

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
)

const maxChainFileSize = 16 * 1024 * 1024

func (c *Chain) SaveToFile(filename string) error {
	if c == nil {
		return fmt.Errorf("cannot save nil chain")
	}
	if filename == "" {
		return fmt.Errorf("filename cannot be empty")
	}
	if err := c.Validate(); err != nil {
		return fmt.Errorf("cannot save invalid chain: %w", err)
	}

	data, err := json.MarshalIndent(c, "", "  ")
	if err != nil {
		return fmt.Errorf("cannot encode chain: %w", err)
	}

	dir := filepath.Dir(filename)
	base := filepath.Base(filename)

	tmp, err := os.CreateTemp(dir, "."+base+".tmp-*")
	if err != nil {
		return fmt.Errorf("cannot create temporary chain file: %w", err)
	}

	tmpName := tmp.Name()
	defer os.Remove(tmpName)

	if err := tmp.Chmod(0600); err != nil {
		tmp.Close()
		return fmt.Errorf("cannot set chain file permissions: %w", err)
	}

	if _, err := tmp.Write(data); err != nil {
		tmp.Close()
		return fmt.Errorf("cannot write temporary chain file: %w", err)
	}

	if err := tmp.Sync(); err != nil {
		tmp.Close()
		return fmt.Errorf("cannot sync temporary chain file: %w", err)
	}

	if err := tmp.Close(); err != nil {
		return fmt.Errorf("cannot close temporary chain file: %w", err)
	}

	if err := os.Rename(tmpName, filename); err != nil {
		return fmt.Errorf("cannot replace chain file: %w", err)
	}

	return nil
}

func LoadFromFile(filename string) (*Chain, error) {
	if filename == "" {
		return nil, fmt.Errorf("filename cannot be empty")
	}

	info, err := os.Lstat(filename)
	if err != nil {
		return nil, fmt.Errorf("cannot inspect chain file: %w", err)
	}

	if info.Mode()&os.ModeSymlink != 0 {
		return nil, fmt.Errorf("symbolic links are not allowed")
	}

	if !info.Mode().IsRegular() {
		return nil, fmt.Errorf("chain file must be a regular file")
	}

	if info.Size() > maxChainFileSize {
		return nil, fmt.Errorf("chain file exceeds maximum size")
	}

	file, err := os.Open(filename)
	if err != nil {
		return nil, fmt.Errorf("cannot open chain file: %w", err)
	}
	defer file.Close()

	openedInfo, err := file.Stat()
	if err != nil {
		return nil, fmt.Errorf("cannot inspect opened chain file: %w", err)
	}

	if !openedInfo.Mode().IsRegular() || !os.SameFile(info, openedInfo) {
		return nil, fmt.Errorf("chain file changed or is not a regular file")
	}

	data, err := io.ReadAll(io.LimitReader(file, maxChainFileSize+1))
	if err != nil {
		return nil, fmt.Errorf("cannot read chain file: %w", err)
	}

	if len(data) > maxChainFileSize {
		return nil, fmt.Errorf("chain file exceeds maximum size")
	}

	if err := rejectDuplicateJSONKeys(data); err != nil {
		return nil, fmt.Errorf("invalid chain JSON: %w", err)
	}

	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.DisallowUnknownFields()

	var blockchain Chain
	if err := decoder.Decode(&blockchain); err != nil {
		return nil, fmt.Errorf("cannot decode chain file: %w", err)
	}

	var extra interface{}
	if err := decoder.Decode(&extra); err != io.EOF {
		if err == nil {
			return nil, fmt.Errorf("unexpected trailing JSON data")
		}
		return nil, fmt.Errorf("invalid trailing data: %w", err)
	}

	if err := blockchain.Validate(); err != nil {
		return nil, fmt.Errorf("loaded chain is invalid: %w", err)
	}

	return &blockchain, nil
}

func rejectDuplicateChainJSONKeys(data []byte) error {
	decoder := json.NewDecoder(bytes.NewReader(data))

	if err := consumeJSONValue(decoder); err != nil {
		return err
	}

	if _, err := decoder.Token(); err != io.EOF {
		if err == nil {
			return fmt.Errorf("unexpected trailing JSON data")
		}
		return err
	}

	return nil
}

func consumeJSONValue(decoder *json.Decoder) error {
	token, err := decoder.Token()
	if err != nil {
		return err
	}

	delim, ok := token.(json.Delim)
	if !ok {
		return nil
	}

	switch delim {
	case '{':
		seen := make(map[string]struct{})

		for decoder.More() {
			keyToken, err := decoder.Token()
			if err != nil {
				return err
			}

			key, ok := keyToken.(string)
			if !ok {
				return fmt.Errorf("invalid JSON object key")
			}

			if _, exists := seen[key]; exists {
				return fmt.Errorf("duplicate JSON key %q", key)
			}
			seen[key] = struct{}{}

			if err := consumeJSONValue(decoder); err != nil {
				return err
			}
		}

		end, err := decoder.Token()
		if err != nil {
			return err
		}
		if end != json.Delim('}') {
			return fmt.Errorf("invalid JSON object")
		}

	case '[':
		for decoder.More() {
			if err := consumeJSONValue(decoder); err != nil {
				return err
			}
		}

		end, err := decoder.Token()
		if err != nil {
			return err
		}
		if end != json.Delim(']') {
			return fmt.Errorf("invalid JSON array")
		}

	default:
		return fmt.Errorf("unexpected JSON delimiter")
	}

	return nil
}
