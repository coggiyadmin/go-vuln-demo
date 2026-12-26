package main

import "os/exec"

func run() { exec.Command("/usr/bin/ls", "/tmp").Run() }
