//go:build linux || darwin || windows

package browser

func Open(url string) error {
	cmd := command(url)
	if err := cmd.Start(); err != nil {
		return err
	}

	go func() {
		_ = cmd.Wait()
	}()

	return nil
}
