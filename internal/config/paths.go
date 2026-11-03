package config

import "os/exec"

// lookPath 在 PATH 里找可执行文件。单独抽出来是为了测试时可以替换。
var lookPath = exec.LookPath
