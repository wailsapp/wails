package application

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"encoding/base64"
	"errors"
	"os"
	"path/filepath"
	"sync"
	"sync/atomic"

	"encoding/json"
)

var alreadyRunningError = errors.New("application is already running")

// errSessionBusUnavailable wraps a failed connection to the session bus that the Linux lock needs; the app runs
// without single instance rather than exiting.
var errSessionBusUnavailable = errors.New("no D-Bus session bus")
var secondInstanceBuffer = make(chan string, 1)
var once sync.Once

// secondInstanceTarget is the manager the shared listener hands launches to, read per message so a manager
// created after a failed one receives them under its own key and callback.
var secondInstanceTarget atomic.Pointer[singleInstanceManager]

// SecondInstanceData contains information about the second instance launch
type SecondInstanceData struct {
	Args           []string          `json:"args"`
	WorkingDir     string            `json:"workingDir"`
	AdditionalData map[string]string `json:"additionalData,omitempty"`
}

// SingleInstanceOptions defines options for single instance functionality
type SingleInstanceOptions struct {
	// UniqueID is used to identify the application instance
	// This should be unique per application, e.g. "com.myapp.myapplication"
	UniqueID string

	// OnSecondInstanceLaunch is called when a second instance of the application is launched
	// The callback receives data about the second instance launch
	OnSecondInstanceLaunch func(data SecondInstanceData)

	// AdditionalData allows passing custom data from second instance to first
	AdditionalData map[string]string

	// ExitCode is the exit code to use when the second instance exits
	ExitCode int

	// EncryptionKey is a 32-byte key used for encrypting instance communication
	// If not provided (zero array), data will be sent unencrypted
	EncryptionKey [32]byte
}

// platformLock is the interface that platform-specific lock implementations must implement
type platformLock interface {
	// acquire attempts to acquire the lock
	acquire(uniqueID string) error
	// release releases the lock and cleans up resources
	release()
	// notify sends data to the first instance
	notify(data string) error
}

// singleInstanceManager handles the single instance functionality
type singleInstanceManager struct {
	options *SingleInstanceOptions
	lock    platformLock
	app     *App
}

func newSingleInstanceManager(app *App, options *SingleInstanceOptions) (*singleInstanceManager, error) {
	if options == nil {
		return nil, nil
	}

	manager := &singleInstanceManager{
		options: options,
		app:     app,
	}

	secondInstanceTarget.Store(manager)
	once.Do(func() { go listenForSecondInstances() })

	// Create platform-specific lock
	lock, err := newPlatformLock(manager)
	if err != nil {
		secondInstanceTarget.CompareAndSwap(manager, nil)
		return nil, err
	}

	manager.lock = lock

	// Try to acquire the lock
	err = lock.acquire(options.UniqueID)
	if err != nil {
		secondInstanceTarget.CompareAndSwap(manager, nil)
		return manager, err
	}

	return manager, nil
}

func listenForSecondInstances() {
	defer handlePanic()
	var zeroKey [32]byte
	for encryptedData := range secondInstanceBuffer {
		manager := secondInstanceTarget.Load()
		if manager == nil {
			continue
		}
		jsonData := []byte(encryptedData)
		if manager.options.EncryptionKey != zeroKey {
			var err error
			if jsonData, err = decrypt(manager.options.EncryptionKey, encryptedData); err != nil {
				continue // Skip invalid data
			}
		}
		var secondInstanceData SecondInstanceData
		if err := json.Unmarshal(jsonData, &secondInstanceData); err == nil && manager.options.OnSecondInstanceLaunch != nil {
			manager.options.OnSecondInstanceLaunch(secondInstanceData)
		}
	}
}

func (m *singleInstanceManager) cleanup() {
	if m == nil || m.lock == nil {
		return
	}
	m.lock.release()
}

// encrypt encrypts data using AES-256-GCM
func encrypt(key [32]byte, plaintext []byte) (string, error) {
	block, err := aes.NewCipher(key[:])
	if err != nil {
		return "", err
	}

	nonce := make([]byte, 12)
	if _, err := rand.Read(nonce); err != nil {
		return "", err
	}

	aesgcm, err := cipher.NewGCM(block)
	if err != nil {
		return "", err
	}

	ciphertext := aesgcm.Seal(nil, nonce, plaintext, nil)
	encrypted := append(nonce, ciphertext...)
	return base64.StdEncoding.EncodeToString(encrypted), nil
}

// decrypt decrypts data using AES-256-GCM
func decrypt(key [32]byte, encrypted string) ([]byte, error) {
	data, err := base64.StdEncoding.DecodeString(encrypted)
	if err != nil {
		return nil, err
	}

	if len(data) < 12 {
		return nil, errors.New("invalid encrypted data")
	}

	block, err := aes.NewCipher(key[:])
	if err != nil {
		return nil, err
	}

	aesgcm, err := cipher.NewGCM(block)
	if err != nil {
		return nil, err
	}

	nonce := data[:12]
	ciphertext := data[12:]

	return aesgcm.Open(nil, nonce, ciphertext, nil)
}

// launchURLCapture reads the URL a second instance was launched with. It is a
// variable so tests can replace it: on macOS captureLaunchURL runs an AppKit
// event loop, which must happen on the main thread and so cannot run inside
// `go test`.
var launchURLCapture = captureLaunchURL

// notifyFirstInstance sends data to the first instance of the application
func (m *singleInstanceManager) notifyFirstInstance() error {
	args := os.Args
	// On macOS, URL-scheme launches deliver the URL via NSAppleEventManager
	// (kAEGetURL), not via argv.  Capture it here before we exit so the first
	// instance receives the URL in SecondInstanceData.Args — matching the
	// Windows/Linux behaviour where the URL is already in argv.
	if url := launchURLCapture(); url != "" {
		args = append(args, url)
	}
	data := SecondInstanceData{
		Args:           args,
		WorkingDir:     getCurrentWorkingDir(),
		AdditionalData: m.options.AdditionalData,
	}

	serialized, err := json.Marshal(data)
	if err != nil {
		return err
	}

	// Check if encryption key is non-zero
	var zeroKey [32]byte
	if m.options.EncryptionKey != zeroKey {
		encrypted, err := encrypt(m.options.EncryptionKey, serialized)
		if err != nil {
			return err
		}
		return m.lock.notify(encrypted)
	}

	return m.lock.notify(string(serialized))
}

func getCurrentWorkingDir() string {
	dir, err := os.Getwd()
	if err != nil {
		return ""
	}
	return dir
}

// getLockPath returns the path to the lock file for Unix systems
func getLockPath(uniqueID string) string {
	// Use system temp directory
	tmpDir := os.TempDir()
	lockFileName := uniqueID + ".lock"
	return filepath.Join(tmpDir, lockFileName)
}
