package main

import "os"

func getLauncherURL() string {
	if u := os.Getenv("KF_LAUNCHER_URL"); u != "" {
		return u
	}
	return "https://laucher.vpsconexao.org"
}

func getSSOSecret() string {
	return os.Getenv("KF_SSO_SECRET")
}

func isSSOActive() bool {
	return getSSOSecret() != ""
}
