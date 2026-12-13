package compositor

import "github.com/henriquepw/lazypad/internal/proc"

type Mango struct{}

func (Mango) Enable(output string) error {
	// Reapply monitor rules before enabling an output. Mango can retain a stale
	// disabled state after a TV disconnects or changes power state, and an
	// enable_monitor dispatch alone may then succeed without activating it.
	if err := proc.Run("mmsg", "dispatch", "reload_config"); err != nil {
		return err
	}
	return proc.Run("mmsg", "dispatch", "enable_monitor,"+output)
}

func (Mango) Disable(output string) error {
	return proc.Run("mmsg", "dispatch", "disable_monitor,"+output)
}

func (Mango) CreateVirtual(output string) error {
	return proc.Run("mmsg", "dispatch", "create_virtual_output,"+output)
}

func (Mango) DestroyVirtual() error {
	return proc.Run("mmsg", "dispatch", "destroy_all_virtual_output")
}

func (Mango) Focus(output string) error {
	return proc.Run("mmsg", "dispatch", "focusmon,"+output)
}
