package main

import (
	"flag"
	"reflect"
	"testing"
)

func TestChrysoberylProfileMatchesAlexandriteMemoryABI(t *testing.T) {
	chrysoberyl, err := getCPUProfile("Chrysoberyl")
	if err != nil {
		t.Fatal(err)
	}
	alexandrite := cpuProfiles["alexandrite"]

	got := []interface{}{chrysoberyl.ROMSize, chrysoberyl.RAMSize, chrysoberyl.PointerWidth, chrysoberyl.StackAlign, chrysoberyl.StackPointerOffset, chrysoberyl.RegCount, chrysoberyl.RegWidth, chrysoberyl.RuntimeName}
	want := []interface{}{alexandrite.ROMSize, alexandrite.RAMSize, alexandrite.PointerWidth, alexandrite.StackAlign, alexandrite.StackPointerOffset, alexandrite.RegCount, alexandrite.RegWidth, alexandrite.RuntimeName}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("Chrysoberyl ABI = %#v, want Alexandrite ABI %#v", got, want)
	}
	if chrysoberyl.BlueprintName != "IYOKAN-BLUEPRINT-CHRYSOBERYL" {
		t.Fatalf("Chrysoberyl blueprint = %q", chrysoberyl.BlueprintName)
	}
	if !chrysoberyl.InitializationOnlyReset {
		t.Fatal("Chrysoberyl must skip runtime reset evaluation")
	}
}

func TestCAHPProfilesUseFullSizeMemory(t *testing.T) {
	for _, name := range []string{"ruby", "pearl"} {
		profile := cpuProfiles[name]
		if profile.ROMSize != 4*1024 {
			t.Errorf("%s ROM size = %d, want 4096", name, profile.ROMSize)
		}
		if profile.RAMSize != 1024 {
			t.Errorf("%s RAM size = %d, want 1024", name, profile.RAMSize)
		}
		if profile.StackPointerOffset != profile.RAMSize-2 {
			t.Errorf("%s stack pointer slot = %d, want %d", name, profile.StackPointerOffset, profile.RAMSize-2)
		}
	}
}

func TestInitializationOnlyResetArgument(t *testing.T) {
	base := []string{"plain"}
	got := addResetMode(append([]string{}, base...), cpuProfiles["chrysoberyl"])
	want := []string{"plain", "--skip-reset"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("Chrysoberyl reset arguments = %#v, want %#v", got, want)
	}

	got = addResetMode(append([]string{}, base...), cpuProfiles["alexandrite"])
	if !reflect.DeepEqual(got, base) {
		t.Fatalf("Alexandrite reset arguments = %#v, want %#v", got, base)
	}
}

func TestBackendFlagDefaultsToTangor(t *testing.T) {
	fs := flag.NewFlagSet("backend-default", flag.ContinueOnError)
	backend := addBackendFlag(fs)
	if err := fs.Parse(nil); err != nil {
		t.Fatal(err)
	}
	if *backend != "tangor" {
		t.Fatalf("default backend = %q, want tangor", *backend)
	}
}

func TestSelectBackend(t *testing.T) {
	previous := evaluatorBackend
	t.Cleanup(func() { evaluatorBackend = previous })

	for _, name := range []string{"tangor", "iyokan", "IYOKAN"} {
		if err := selectBackend(name); err != nil {
			t.Fatalf("selectBackend(%q): %v", name, err)
		}
	}
	if evaluatorBackend != "iyokan" {
		t.Fatalf("selected backend = %q, want iyokan", evaluatorBackend)
	}
	if err := selectBackend("unknown"); err == nil {
		t.Fatal("selectBackend accepted an unknown backend")
	}
}

func TestDefaultTuttiKeyPath(t *testing.T) {
	if got := defaultTuttiKeyPath("bootstrapping.key"); got != "bootstrapping.key.tutti" {
		t.Fatalf("defaultTuttiKeyPath = %q, want bootstrapping.key.tutti", got)
	}
}

func TestBuildTangorRamEnv(t *testing.T) {
	previous := evaluatorBackend
	t.Cleanup(func() { evaluatorBackend = previous })

	evaluatorBackend = "tangor"
	env, err := buildTangorRamEnv(tangorRamOptions{
		RamBackend: "GPU_TUTTI",
		TuttiKey:   "/tmp/eval.key.tutti",
	})
	if err != nil {
		t.Fatalf("buildTangorRamEnv: %v", err)
	}
	want := []string{
		"TANGOR_RAM_BACKEND=gpu_tutti",
		"TANGOR_TUTTI_KEY=/tmp/eval.key.tutti",
	}
	if !reflect.DeepEqual(env, want) {
		t.Fatalf("buildTangorRamEnv = %#v, want %#v", env, want)
	}

	env, err = buildTangorRamEnv(tangorRamOptions{
		RamBackend:     "RNS32",
		Rns32SecretKey: "/tmp/secret.key",
		Rns32Slots:     8192,
		Rns32CudaGraph: "1",
	})
	if err != nil {
		t.Fatalf("buildTangorRamEnv(rns32): %v", err)
	}
	wantRns32 := []string{
		"TANGOR_RAM_BACKEND=rns32",
		"TANGOR_RNS32_SECRET_KEY=/tmp/secret.key",
		"TANGOR_RNS32_SLOTS=8192",
		"TANGOR_RNS32_CUDA_GRAPH=1",
	}
	if !reflect.DeepEqual(env, wantRns32) {
		t.Fatalf("buildTangorRamEnv(rns32) = %#v, want %#v", env, wantRns32)
	}

	for _, backend := range []string{"auto", "ckks", "rns32", "gpu_rns32", "rns32_ckks", "gpu_rns32_ckks", "tutti", "gpu_tutti", "gpu_ckks", "gpu_tfhe", "cpu_tutti", "cpu_ckks", "cpu_tfhe", "legacy"} {
		if _, err := validateRamBackend(backend); err != nil {
			t.Fatalf("validateRamBackend(%q): %v", backend, err)
		}
	}

	if _, err := buildTangorRamEnv(tangorRamOptions{RamBackend: "invalid"}); err == nil {
		t.Fatal("buildTangorRamEnv accepted an unknown RAM backend")
	}
	for _, badSlots := range []uint{3, 1000, 32768} {
		if _, err := buildTangorRamEnv(tangorRamOptions{Rns32Slots: badSlots}); err == nil {
			t.Fatalf("buildTangorRamEnv accepted invalid RNS32 slots %d", badSlots)
		}
	}
	if _, err := buildTangorRamEnv(tangorRamOptions{Rns32CudaGraph: "maybe"}); err == nil {
		t.Fatal("buildTangorRamEnv accepted invalid RNS32 CUDA graph value")
	}

	evaluatorBackend = "iyokan"
	if _, err := buildTangorRamEnv(tangorRamOptions{RamBackend: "gpu_rns32"}); err == nil {
		t.Fatal("buildTangorRamEnv accepted --ram-backend with iyokan backend")
	}
	if _, err := buildTangorRamEnv(tangorRamOptions{TuttiKey: "/tmp/eval.key.tutti"}); err == nil {
		t.Fatal("buildTangorRamEnv accepted --tutti-key with iyokan backend")
	}
	if _, err := buildTangorRamEnv(tangorRamOptions{Rns32SecretKey: "/tmp/secret.key"}); err == nil {
		t.Fatal("buildTangorRamEnv accepted --rns32-secret-key with iyokan backend")
	}
	if _, err := buildTangorRamEnv(tangorRamOptions{Rns32Slots: 4096}); err == nil {
		t.Fatal("buildTangorRamEnv accepted --rns32-slots with iyokan backend")
	}
	if _, err := buildTangorRamEnv(tangorRamOptions{Rns32CudaGraph: "0"}); err == nil {
		t.Fatal("buildTangorRamEnv accepted --rns32-cuda-graph with iyokan backend")
	}
}
