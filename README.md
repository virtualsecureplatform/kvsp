# KVSP; Kyoto Virtual Secure Platform

[[Official website](https://virtualsecureplatform.github.io/)]
[[Paper on arXiv](https://arxiv.org/abs/2010.09410)]
[[Brief Japanese description on KVSP](https://anqou.net/poc/2019/10/18/post-3106/)]

Virtual Secure Platform (VSP) provides a toolchain to run encrypted C programs without decryption.

VSP is the first comprehensive platform that implements
a multi-opcode general-purpose sequential processor
over Fully Homomorphic Encryption (FHE) for Secure Multi-Party Computation (SMPC).
VSP protects both the data and functions on which the data are evaluated
from the adversary in a secure computation offloading situation like cloud computing.

KVSP (Kyoto Virtual Secure Platform) is the first implementation
of VSP. KVSP consists of many other sub-projects.
The `kvsp` command, which this repository serves, is a
simple interface to use them easily.

## Paper

We published a [paper](https://www.usenix.org/conference/usenixsecurity21/presentation/matsuoka) on VSP, which is accepted by USENIX Security Symposium 2021.
We uploaded its full version onto [arXiv](https://arxiv.org/abs/2010.09410).

## Quick Start

Demo is on [YouTube](https://www.youtube.com/watch?v=1YsUaZMITR8).

[![Demo for Kyoto Virtual Secure Platform](http://img.youtube.com/vi/1YsUaZMITR8/0.jpg)](http://www.youtube.com/watch?v=1YsUaZMITR8 "Demo for Kyoto Virtual Secure Platform")

Download a KVSP release from [here](https://github.com/virtualsecureplatform/kvsp/releases/latest) and unzip it.
(It has been compiled on Ubuntu 20.04 LTS and CUDA 11.1.1.
If it doesn't work in the following steps,
please read __Build__ section and try to build KVSP on your own.
It may be time-consuming, but not so hard.)

```
$ wget 'https://github.com/virtualsecureplatform/kvsp/releases/latest/download/kvsp.tar.gz'
$ tar xf kvsp.tar.gz
$ cd kvsp_v29/bin    # The directory's name depends on the file you download.
```

Write some C code...

```
$ vim fib.c

$ cat fib.c
static int fib(int n) {
  int a = 0, b = 1;
  for (int i = 0; i < n; i++) {
    int tmp = a + b;
    a = b;
    b = tmp;
  }
  return a;
}

int main(int argc, char **argv) {
  // Calculate n-th Fibonacci number.
  // n is a 1-digit number and given as command-line argument.
  return fib(argv[1][0] - '0');
}
```

...like so. This program (`fib.c`) returns the n-th term of Fibonacci sequence,
as its comment says.

Compile `fib.c` to an executable file `fib`.

```
$ ./kvsp cc fib.c -o fib
```

Let's encrypt it. First, we'll generate a secret key (`secret.key`):

```
$ ./kvsp genkey -o secret.key
```

Then encrypt `fib` with `secret.key` to get an **encrypted** executable `fib.enc`.
We have to pass its command-line arguments here. I chose 5, so the result
of this program will be fib(5)=5.

```
$ ./kvsp enc -k secret.key -i fib -o fib.enc 5
```

Okay. Now we will run `fib.enc` without `secret.key`.
To do this, first we have to make a _bootstrapping key_, which doesn't reveal
the secret key at all but only enables the computation:

```
$ ./kvsp genbkey -i secret.key -o bootstrapping.key
```

Then we will execute the program, but here is a problem:
once it starts running we can't know if it is still running or has already halted,
because **everything about the code is totally encrypted**!

So, we have to decide how many clock cycles to run `fib.enc` at our choice.
It is, say, 30.

```
# If you have GPUs use '-g NUM-OF-GPUS' option.
$ ./kvsp run -bkey bootstrapping.key -i fib.enc -o result.enc -c 30
```

Let's check the result. We'll decrypt `result.enc`:

```
$ ./kvsp dec -k secret.key -i result.enc
...
f0      false
...
```

`f0` is 'finish flag', which is true iff the program ends.
So, 30 cycles were not enough. Let's try another 30;
We can resume from the point where we stopped using 'snapshot' file
(its filename depends on your environment):

```
$ ./kvsp resume -c 30 -i kvsp_20200517002413.snapshot -o result.enc -bkey bootstrapping.key
```

Check the result again:

```
$ ./kvsp dec -k secret.key -i result.enc
...
f0      true
...
x8      5
...
```

Finished! x8 register has the returned value from `main()` and it is the correct answer 5.
We could get the correct answer using secure computation!

## More examples?

See the directory `examples/`.

## System Requirements

We ensure that KVSP works on the following cloud services:

- [さくらインターネット 高火力コンピューティング Tesla V100（32GB）モデル](https://www.sakura.ad.jp/koukaryoku/)
- [GCP n1-standard-96 with 8 x NVIDIA Tesla V100](https://cloud.google.com/compute/docs/machine-types?hl=ja#n1_standard_machine_types)
- [AWS EC2 p4d.24xlarge](https://aws.amazon.com/jp/ec2/instance-types/p4/)
- [AWS EC2 m5.metal](https://aws.amazon.com/ec2/instance-types/c5/)
- [Kyoto University's super computer Gardenia (System G)](https://www.iimc.kyoto-u.ac.jp/en/services/comp/supercomputer/system/specification)

If you run KVSP locally, prepare a machine with the following devices:

- Intel CPU with AVX2 support (e.g. Intel Core i7-8700)
    - AVX-512 is recommended
- 16GB RAM
- NVIDIA GPU (not required but highly recommended)
    - Only NVIDIA A100 is supported.
    - Other GPUs _may_ work but are not supported.

## Dependencies

We are using Ubuntu 20.04 LTS in the development of v30 and later.
Following commands setup the AWS instances.
If you use AWS p3 instances, we highly recommend to increase EBS (Storage) size to 12 GB because intermediate files will be some GBs orders.

p3 instances (This includes reboot at last to enable a GPU driver.)
```
sudo apt update&&sudo apt upgrade -y&&sudo apt install -y libgoogle-perftools-dev libomp-dev nvidia-driver-460&&sudo reboot
```

c5.metal
```
sudo apt update&&sudo apt upgrade -y&&sudo apt install -y libgoogle-perftools-dev libomp-dev
```

## Build

Clone this repository:

```
$ git clone https://github.com/virtualsecureplatform/kvsp.git
```

Clone submodules recursively:

```
$ git submodule update --init --recursive
```

Build KVSP:

Iyokan, Tangor, and KVSP default to Block Binary keys with Subset Keys.
Tangor also enables interleaved SPQLIOS FFT (`USE_SPQLIOS_INTL=ON`) as required
for CKKS (RNS32 Discrete-CKKS / TUTTI) homomorphic RAM bootstrapping. After
upgrading, regenerate `secret.key`, bootstrapping/evaluation keys (including
`<bkey>.tutti`), encrypted executables, and snapshots: artifacts created with
former defaults (including split-Fourier `-DUSE_SPQLIOS_INTL=OFF` builds) are
not compatible.

```
$ make -j$(nproc) # It may take a while.
```

The default build includes both RISC-V cores: Alexandrite and its Veryl-based
successor Chrysoberyl. Chrysoberyl requires the `veryl` command and is selected
with `--cpu chrysoberyl`. Its KVSP configuration uses the same 4 KiB ROM,
1 KiB RAM, linker script, and runtime ABI as Alexandrite, while enabling
RV32IC_Zba_Zbb_Zcb instructions in the compiler:

```sh
$ build/bin/kvsp cc --cpu chrysoberyl fib.c -o fib
$ build/bin/kvsp emu --cpu chrysoberyl fib 5
```

Ruby and Pearl also use 4 KiB ROM and 1 KiB RAM in the KVSP build. Their
Chisel generators take the ROM word-address width and RAM word-address width
from the `cahp.romAddrWidth` and `cahp.ramAddrWidth` JVM properties. KVSP sets
these to 10 and 9 respectively; standalone CAHP builds may select other memory
sizes by overriding those properties.

The bundled CAHP compiler uses compact PC-relative calls for functions defined
in the same translation unit and range-safe indirect calls for external
symbols. The CAHP runtime also supplies the 32-bit multiplication helper, so
larger programs can be split across normal C translation units.

### Reproducible CoreMark kernel comparison

The pinned EEMBC CoreMark submodule and KVSP port include an 8-by-8 matrix
multiplication workload on which Chrysoberyl's instruction extensions reduce
the execution cycle count. Build it and run the validating plain emulator with:

```sh
$ make coremark-matrix
$ make coremark-matrix-run
```

See [`benchmarks/coremark-kvsp/README.md`](benchmarks/coremark-kvsp/README.md)
for scope and reproducibility details. This is an isolated kernel comparison,
not a reportable CoreMark score; the standard 2,000-byte CoreMark data set does
not fit in the current 1 KiB RAM together with runtime state.

### Tangor evaluator backend

Tangor (`6099346`, using cuFHEpp `8e95cdbb` and TFHEpp `6f1adfd`) is bundled as
a submodule, built alongside Iyokan, and is KVSP's default evaluator. Update
nested submodules recursively when checking out this upgrade, and regenerate
keys, encrypted packets, and snapshots before evaluating programs.

Build Tangor with CUDA support, generate keys (including the companion TUTTI
CKKS RAM refresh key `<bkey>.tutti`), and run KVSP normally:

```sh
$ make ENABLE_CUDA=1 tangor
$ build/bin/kvsp genkey -o secret.key
$ build/bin/kvsp genbkey -i secret.key -o bootstrapping.key
$ build/bin/kvsp run --cpu chrysoberyl \
    -bkey bootstrapping.key -i fib.enc -o result.enc -c 30 -g 2
```

`--backend tangor` is also accepted by `emu`, `enc`, `dec`, `genkey`,
`genbkey`, `plainpacket`, and `resume`. Use `--backend iyokan` to explicitly
select the legacy evaluator. With Tangor, `-g` adds cuFHEpp CUDA workers to the
same per-gate StarPU graph used by TFHEpp CPU workers. Built-in `ram` modules
default to Tangor's CKKS homomorphic RAM engine (`gpu_rns32` on CUDA when
explicitly opted in via `--rns32-secret-key` / `TANGOR_RNS32_SECRET_KEY`, else
`gpu_tutti` when `<bkey>.tutti` or `--tutti-key` / `TANGOR_TUTTI_KEY` is
present, falling back to `gpu_tfhe` or CPU backends otherwise), while ROM
evaluation stays on the TFHEpp CPU CMUX path.

To use Tangor's native 32-bit RNS Discrete-CKKS GPU RAM backend (`gpu_rns32`,
refreshing up to 16,384 Boolean cells in a single CUDA Graph pass), opt in
explicitly with `--rns32-secret-key` (or `TANGOR_RNS32_SECRET_KEY`). Note that
`cuFHEpp`'s current `CKKSRns32BooleanGpu` API builds its GPU keys directly from
the TFHEpp `lvl1param` secret key (Tangor never auto-discovers secret keys
silently); when the evaluator must not hold the secret key, use the evaluation-side
TUTTI refresh key `<bkey>.tutti` instead:

```sh
$ build/bin/kvsp run --cpu chrysoberyl \
    --ram-backend rns32 --rns32-secret-key secret.key \
    -bkey bootstrapping.key -i fib.enc -o result.enc -c 30 -g 2
```

Pass `--ram-backend` (`auto`, `ckks`, `rns32`, `gpu_rns32`, `tutti`,
`gpu_tutti`, `gpu_tfhe`, `cpu_tutti`, `cpu_tfhe`, or `legacy`) to
`kvsp run`/`kvsp resume`, or set `TANGOR_RAM_BACKEND`, to override RAM backend
selection. Optional RNS32 tuning flags `--rns32-slots` (`TANGOR_RNS32_SLOTS`,
power of 2 in `[1, 16384]`, `0` = auto) and `--rns32-cuda-graph`
(`TANGOR_RNS32_CUDA_GRAPH`, `1`/`0`) are also supported. Pass `--tutti=false` to
`kvsp genbkey` to skip generating `<bkey>.tutti`. The AVX2-compatible build
target is `make ENABLE_CUDA=1 tangor-avx2`; the command automatically selects
its suffixed binaries when the AVX-512 build is absent.

Building bundled StarPU requires `autoconf`, `automake`, `libtool`,
`libtool-bin`, `pkg-config`, and `libhwloc-dev`. The Docker and Singularity definitions include
these dependencies. Existing evaluator build directories are reconfigured when
you change `ENABLE_CUDA`, so a previous CPU build can be rebuilt with GPU
support using the same command.

To compare encrypted CPU/GPU evaluation with the plain emulator, run the
smoke test below (Python 3.11 or newer). It generates fresh keys and checks
arithmetic, MUX gates, sequential feedback, ROM lookup, and depth-8 RAM writes
using the same encrypted packets on both backends:

```sh
$ python3 tests/cufhepp-smoke.py \
    --cpu-bin build/bin/tangor-iyokan \
    --gpu-bin build/bin/tangor-iyokan \
    --packet build/bin/tangor-iyokan-packet --num-gpu 2 \
    --test-rns32 --tutti-keygen build/bin/tangor-tutti-keygen
```

Supply `--secret-key PATH --evalkey PATH` to reuse keys generated by the
upgraded build when checking another pair of binaries.

Release archives include both backends, so no `IYOKAN_SOURCE` override or
manual binary replacement is required.

Use option `ENABLE_CUDA` if you build KVSP with GPU support:

```
$ make -j$(nproc) ENABLE_CUDA=1 CUDACXX="/usr/local/cuda/bin/nvcc" CUDAHOSTCXX="/usr/bin/g++"
```

### Tangor-compatible Iyokan paths

KVSP's Iyokan build targets can also use Tangor's compatible `iyokan` and
`iyokan-packet` targets when an older script requires those binary names.
Build them in a separate output directory:

```
$ make -j$(nproc) BUILDDIR=build-tangor IYOKAN_SOURCE=../Tangor \
    IYOKAN_CMAKE_ARGS='-DTANGOR_USE_BUNDLED_STARPU=ON' iyokan-avx2
```

The resulting `build-tangor/bin/iyokan-avx2` and
`build-tangor/bin/iyokan-packet-avx2` can be selected with
`KVSP_IYOKAN_PATH` and `KVSP_IYOKAN_PACKET_PATH`, or copied into a KVSP
release's `bin` directory. `IYOKAN_CMAKE_ARGS` is passed unchanged to the
chosen backend's CMake configure step.

## Build KVSP Using Docker

Based on Ubuntu 24.04 LTS with NVIDIA CUDA 13.3.1. The evaluators require
a C++20 compiler and CMake 3.21 or newer.
Note that NVIDIA GPU is NOT necessary to build KVSP.

```
$ docker build -t kvsp-build .
$ docker run -it -v $PWD:/build -w /build kvsp-build:latest
```

## Build KVSP Using Singularity (CPU-only)

You can build a CPU-only version of KVSP using Singularity.

First, build the Singularity container from the definition file:

```
$ singularity build kvsp.sif kvsp.def
```

Then, build KVSP inside the container:

```
$ singularity exec --bind $(pwd):$(pwd) --pwd $(pwd) --writable-tmpfs kvsp.sif make -j8
```

## Code Owners

- [kvsp](https://github.com/virtualsecureplatform/kvsp/tree/master/kvsp)
    - @ushitora-anqou
- [llvm-cahp](https://github.com/virtualsecureplatform/llvm-cahp)
    - @ushitora-anqou
    - This is forked from [llvm/llvm-project](https://github.com/llvm/llvm-project)
- [cahp-rt](https://github.com/virtualsecureplatform/cahp-rt)
    - @ushitora-anqou
- [cahp-sim](https://github.com/virtualsecureplatform/cahp-sim)
    - @ushitora-anqou
- [cahp-pearl](https://github.com/virtualsecureplatform/cahp-pearl)
    - @naoki9911
- [cahp-ruby](https://github.com/virtualsecureplatform/cahp-ruby)
    - @naoki9911
- [Iyokan](https://github.com/virtualsecureplatform/Iyokan)
    - @ushitora-anqou and @naoki9911
- [TFHEpp](https://github.com/virtualsecureplatform/TFHEpp)
    - @nindanaoto
- [cuFHEpp](https://github.com/virtualsecureplatform/cuFHEpp)
    - @nindanaoto
