import argparse
import hashlib
import json
import re
import shutil
import subprocess
import urllib.request

parser = argparse.ArgumentParser(description="Check the pinned release-plz action's dry_run flag selection.")
parser.add_argument('--bash', default=shutil.which('bash'), help='Bash executable (defaults to bash on PATH)')
args = parser.parse_args()
if not args.bash:
    parser.error('Bash was not found; supply --bash with the executable path.')
url = 'https://raw.githubusercontent.com/release-plz/action/9e6a522cd311cdbedafbbb111a9aa82d2f97f90b/action.yml'
data = urllib.request.urlopen(url, timeout=30).read()
expected_hash = 'dfe1e76a6b8053ffd88416acaf836f375686d2043376c2383b2818d9bdf07259'
if hashlib.sha256(data).hexdigest() != expected_hash:
    raise RuntimeError('The pinned source did not match the recorded SHA-256.')
source = data.decode('utf-8')
block = re.search(r'        if \[\[ -n "\$\{\{ inputs\.dry_run \}\}" \]\].*?        fi', source, re.DOTALL).group(0)
cases = []
for value in ['', 'true', 'false', '1']:
    code = block.replace('${{ inputs.dry_run }}', value)
    code += '\nprintf "ARGUMENT_COUNT=%s\\n" "${#DRY_RUN[@]}"\nprintf "%s\\n" "${DRY_RUN[@]}"\n'
    result = subprocess.run([args.bash, '-c', code], text=True, capture_output=True, check=True)
    cases.append({'dry_run_input': value, 'output': result.stdout.strip()})
print(json.dumps({'source': url, 'sha256': expected_hash, 'cases': cases}, indent=2))
