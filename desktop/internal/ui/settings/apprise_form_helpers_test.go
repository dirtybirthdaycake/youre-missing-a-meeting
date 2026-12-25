package settings

// reset_apprise_catalog forgets the loaded catalog; tests use it.
func reset_apprise_catalog() {
	apprise_cache.mu.Lock()
	defer apprise_cache.mu.Unlock()
	apprise_cache.done, apprise_cache.cat, apprise_cache.err = false, nil, nil
}
