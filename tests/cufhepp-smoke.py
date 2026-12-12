#!/usr/bin/env python3
"""Compare encrypted CPU/GPU execution with the plain emulator (Python 3.11+)."""
import argparse
import os
from pathlib import Path
import subprocess
import tempfile
import tomllib


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('--cpu-bin', type=Path, required=True)
    parser.add_argument('--gpu-bin', type=Path, required=True)
    parser.add_argument('--packet', type=Path, required=True)
    parser.add_argument('--num-gpu', type=int, default=1)
    parser.add_argument('--secret-key', type=Path)
    parser.add_argument('--evalkey', type=Path)
    parser.add_argument('--test-rns32', action='store_true',
                        help='Also verify Tangor gpu_rns32 Discrete-CKKS RAM on ram-depth8')
    parser.add_argument('--tutti-keygen', type=Path,
                        help='Optional tangor-tutti-keygen path to also verify gpu_tutti on ram-depth8')
    args = parser.parse_args()
    if bool(args.secret_key) != bool(args.evalkey):
        parser.error('--secret-key and --evalkey must be supplied together')
    cpu, gpu, packet = (str(p.resolve()) for p in
                        (args.cpu_bin, args.gpu_bin, args.packet))
    root = Path(__file__).resolve().parents[1]
    env = dict(os.environ, OMP_NUM_THREADS='8')

    with tempfile.TemporaryDirectory(prefix='kvsp-cufhepp-smoke-') as directory:
        work = Path(directory)

        def run(*command, extra_env=None):
            cmd_env = env if not extra_env else {**env, **extra_env}
            result = subprocess.run(list(map(str, command)), cwd=work, env=cmd_env,
                                    text=True, stdout=subprocess.PIPE,
                                    stderr=subprocess.PIPE)
            if result.returncode:
                raise RuntimeError(f'{command}\n{result.stdout}\n{result.stderr}')
            return result.stdout

        def unpack(path):
            data = tomllib.loads(run(packet, 'packet2toml', '-i', path))
            return {kind: {entry['name']: (entry['size'], entry['bytes'])
                           for entry in data.get(kind, [])}
                    for kind in ('bits', 'ram', 'rom')}

        def entry(kind, name, size, values):
            return (f'[[{kind}]]\nname = "{name}"\nsize = {size}\n'
                    f'bytes = {values}\n')

        if args.secret_key:
            secret, evaluation = args.secret_key.resolve(), args.evalkey.resolve()
        else:
            secret, evaluation = work / 'secret.key', work / 'evaluation.key'
            run(packet, 'genkey', '--type', 'tfhepp', '-o', secret)
            run(packet, 'genevalkey', '-i', secret, '-o', evaluation)
        tutti_key = None
        if args.tutti_keygen:
            tutti_key = work / 'evaluation.key.tutti'
            run(args.tutti_keygen.resolve(), '-i', secret, '-o', tutti_key)
        cases = [
            ('adder', root / 'Iyokan/test/config-toml/addr-4bit.toml', 1,
             entry('bits', 'A', 4, [12]) + entry('bits', 'B', 4, [10])),
            ('sequential', root / 'Iyokan/test/config-toml/addr-register-4bit.toml', 4,
             entry('bits', 'A', 4, [3])),
            ('rom', root / 'Iyokan/test/config-toml/rom-4-8.toml', 1,
             entry('bits', 'addr', 4, [13])
             + entry('rom', 'rom', 128, list(range(16)))),
        ]
        mux_blueprint = work / 'mux.blueprint.toml'
        mux_blueprint.write_text(f'''[[file]]
name = "mux"
type = "yosys-json"
path = "{root / 'Iyokan/test/yosys-json/mux-4bit-yosys.json'}"
[connect]
"mux/io_inA[0:3]" = "@A[0:3]"
"mux/io_inB[0:3]" = "@B[0:3]"
"mux/io_sel" = "@select"
"@out[0:3]" = "mux/io_out[0:3]"
''')
        cases.append(('mux', mux_blueprint, 1,
                      entry('bits', 'A', 4, [5]) + entry('bits', 'B', 4, [10])
                      + entry('bits', 'select', 1, [1])))
        ram_blueprint = work / 'ram.blueprint.toml'
        ram_blueprint.write_text('''[[builtin]]
name = "ram"
type = "ram"
in_addr_width = 8
in_wdata_width = 8
out_rdata_width = 8
[connect]
"ram/addr[0:7]" = "@addr[0:7]"
"ram/wdata[0:7]" = "@wdata[0:7]"
"ram/wren" = "@wren"
"@rdata[0:7]" = "ram/rdata[0:7]"
''')
        cases.append(('ram-depth8', ram_blueprint, 2,
                      entry('bits', 'addr', 8, [173])
                      + entry('bits', 'wdata', 8, [165])
                      + entry('bits', 'wren', 1, [1])
                      + entry('ram', 'ram', 2048, list(range(256)))))
        for name, blueprint, cycles, contents in cases:
            source, plain, encrypted = (work / f'{name}.{suffix}'
                                        for suffix in ('toml', 'plain', 'enc'))
            source.write_text(contents)
            run(packet, 'toml2packet', '-i', source, '-o', plain)
            run(packet, 'enc', '--key', secret, '-i', plain, '-o', encrypted)
            common = ['--blueprint', blueprint, '-c', cycles, '--cpu', 8]
            # The feedback register fixture requires its synchronous reset
            # cycle to initialize encrypted state to a canonical Boolean zero.
            if name != 'sequential':
                common.append('--skip-reset')
            expected = work / f'{name}.expected'
            run(cpu, 'plain', *common, '-i', plain, '-o', expected)
            reference = unpack(expected)
            if not reference['bits']:
                raise RuntimeError(f'{name}: plain emulator produced no output bits')
            if name == 'adder' and reference['bits'].get('out') != (4, [6]):
                raise RuntimeError(f'adder oracle must return 12 + 10 mod 16 = 6: {reference}')
            runs = [
                ('cpu', cpu, [], None),
                ('gpu', gpu, ['--enable-gpu', '--num-gpu', args.num_gpu], None),
            ]
            if name == 'ram-depth8' and args.test_rns32:
                runs.append((
                    'gpu-rns32', gpu,
                    ['--enable-gpu', '--num-gpu', args.num_gpu],
                    {
                        'TANGOR_RAM_BACKEND': 'gpu_rns32',
                        'TANGOR_RNS32_SECRET_KEY': str(secret),
                    },
                ))
            if name == 'ram-depth8' and tutti_key is not None:
                runs.append((
                    'gpu-tutti', gpu,
                    ['--enable-gpu', '--num-gpu', args.num_gpu],
                    {
                        'TANGOR_RAM_BACKEND': 'gpu_tutti',
                        'TANGOR_TUTTI_KEY': str(tutti_key),
                    },
                ))
            for label, binary, flags, extra_env in runs:
                output = work / f'{name}.{label}.out'
                decoded = work / f'{name}.{label}.plain'
                run(binary, 'tfhe', *common, '--evalkey', evaluation,
                    '-i', encrypted, '-o', output, *flags, extra_env=extra_env)
                run(packet, 'dec', '--key', secret, '-i', output, '-o', decoded)
                actual = unpack(decoded)
                if actual != reference:
                    raise RuntimeError(f'{name}/{label}: {actual} != {reference}')
                print(f'PASS {name}/{label}', flush=True)


if __name__ == '__main__':
    main()
