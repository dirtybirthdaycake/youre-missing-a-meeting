//go:build windows

package singleinstance

import (
	"fmt"
	"os"
)

// The real mutex is shared by every process in the login session, and go
// test runs packages in parallel: the headless tests hold it while they
// run. This package's tests use a mutex of their own.
func init() {
	mutex_name = fmt.Sprintf(`Local\com.dirtybirthdaycake.ymm.instance.test.%d`, os.Getpid())
	supervisor_mutex_name = fmt.Sprintf(`Local\com.dirtybirthdaycake.ymm.supervisor.test.%d`, os.Getpid())
}
