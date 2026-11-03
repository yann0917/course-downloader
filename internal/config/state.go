package config

import (
	"encoding/json"
	"os"
	"path/filepath"

	"github.com/egoist/mygo"
)

// windowStateStore 把窗口的位置和大小记在配置目录里。
//
// MyGo 默认把窗口状态写在自己那个用户数据目录下的 window-state.json，
// 那个目录按应用名字命名，跟配置文件不是一个地方。
// 应用的数据都在一处比较好管理，所以这里自己存。
type windowStateStore struct{}

// WindowStateStore 返回窗口状态的存储。
func WindowStateStore() mygo.WindowStateStore {
	return windowStateStore{}
}

// stateFile 是窗口状态文件。
func stateFile() string {
	return filepath.Join(Dir(), "window-state.json")
}

// LoadWindowStates 读出上次保存的窗口状态。
func (windowStateStore) LoadWindowStates() (map[string]mygo.WindowState, error) {
	data, err := os.ReadFile(stateFile())
	if err != nil {
		return nil, err
	}
	var states map[string]mygo.WindowState
	if err := json.Unmarshal(data, &states); err != nil {
		return nil, err
	}
	return states, nil
}

// SaveWindowStates 存下窗口状态。
func (windowStateStore) SaveWindowStates(states map[string]mygo.WindowState) error {
	data, err := json.MarshalIndent(states, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(stateFile(), data, 0o600)
}
