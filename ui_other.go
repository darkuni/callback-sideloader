//go:build !darwin

package main

// runUI opens the page and keeps the app running until it is told to quit.
func runUI(open, _ func()) {
	open()
	select {}
}
