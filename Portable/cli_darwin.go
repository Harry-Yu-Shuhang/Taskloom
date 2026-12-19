package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"syscall"
)

// Use the same lstat fields as SkillService.Link in Sources/Skills.swift.
// A recreated symlink can have the same target and a different birth time.
func linkIdentity(_ string, info os.FileInfo) (string, error) {
	stat := info.Sys().(*syscall.Stat_t)
	return appleIdentity(stat.Ino, stat.Birthtimespec.Sec, stat.Birthtimespec.Nsec), nil
}

func appleIdentity(inode uint64, seconds, fraction int64) string {
	return fmt.Sprintf("%d:%d:%d", inode, seconds, fraction)
}

type appleLink struct {
	Target   string  `json:"target"`
	Inode    *uint64 `json:"inode"`
	Seconds  *int64  `json:"birthSeconds"`
	Fraction *int64  `json:"birthFraction"`
}

func (l managedLink) MarshalJSON() ([]byte, error) {
	var inode uint64
	var sec, nsec int64
	if _, err := fmt.Sscanf(l.Identity, "%d:%d:%d", &inode, &sec, &nsec); err != nil {
		return nil, err
	}
	return json.Marshal(appleLink{l.Target, &inode, &sec, &nsec})
}

func (l *managedLink) UnmarshalJSON(data []byte) error {
	var link appleLink
	if err := json.Unmarshal(data, &link); err != nil {
		return err
	}
	if link.Target == "" || link.Inode == nil || link.Seconds == nil || link.Fraction == nil {
		return errors.New("invalid Taskloom link record")
	}
	*l = managedLink{link.Target, appleIdentity(*link.Inode, *link.Seconds, *link.Fraction)}
	return nil
}
