//go:build windows && (amd64 || arm64)

package audio

import (
	"errors"
	"runtime"
	"syscall"
	"time"
	"unsafe"
)

// Windows device enumeration and selection, on the same COM interfaces the
// output backend already uses. Everything here runs on a thread locked to
// the goroutine that calls it, in COM's multithreaded apartment, as the
// output's own thread does.

var (
	procCoUninitialize   = ole32.NewProc("CoUninitialize")
	procPropVariantClear = ole32.NewProc("PropVariantClear")

	iidIPropertyStore = guid{0x886d8eeb, 0x8cf2, 0x4446, [8]byte{0x8d, 0x02, 0xcd, 0xba, 0x1d, 0xbd, 0xcf, 0x99}}
	pkeyFriendlyName  = propertyKey{
		fmtid: guid{0xa45c254e, 0xdf1c, 0x4efd, [8]byte{0x80, 0x20, 0x67, 0xd1, 0x46, 0xa8, 0x50, 0xe0}},
		pid:   14,
	}
)

type propertyKey struct {
	fmtid guid
	pid   uint32
}

const (
	deviceStateActive = 0x1
	stgmRead          = 0
	vtLPWSTR          = 31
	// devErrNotFound is what GetDevice gives for an ID no device has.
	devErrNotFound = 0x80070490
)

// setOutputDevice checks the device asked for is one this machine has, so
// that a stale ID in the settings is reported rather than silently ignored.
func setOutputDevice(id string) error {
	if id == "" {
		return nil
	}
	devs, err := Devices()
	if err != nil {
		return err
	}
	for _, d := range devs {
		if d.ID == id {
			return nil
		}
	}
	return errors.New("audio: no output device with that ID")
}

// wakeOutputForDevice nudges the output to open again, so that a device
// picked while music plays is heard at once rather than at the next song.
func wakeOutputForDevice() { wakeOutput() }

// Devices lists the outputs that can be played to, the system's default
// first. It returns only devices that are present and enabled.
func Devices() ([]Device, error) {
	type result struct {
		devices []Device
		err     error
	}
	ch := make(chan result, 1)
	go func() {
		runtime.LockOSThread()
		defer runtime.UnlockOSThread()
		if hr, _, _ := procCoInitializeEx.Call(0, coinitMultithreaded); failed(hr) {
			ch <- result{nil, hresult("CoInitializeEx", hr)}
			return
		}
		defer procCoUninitialize.Call()
		devices, err := listDevices()
		ch <- result{devices, err}
	}()
	r := <-ch
	return r.devices, r.err
}

// listDevices enumerates the active render endpoints. The caller has COM
// initialized on its thread.
func listDevices() ([]Device, error) {
	enum, err := newEnumerator()
	if err != nil {
		return nil, err
	}
	defer release(enum)

	defaultID, _ := defaultID(enum)

	var collection uintptr
	// 3 = EnumAudioEndpoints
	if hr := comCall(enum, 3, eRender, deviceStateActive, uintptr(unsafe.Pointer(&collection))); failed(hr) {
		return nil, hresult("IMMDeviceEnumerator.EnumAudioEndpoints", hr)
	}
	defer release(collection)

	var count uint32
	// 3 = IMMDeviceCollection.GetCount
	if hr := comCall(collection, 3, uintptr(unsafe.Pointer(&count))); failed(hr) {
		return nil, hresult("IMMDeviceCollection.GetCount", hr)
	}
	devices := make([]Device, 0, count)
	for i := uint32(0); i < count; i++ {
		var dev uintptr
		// 4 = IMMDeviceCollection.Item
		if hr := comCall(collection, 4, uintptr(i), uintptr(unsafe.Pointer(&dev))); failed(hr) {
			continue
		}
		d, ok := describe(dev)
		release(dev)
		if !ok {
			continue
		}
		d.Default = d.ID != "" && d.ID == defaultID
		devices = append(devices, d)
	}
	// The default first, as Settings shows it, and as asking for nothing
	// means it.
	for i, d := range devices {
		if d.Default {
			devices[0], devices[i] = devices[i], devices[0]
			break
		}
	}
	return devices, nil
}

// describe reads a device's ID and name.
func describe(dev uintptr) (Device, bool) {
	id, err := deviceID(dev)
	if err != nil {
		return Device{}, false
	}
	var state uint32
	// 6 = IMMDevice.GetState
	if hr := comCall(dev, 6, uintptr(unsafe.Pointer(&state))); failed(hr) {
		state = 0
	}
	return Device{ID: id, Name: deviceName(dev), Active: state&deviceStateActive != 0}, true
}

// deviceID reads the endpoint ID of a device.
func deviceID(dev uintptr) (string, error) {
	var p *uint16
	// 5 = IMMDevice.GetId
	if hr := comCall(dev, 5, uintptr(unsafe.Pointer(&p))); failed(hr) {
		return "", hresult("IMMDevice.GetId", hr)
	}
	defer procCoTaskMemFree.Call(uintptr(unsafe.Pointer(p)))
	n := 0
	for *(*uint16)(unsafe.Add(unsafe.Pointer(p), n*2)) != 0 {
		n++
	}
	return syscall.UTF16ToString(unsafe.Slice(p, n)), nil
}

// deviceName reads the friendly name of a device, as Settings shows it, or
// "" when the device has none.
func deviceName(dev uintptr) string {
	var store uintptr
	// 4 = IMMDevice.OpenPropertyStore
	if hr := comCall(dev, 4, stgmRead, uintptr(unsafe.Pointer(&store))); failed(hr) {
		return ""
	}
	defer release(store)
	// A PROPVARIANT is 24 bytes on 64-bit: a 2-byte type, 6 of padding, and
	// 8 for the value.
	var pv [24]byte
	// 5 = IPropertyStore.GetValue
	if hr := comCall(store, 5, uintptr(unsafe.Pointer(&pkeyFriendlyName)), uintptr(unsafe.Pointer(&pv[0]))); failed(hr) {
		return ""
	}
	defer procPropVariantClear.Call(uintptr(unsafe.Pointer(&pv[0])))
	if *(*uint16)(unsafe.Pointer(&pv[0])) != vtLPWSTR {
		return ""
	}
	p := *(*unsafe.Pointer)(unsafe.Pointer(&pv[8]))
	if p == nil {
		return ""
	}
	return syscall.UTF16ToString(unsafe.Slice((*uint16)(p), 256))
}

// newEnumerator makes the device enumerator, which every call here starts
// from. The caller has COM initialized on its thread.
func newEnumerator() (uintptr, error) {
	var enum uintptr
	if hr, _, _ := procCoCreateInstance.Call(uintptr(unsafe.Pointer(&clsidMMDeviceEnumerator)), 0, clsctxAll,
		uintptr(unsafe.Pointer(&iidIMMDeviceEnumerator)), uintptr(unsafe.Pointer(&enum))); failed(hr) {
		return 0, hresult("CoCreateInstance(MMDeviceEnumerator)", hr)
	}
	return enum, nil
}

// deviceByID opens the device with this ID. It reports devErrNotFound when
// the machine no longer has it, as after a USB device is unplugged.
func deviceByID(enum uintptr, id string) (uintptr, error) {
	p, err := syscall.UTF16PtrFromString(id)
	if err != nil {
		return 0, err
	}
	var dev uintptr
	// 5 = IMMDeviceEnumerator.GetDevice
	if hr := comCall(enum, 5, uintptr(unsafe.Pointer(p)), uintptr(unsafe.Pointer(&dev))); failed(hr) {
		if uint32(hr) == devErrNotFound {
			return 0, errDeviceGone
		}
		return 0, hresult("IMMDeviceEnumerator.GetDevice", hr)
	}
	return dev, nil
}

var errDeviceGone = errors.New("audio: the output device is gone")

// devicePresent reports whether a device is still there and enabled, which
// is how an unplugged USB output is noticed while it is pinned.
func devicePresent(enum uintptr, id string) bool {
	dev, err := deviceByID(enum, id)
	if err != nil {
		return false
	}
	defer release(dev)
	var state uint32
	// 6 = IMMDevice.GetState
	if hr := comCall(dev, 6, uintptr(unsafe.Pointer(&state))); failed(hr) {
		return false
	}
	return state&deviceStateActive != 0
}

// mixFormat reads the format the endpoint renders at, and its own latency.
// WASAPI converts what a client writes to this, which is why the numbers
// here can differ from the ones the client asked for.
func mixFormat(client uintptr) (Format, time.Duration) {
	var f Format
	var latency uint64
	// 5 = IAudioClient.GetStreamLatency, in 100 ns units.
	if hr := comCall(client, 5, uintptr(unsafe.Pointer(&latency))); !failed(hr) {
		f.Latency = time.Duration(latency) * 100 * time.Nanosecond
	}
	var wfx uintptr
	// 8 = IAudioClient.GetMixFormat
	if hr := comCall(client, 8, uintptr(unsafe.Pointer(&wfx))); failed(hr) || wfx == 0 {
		return f, f.Latency
	}
	defer procCoTaskMemFree.Call(wfx)
	f.Channels = int(*(*uint16)(native(wfx + 2)))
	f.Rate = int(*(*uint32)(native(wfx + 4)))
	f.Bits = int(*(*uint16)(native(wfx + 14)))
	tag := *(*uint16)(native(wfx))
	switch tag {
	case 0x0003: // WAVE_FORMAT_IEEE_FLOAT
		f.Float = true
	case waveFormatExtensibleTag:
		// The subformat says which it is: 3 is float, 1 is PCM.
		if sub := *(*guid)(native(wfx + 24)); sub.data1 == 0x00000003 {
			f.Float = true
		}
	}
	return f, f.Latency
}
