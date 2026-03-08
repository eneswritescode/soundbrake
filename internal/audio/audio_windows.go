//go:build windows

package audio

import (
	"fmt"
	"os/exec"
	"strconv"
	"strings"
	"syscall"
)

// GetVolume returns the current system master output volume as a percentage (0–100).
func GetVolume() (int, error) {
	// Correct COM chain:
	//   MMDeviceEnumerator → IMMDeviceEnumerator::GetDefaultAudioEndpoint → IMMDevice
	//   IMMDevice::Activate(IAudioEndpointVolume IID) → IAudioEndpointVolume
	//   IAudioEndpointVolume::GetMasterVolumeLevelScalar → float 0..1
	const script = `
Add-Type -TypeDefinition @'
using System;
using System.Runtime.InteropServices;

[ComImport, Guid("BCDE0395-E52F-467C-8E3D-C4579291692E"), ClassInterface(ClassInterfaceType.None)]
class MMDeviceEnumeratorCom {}

[ComImport, Guid("A95664D2-9614-4F35-A746-DE8DB63617E6"), InterfaceType(ComInterfaceType.InterfaceIsIUnknown)]
interface IMMDeviceEnumerator {
    void NotImpl_EnumAudioEndpoints();
    int GetDefaultAudioEndpoint(int dataFlow, int role, out IMMDevice ppDevice);
}

[ComImport, Guid("D666063F-1587-4E43-81F1-B948E807363F"), InterfaceType(ComInterfaceType.InterfaceIsIUnknown)]
interface IMMDevice {
    int Activate(ref Guid iid, int dwClsCtx, IntPtr pActivationParams,
                 [MarshalAs(UnmanagedType.IUnknown)] out object ppInterface);
}

[ComImport, Guid("5CDF2C82-841E-4546-9722-0CF74078229A"), InterfaceType(ComInterfaceType.InterfaceIsIUnknown)]
interface IAudioEndpointVolume {
    // vtable (after IUnknown): the real positions matter for COM dispatch
    void _1();  // 0 RegisterControlChangeNotify
    void _2();  // 1 UnregisterControlChangeNotify
    void _3();  // 2 GetChannelCount
    void _4();  // 3 SetMasterVolumeLevel (dB)
    int SetMasterVolumeLevelScalar(float level, IntPtr ctx);  // 4
    void _6();  // 5 GetMasterVolumeLevel (dB)
    int GetMasterVolumeLevelScalar(out float level);          // 6
}

public static class SoundBrakeAudio {
    static readonly Guid IID_IAudioEndpointVolume =
        new Guid("5CDF2C82-841E-4546-9722-0CF74078229A");

    public static int GetVolume() {
        var enumerator = (IMMDeviceEnumerator)new MMDeviceEnumeratorCom();
        IMMDevice device;
        enumerator.GetDefaultAudioEndpoint(0, 1, out device);  // eRender=0, eMultimedia=1
        object volObj;
        var iid = IID_IAudioEndpointVolume;
        device.Activate(ref iid, 23, IntPtr.Zero, out volObj);  // CLSCTX_ALL=23
        var ep = (IAudioEndpointVolume)volObj;
        float level;
        ep.GetMasterVolumeLevelScalar(out level);
        return (int)Math.Round(level * 100);
    }

    public static void SetVolume(float v) {
        var enumerator = (IMMDeviceEnumerator)new MMDeviceEnumeratorCom();
        IMMDevice device;
        enumerator.GetDefaultAudioEndpoint(0, 1, out device);
        object volObj;
        var iid = IID_IAudioEndpointVolume;
        device.Activate(ref iid, 23, IntPtr.Zero, out volObj);
        ((IAudioEndpointVolume)volObj).SetMasterVolumeLevelScalar(v, IntPtr.Zero);
    }
}
'@ -ErrorAction SilentlyContinue
try { Write-Output ([SoundBrakeAudio]::GetVolume()) } catch { Write-Output 50 }
`
	out, err := runPS(script)
	if err != nil {
		return 50, fmt.Errorf("audio.GetVolume: %w", err)
	}
	v, err := strconv.Atoi(strings.TrimSpace(out))
	if err != nil {
		return 50, nil
	}
	return v, nil
}

// SetVolume sets the system master output volume to percent (0–100).
func SetVolume(percent int) error {
	if percent < 0 {
		percent = 0
	}
	if percent > 100 {
		percent = 100
	}
	frac := fmt.Sprintf("%.4f", float64(percent)/100.0)
	script := fmt.Sprintf(`
Add-Type -TypeDefinition @'
using System;
using System.Runtime.InteropServices;

[ComImport, Guid("BCDE0395-E52F-467C-8E3D-C4579291692E"), ClassInterface(ClassInterfaceType.None)]
class MMDeviceEnumeratorCom2 {}

[ComImport, Guid("A95664D2-9614-4F35-A746-DE8DB63617E6"), InterfaceType(ComInterfaceType.InterfaceIsIUnknown)]
interface IMMDeviceEnumerator2 {
    void NotImpl_EnumAudioEndpoints();
    int GetDefaultAudioEndpoint(int dataFlow, int role, out IMMDevice2 ppDevice);
}

[ComImport, Guid("D666063F-1587-4E43-81F1-B948E807363F"), InterfaceType(ComInterfaceType.InterfaceIsIUnknown)]
interface IMMDevice2 {
    int Activate(ref Guid iid, int dwClsCtx, IntPtr pActivationParams,
                 [MarshalAs(UnmanagedType.IUnknown)] out object ppInterface);
}

[ComImport, Guid("5CDF2C82-841E-4546-9722-0CF74078229A"), InterfaceType(ComInterfaceType.InterfaceIsIUnknown)]
interface IAudioEndpointVolume2 {
    void _1();  // 0 RegisterControlChangeNotify
    void _2();  // 1 UnregisterControlChangeNotify
    void _3();  // 2 GetChannelCount
    void _4();  // 3 SetMasterVolumeLevel (dB)
    int SetMasterVolumeLevelScalar(float level, IntPtr ctx);  // 4
}

public static class SoundBrakeSet {
    static readonly Guid IID = new Guid("5CDF2C82-841E-4546-9722-0CF74078229A");
    public static void SetVolume(float v) {
        var enumerator = (IMMDeviceEnumerator2)new MMDeviceEnumeratorCom2();
        IMMDevice2 device;
        enumerator.GetDefaultAudioEndpoint(0, 1, out device);
        object volObj;
        var iid = IID;
        device.Activate(ref iid, 23, IntPtr.Zero, out volObj);
        ((IAudioEndpointVolume2)volObj).SetMasterVolumeLevelScalar(v, IntPtr.Zero);
    }
}
'@ -ErrorAction SilentlyContinue
try { [SoundBrakeSet]::SetVolume(%s) } catch {}
`, frac)
	_, err := runPS(script)
	return err
}

// GetAudioInfo returns the current master volume and whether audio is actively
// rendering (peak meter > 0.001). Both values are read in a single PowerShell
// call so no extra process is spawned compared to GetVolume alone.
func GetAudioInfo() (vol int, active bool, err error) {
	const script = `
Add-Type -TypeDefinition @'
using System;
using System.Runtime.InteropServices;

[ComImport, Guid("BCDE0395-E52F-467C-8E3D-C4579291692E"), ClassInterface(ClassInterfaceType.None)]
class SBAI_MMDevEnum {}

[ComImport, Guid("A95664D2-9614-4F35-A746-DE8DB63617E6"), InterfaceType(ComInterfaceType.InterfaceIsIUnknown)]
interface SBAI_IMMDeviceEnum {
    void _Stub();
    int GetDefaultAudioEndpoint(int dataFlow, int role, out SBAI_IMMDevice ppDevice);
}

[ComImport, Guid("D666063F-1587-4E43-81F1-B948E807363F"), InterfaceType(ComInterfaceType.InterfaceIsIUnknown)]
interface SBAI_IMMDevice {
    int Activate(ref Guid iid, int dwClsCtx, IntPtr p,
                 [MarshalAs(UnmanagedType.IUnknown)] out object ppInterface);
}

[ComImport, Guid("5CDF2C82-841E-4546-9722-0CF74078229A"), InterfaceType(ComInterfaceType.InterfaceIsIUnknown)]
interface SBAI_IAudioEndpointVolume {
    void _1(); void _2(); void _3(); void _4();
    int SetMasterVolumeLevelScalar(float level, IntPtr ctx);
    void _6();
    int GetMasterVolumeLevelScalar(out float level);
}

[ComImport, Guid("C02216F6-8C67-4B5B-9D00-D008E73E0064"), InterfaceType(ComInterfaceType.InterfaceIsIUnknown)]
interface SBAI_IAudioMeter {
    int GetPeakValue(out float pfPeak);
}

public static class SBAudioInfo {
    static readonly Guid IID_Vol   = new Guid("5CDF2C82-841E-4546-9722-0CF74078229A");
    static readonly Guid IID_Meter = new Guid("C02216F6-8C67-4B5B-9D00-D008E73E0064");
    public static string GetInfo() {
        var en = (SBAI_IMMDeviceEnum)new SBAI_MMDevEnum();
        SBAI_IMMDevice dev;
        en.GetDefaultAudioEndpoint(0, 1, out dev);
        object volObj; var iidV = IID_Vol;
        dev.Activate(ref iidV, 23, IntPtr.Zero, out volObj);
        float level;
        ((SBAI_IAudioEndpointVolume)volObj).GetMasterVolumeLevelScalar(out level);
        int vol = (int)Math.Round(level * 100);
        object meterObj; var iidM = IID_Meter;
        dev.Activate(ref iidM, 23, IntPtr.Zero, out meterObj);
        float peak;
        ((SBAI_IAudioMeter)meterObj).GetPeakValue(out peak);
        // Multiply by 1000 to avoid locale-dependent decimal formatting
        int peakMilli = (int)(peak * 1000);
        return vol + " " + peakMilli;
    }
}
'@ -ErrorAction SilentlyContinue
try { Write-Output ([SBAudioInfo]::GetInfo()) } catch { Write-Output "50 0" }
`
	out, err := runPS(script)
	if err != nil {
		return 50, true, fmt.Errorf("audio.GetAudioInfo: %w", err)
	}
	parts := strings.Fields(out)
	if len(parts) < 2 {
		return 50, true, nil
	}
	v, _ := strconv.Atoi(parts[0])
	peakMilli, _ := strconv.Atoi(parts[1])
	// threshold: peak > 0.001 → audio is actively rendering
	return v, peakMilli > 1, nil
}

func runPS(script string) (string, error) {
	cmd := exec.Command("powershell", "-NoProfile", "-NonInteractive", "-WindowStyle", "Hidden", "-Command", script)
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true}
	out, err := cmd.Output()
	return strings.TrimSpace(string(out)), err
}
