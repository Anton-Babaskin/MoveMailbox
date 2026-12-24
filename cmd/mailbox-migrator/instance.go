package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/Anton-Babaskin/MoveMailbox/internal/api"
	"github.com/Anton-Babaskin/MoveMailbox/internal/filelock"
	"github.com/Anton-Babaskin/MoveMailbox/internal/migrator"
)

// The first start of imapsync may take a minute; see checkImapsync.
const ownerStartupTimeout = 75 * time.Second

// historyClaim is held while this process owns the local history file. The
// address file beside it tells a second start where the owner is listening.
type historyClaim struct {
	lock    *os.File
	address string
}

func ownerAddressFile(databasePath string) string { return databasePath + ".address" }

func claimHistory(databasePath string) (*historyClaim, error) {
	absolute, err := filepath.Abs(databasePath)
	if err != nil {
		return nil, err
	}
	if err := os.MkdirAll(filepath.Dir(absolute), 0o700); err != nil {
		return nil, err
	}
	lock, err := filelock.Acquire(absolute + ".lock")
	if err != nil {
		return nil, err
	}
	claim := &historyClaim{lock: lock, address: ownerAddressFile(absolute)}
	// An address left by a crash belongs to nobody now.
	if err := os.Remove(claim.address); err != nil && !errors.Is(err, os.ErrNotExist) {
		_ = lock.Close()
		return nil, err
	}
	return claim, nil
}

func (claim *historyClaim) announce(url string) {
	if claim != nil {
		_ = os.WriteFile(claim.address, []byte(url), 0o600)
	}
}

func (claim *historyClaim) release() {
	_ = os.Remove(claim.address)
	_ = claim.lock.Close()
}

// waitForOwner returns the address of the process that owns the history file. It
// never falls back to a second copy: an owner that cannot be reached is an error.
func waitForOwner(databasePath, engineName string, limit time.Duration) (string, error) {
	absolute, err := filepath.Abs(databasePath)
	if err != nil {
		return "", err
	}
	for deadline := time.Now().Add(limit); ; time.Sleep(100 * time.Millisecond) {
		if data, err := os.ReadFile(ownerAddressFile(absolute)); err == nil {
			address := string(data)
			parsed, err := url.Parse(address)
			if err == nil && parsed.Scheme == "http" && isLoopbackAddress(parsed.Host) {
				if instance, found := findInstance(address); found {
					return address, reusable(instance, address, engineName)
				}
			}
		}
		if time.Now().After(deadline) {
			return "", errors.New("другая копия уже использует файл истории, но не отвечает; закройте её и повторите запуск")
		}
	}
}

type runningInstance struct {
	Product   string `json:"product"`
	Status    string `json:"status"`
	Engine    string `json:"engine"`
	Execution string `json:"execution"`
	Available bool   `json:"available"`
}

func findInstance(baseURL string) (runningInstance, bool) {
	client := &http.Client{Timeout: 1200 * time.Millisecond}
	response, err := client.Get(strings.TrimRight(baseURL, "/") + "/api/health")
	if err != nil {
		return runningInstance{}, false
	}
	defer response.Body.Close()
	var instance runningInstance
	if response.StatusCode != http.StatusOK || json.NewDecoder(io.LimitReader(response.Body, 16*1024)).Decode(&instance) != nil {
		return runningInstance{}, false
	}
	return instance, instance.Product == api.ProductID || instance.Product == api.LegacyProductID
}

// reusable explains why a running instance must not be opened instead of the
// requested one. Opening another mode would show a simulated transfer as a real
// one or start a real one unexpectedly; an unknown mode is treated the same.
func reusable(instance runningInstance, address, engineName string) error {
	if engineName == "" || instance.Engine != engineName || instance.Execution != "in-process" || instance.Status != "ok" {
		return fmt.Errorf("%s уже запущен по адресу %s в другом режиме (%s), а запрошен %s; закройте его и повторите запуск",
			api.ProductName, address, modeName(instance.Engine), modeName(engineName))
	}
	// It may run without a usable imapsync, for example after --open=false.
	if !instance.Available {
		return fmt.Errorf("%s уже запущен по адресу %s, но imapsync в нём не готов; закройте его и повторите запуск", api.ProductName, address)
	}
	return nil
}

func modeName(engine string) string {
	switch engine {
	case "demo": // reported by a running preview release
		return "демо, почта не переносится"
	case (migrator.ImapsyncEngine{}).Name():
		return "настоящий перенос"
	case "":
		return "серверный или неизвестный"
	default:
		return engine
	}
}
