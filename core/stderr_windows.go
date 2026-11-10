package core

// quiet does nothing: on Windows, a write to a closed pipe fails, and
// that is all.
func quiet() {}
