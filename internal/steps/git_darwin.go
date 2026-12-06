package steps

import (
	"fmt"
	"path/filepath"

	"github.com/sikzyo/4k1/internal/dir"
	"github.com/sikzyo/4k1/internal/input"
	"github.com/sikzyo/4k1/internal/shell"
)

func git() error {
	err := valisateGit()
	if err == nil {
		return nil
	}

	err = installGit()
	if err != nil {
		return err
	}

	err = configGit()
	if err != nil {
		return err
	}

	return nil
}

func valisateGit() error {
	err := shell.RunCommand(false, "brew", "list", "--version", "git")
	if err != nil {
		return fmt.Errorf("error al validar git: %w", err)
	}

	return nil
}

func installGit() error {
	err := shell.RunCommand(true, "brew", "install", "git")
	if err != nil {
		return fmt.Errorf("error al instalar git: %w", err)
	}

	return nil
}

func configGit() error {
	err := setGitUser()
	if err != nil {
		return fmt.Errorf("error al configurar nombre en git: %w", err)
	}

	err = setGitEmail()
	if err != nil {
		return fmt.Errorf("error al configurar email en git: %w", err)
	}

	err = setDefaultBranch()
	if err != nil {
		return fmt.Errorf("error al configurar la rama por defecto: %w", err)
	}

	err = setSignCommits()
	if err != nil {
		return fmt.Errorf("error al configurar la firma: %w", err)
	}

	return nil
}

func setGitUser() error {
	var err error
	userName, err = input.GetInput()
	if err != nil {
		return fmt.Errorf("no se puede obtener el input: %w", err)
	}

	err = shell.RunCommand(true, "git", "config", "--global", "user.name", userName)
	if err != nil {
		return fmt.Errorf("no se puede configurar el nombre: %w", err)
	}

	return nil
}

func setGitEmail() error {
	var err error

	userEmail, err = input.GetInput()
	if err != nil {
		return fmt.Errorf("no se puede obtener el input: %w", err)
	}

	err = shell.RunCommand(true, "git", "config", "--global", "user.email", userEmail)
	if err != nil {
		return fmt.Errorf("no se puede configurar el email: %w", err)
	}

	return nil
}

func setDefaultBranch() error {
	err := shell.RunCommand(true, "git", "config", "--global", "init.defaultBranch", "main")
	if err != nil {
		return fmt.Errorf("no se puede configurar la rama principal: %w", err)
	}

	return nil
}

func setSignCommits() error {
	sshFile := filepath.Join(dir.HomeDir, ".ssh", "github.pub")

	err := shell.RunCommand(true, "git", "config", "--global", "gpg.format", "ssh")
	if err != nil {
		return fmt.Errorf("no se puede configurar la firma por ssh: %w", err)
	}

	err = shell.RunCommand(true, "git", "config", "--global", "user.signingkey", sshFile)
	if err != nil {
		return fmt.Errorf("no se pudo asignar la clave ssh: %w", err)
	}

	err = shell.RunCommand(true, "git", "config", "--global", "commit.gpgsign", "true")
	if err != nil {
		return fmt.Errorf("no se pudo activar la firma de los commits: %w", err)
	}

	err = shell.RunCommand(true, "git", "config", "--global", "tag.gpgsign", "true")
	if err != nil {
		return fmt.Errorf("no se pudo activar la firma de los tags: %w", err)
	}

	return nil
}
