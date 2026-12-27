// Package winservice runs the Windows install, its uninstall and its updates against the real
// Service Control Manager, and the WireSock install as SYSTEM, from WireSock's site, on a throwaway Windows machine as administrator (the CI's
// windows-latest): go test -tags e2e ./e2e/winservice/.
package winservice
