package main

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

// The pinned tree also pins the ggml submodule.
const qwenRevision = "16bb5afcd06311031c72a8488f8d59660dc2fb46"

// This llama.cpp revision uses the same ggml API as the pinned TTS tree.
const llamaRevision = "0badc06ab53a8eb96e01242b92ec1365c4465a2a"

func runCommand(name string, args ...string) error {
	cmd := exec.Command(name, args...)
	cmd.Stdout, cmd.Stderr = os.Stdout, os.Stderr
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("%s: %w", cmd, err)
	}
	return nil
}

func buildQwen(target string) error {
	root, err := filepath.Abs("third_party")
	if err != nil {
		return err
	}
	src := filepath.Join(root, "qwen3-tts.cpp")
	llama := filepath.Join(root, "llama.cpp")
	if err := checkout(src, "https://github.com/Danmoreng/qwen3-tts.cpp.git", qwenRevision); err != nil {
		return err
	}
	if err := checkout(llama, "https://github.com/ggml-org/llama.cpp.git", llamaRevision); err != nil {
		return err
	}
	if err := runCommand("git", "-C", src, "submodule", "update", "--init", "--depth=1", "ggml"); err != nil {
		return err
	}
	build := func(abi string, flags ...string) error {
		out := filepath.Join(root, "sherpa-onnx", abi)
		if err := os.MkdirAll(out, 0755); err != nil {
			return err
		}
		dir := filepath.Join(root, "qwen-build", abi)
		args := []string{"-S", "tools/fetchsherpa/qwen", "-B", dir, "-DCMAKE_BUILD_TYPE=MinSizeRel", "-DQWEN_SRC=" + src, "-DLLAMA_SRC=" + llama, "-DOUTPUT_DIR=" + out}
		if err := runCommand("cmake", append(args, flags...)...); err != nil {
			return err
		}
		return runCommand("cmake", "--build", dir, "--target", "sonora_qwen", "--parallel", "4")
	}
	switch target {
	case "android":
		ndk := os.Getenv("ANDROID_NDK_ROOT")
		if ndk == "" {
			ndk = os.Getenv("ANDROID_NDK_HOME")
		}
		if ndk == "" {
			return fmt.Errorf("set ANDROID_NDK_ROOT to build Qwen3-TTS")
		}
		for _, abi := range []string{"arm64-v8a", "armeabi-v7a", "x86_64"} {
			if err := build(filepath.Join(target, abi),
				"-DCMAKE_TOOLCHAIN_FILE="+filepath.Join(ndk, "build", "cmake", "android.toolchain.cmake"),
				"-DANDROID_PLATFORM=android-26", "-DANDROID_STL=c++_static", "-DANDROID_ABI="+abi,
			); err != nil {
				return err
			}
		}
		return nil
	case "ios":
		return build("ios-arm64", "-DCMAKE_SYSTEM_NAME=iOS", "-DCMAKE_OSX_SYSROOT=iphoneos",
			"-DCMAKE_OSX_ARCHITECTURES=arm64", "-DCMAKE_OSX_DEPLOYMENT_TARGET=15.0")
	default:
		return build("linux-x64")
	}
}

func checkout(src, url, revision string) error {
	if err := runCommand("git", "init", "-q", src); err != nil {
		return err
	}
	head, _ := exec.Command("git", "-C", src, "rev-parse", "HEAD").Output()
	if strings.TrimSpace(string(head)) != revision {
		if err := runCommand("git", "-C", src, "fetch", "--depth=1", url, revision); err != nil {
			return err
		}
		if err := runCommand("git", "-C", src, "checkout", "--detach", revision); err != nil {
			return err
		}
	}
	return nil
}
