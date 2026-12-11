//go:build !windows

package updater

// hold_file does nothing outside Windows: there the update is unpacked as
// soon as it is checked, by the user who could change it anyway, and no
// step runs with more rights than the app has.
func hold_file(string) (release func(), err error) {
	return func() {}, nil
}
