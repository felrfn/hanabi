package main

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"strings"
	"time"

	"golang.org/x/term"

	"github.com/felrfn/hanabi/internal/config"
	"github.com/felrfn/hanabi/pkg/auth"
	"github.com/felrfn/hanabi/pkg/sqlite"
)

func runAdmin(args []string) error {
	if len(args) == 0 {
		fmt.Println("Usage: hanabi admin reset-password [--username <name>] [config flags]")
		return nil
	}
	switch args[0] {
	case "reset-password":
		return runAdminResetPassword(args[1:])
	default:
		return fmt.Errorf("unknown admin command %q", args[0])
	}
}

func runAdminResetPassword(args []string) error {
	username, rest, err := extractFlag(args, "username")
	if err != nil {
		return err
	}
	cfg, err := config.Load(rest, os.Getenv, "")
	if err != nil {
		return err
	}
	if _, err := os.Stat(cfg.DatabasePath); err != nil {
		return errors.New("database not found; complete setup first")
	}
	store, err := sqlite.Open(cfg.DatabasePath)
	if err != nil {
		return err
	}
	defer store.Close()
	ctx := context.Background()
	var adminId, workspaceId, adminUsername string
	if username == "" {
		admin, err := store.FirstAdmin(ctx)
		if err != nil {
			if errors.Is(err, sqlite.ErrNotFound) {
				return errors.New("no admin found; complete setup first")
			}
			return err
		}
		adminId, workspaceId, adminUsername = admin.ID, admin.WorkspaceID, admin.Username
	} else {
		admin, err := store.AdminByUsername(ctx, strings.TrimSpace(username))
		if err != nil {
			if errors.Is(err, sqlite.ErrNotFound) {
				return fmt.Errorf("admin %q not found", username)
			}
			return err
		}
		adminId, workspaceId, adminUsername = admin.ID, admin.WorkspaceID, admin.Username
	}
	password, confirm, err := readPasswordPair(os.Stdin, os.Stderr)
	if err != nil {
		return err
	}
	if password != confirm {
		return errors.New("passwords do not match")
	}
	hash, err := auth.HashPassword(password)
	if err != nil {
		return err
	}
	if err := store.UpdateAdminPassword(ctx, adminId, hash, time.Now()); err != nil {
		return err
	}
	if err := store.LogActivity(ctx, workspaceId, adminUsername, "admin.password_reset_cli", "admin", adminId, nil); err != nil {
		return err
	}
	fmt.Printf("password updated for %s\n", adminUsername)
	return nil
}

func readPasswordPair(reader io.Reader, out io.Writer) (string, string, error) {
	if file, ok := reader.(*os.File); ok && term.IsTerminal(int(file.Fd())) {
		first, err := readTerminalPassword(file, out, "New password: ")
		if err != nil {
			return "", "", err
		}
		second, err := readTerminalPassword(file, out, "Confirm password: ")
		if err != nil {
			return "", "", err
		}
		return first, second, nil
	}
	buffered := bufio.NewReader(reader)
	first, err := buffered.ReadString('\n')
	if err != nil && !errors.Is(err, io.EOF) {
		return "", "", err
	}
	second, err := buffered.ReadString('\n')
	if err != nil && !errors.Is(err, io.EOF) {
		return "", "", err
	}
	return strings.TrimRight(first, "\r\n"), strings.TrimRight(second, "\r\n"), nil
}

func readTerminalPassword(file *os.File, out io.Writer, prompt string) (string, error) {
	fmt.Fprint(out, prompt)
	data, err := term.ReadPassword(int(file.Fd()))
	fmt.Fprintln(out)
	if err != nil {
		return "", err
	}
	return string(data), nil
}
