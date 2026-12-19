package main

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
)

const version = "0.2.0"

func installSkills(storage string) (string, error) {
	root := filepath.Join(storage, "Builtins", version)
	base := filepath.Join(root, "skills")
	for _, dir := range []string{storage, filepath.Dir(root), root, base} {
		if err := os.MkdirAll(dir, 0700); err != nil {
			return "", err
		}
		if info, err := os.Lstat(dir); err != nil || !info.IsDir() {
			return "", fmt.Errorf("invalid application directory %s", dir)
		}
	}
	return base, fs.WalkDir(resources, "bundle/Builtins", func(name string, e fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if e.IsDir() {
			return nil
		}
		if e.Name() != "SKILL.md" {
			return errors.New("unexpected bundled file")
		}
		data, err := resources.ReadFile(name)
		if err != nil {
			return err
		}
		dir := filepath.Join(base, filepath.Base(filepath.Dir(name)))
		if err = os.MkdirAll(dir, 0700); err != nil {
			return err
		}
		if info, err := os.Lstat(dir); err != nil || !info.IsDir() {
			return fmt.Errorf("invalid skill directory %s", dir)
		}
		dst := filepath.Join(dir, e.Name())
		if info, err := os.Lstat(dst); err == nil {
			if !info.Mode().IsRegular() || info.Size() != int64(len(data)) {
				return fmt.Errorf("bundled skill changed: %s", dst)
			}
			current, err := os.ReadFile(dst)
			if err != nil || string(data) != string(current) {
				return fmt.Errorf("bundled skill changed: %s", dst)
			}
			return nil
		}
		tmp, err := os.CreateTemp(dir, ".install-")
		if err != nil {
			return err
		}
		defer os.Remove(tmp.Name())
		if _, err = tmp.Write(data); err != nil {
			tmp.Close()
			return err
		}
		if err = tmp.Close(); err != nil {
			return err
		}
		return os.Rename(tmp.Name(), dst)
	})
}
