package main

// set_mute installs a mute and writes it. The engine is muted before this
// runs, so the mute is installed even when the file cannot be written; the
// next save writes it. It waits for the disk: the UI goroutine calls mute
// and runs persist in the background instead.
func (st *settings_store) set_mute(idx int, muted bool) error {
	if !st.mute(idx, muted) {
		return nil
	}
	return st.persist()
}
