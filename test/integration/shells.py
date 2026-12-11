#!/usr/bin/env python3
"""End-to-end shell integration tests.

Drives real interactive shells (zsh -f, bash --norc, fish --no-config) on a
pseudo-terminal with a throwaway HOME, so the user's rc files and history are
never read or modified. Usage:

    python3 test/integration/shells.py /path/to/dafuq
"""
import os
import pty
import re
import select
import shutil
import sys
import tempfile
import time

DAFUQ = os.path.abspath(sys.argv[1])
MARK = 'DQPROMPT>'
FAILURES = []


class Shell:
    def __init__(self, argv, home, env_extra=None):
        env = {
            'HOME': home, 'PATH': os.path.dirname(DAFUQ) + ':/usr/local/bin:/opt/homebrew/bin:/usr/bin:/bin',
            'TERM': 'dumb', 'LANG': 'C.UTF-8', 'SHELL': argv[0], 'HISTFILE': os.path.join(home, '.hist'),
            'XDG_CONFIG_HOME': os.path.join(home, '.config'), 'TMPDIR': home + '/',
            'DAFUQ_AI': 'false', 'NO_COLOR': '1',
        }
        env.update(env_extra or {})
        self.pid, self.fd = pty.fork()
        if self.pid == 0:
            os.chdir(home)
            os.execve(argv[0], argv, env)
        self.buf = ''
        self.redraws = os.path.basename(argv[0]) == 'fish'

    def read_until(self, pattern, timeout=10):
        end = time.time() + timeout
        while time.time() < end:
            m = re.search(pattern, self.buf)
            if m:
                out = self.buf[:m.end()]
                self.buf = self.buf[m.end():]
                return out
            r, _, _ = select.select([self.fd], [], [], 0.1)
            if r:
                try:
                    data = os.read(self.fd, 65536).decode('utf-8', 'replace')
                except OSError:
                    break
                self.buf += data.replace('\r', '')
        raise TimeoutError('waiting for %r; got:\n%s' % (pattern, self.buf[-2000:]))

    def run(self, line, timeout=15):
        os.write(self.fd, (line + '\n').encode())
        if self.redraws:
            # fish repaints the prompt on every keystroke, so a prompt marker
            # shows up before the command has even run. Wait for the final
            # echo of the submitted line first.
            self.read_until(re.escape(line) + '\n', timeout)
            out = '\n' + self.read_until(re.escape(MARK) + ' ', timeout)
        else:
            out = self.read_until(re.escape(MARK) + ' ', timeout)
        # drop the echoed command line itself
        return out.split('\n', 1)[1] if '\n' in out else out

    def close(self):
        try:
            os.write(self.fd, b'exit\n')
            time.sleep(0.2)
            os.close(self.fd)
        except OSError:
            pass
        try:
            os.waitpid(self.pid, 0)
        except ChildProcessError:
            pass


def check(name, cond, detail=''):
    print(('ok   ' if cond else 'FAIL ') + name)
    if not cond:
        FAILURES.append(name)
        print('     ' + detail.replace('\n', '\n     ')[-1500:])


def scenario(shell_name, argv, setup_prompt, alias_cmd, extra_env=None):
    home = tempfile.mkdtemp(prefix='dafuq-it-')
    os.makedirs(os.path.join(home, 'sub', 'dir'))
    sh = Shell(argv, home, extra_env)
    try:
        sh.run(setup_prompt)
        sh.run(alias_cmd)
        sh.run('cd sub/dir')
        sh.run('cd..')
        out = sh.run('fuck -y')
        check(shell_name + ': fix shown', 'cd ..' in out, out)
        out = sh.run('pwd')
        check(shell_name + ': fix ran in the current shell', out.strip().splitlines()[0].endswith('/sub'), out)
        if shell_name != 'fish':
            out = sh.run('fc -ln -6' if shell_name == 'zsh' else 'history 3')
            check(shell_name + ': fix added to history', 'cd ..' in out, out)
        out = sh.run('fuck -y')  # previous command was fine: nothing to fix
        check(shell_name + ': no-op when nothing matches', 'cd ..' not in out.split('\n')[0] or 'No fucks given' in out, out)
    except TimeoutError as e:
        check(shell_name + ': completed', False, str(e))
    finally:
        sh.close()
        shutil.rmtree(home, ignore_errors=True)


def instant_scenario(shell_name, argv, setup_prompt):
    home = tempfile.mkdtemp(prefix='dafuq-it-')
    sh = Shell(argv, home, {'DAFUQ_RERUN': 'never'})
    try:
        sh.run(setup_prompt)
        sh.run('eval "$(dafuq alias --instant)"')
        sh.run('git psuh')
        out = sh.run('fuck -y -d')
        check(shell_name + ' instant: output read from log', 'output source: instant-log' in out, out)
        check(shell_name + ' instant: suggestion uses captured stderr', 'git push' in out, out)
        out = sh.run('echo stdout-still-a-tty; [ -t 1 ] && echo TTY1')
        check(shell_name + ' instant: stdout untouched', 'TTY1' in out, out)
    except TimeoutError as e:
        check(shell_name + ' instant: completed', False, str(e))
    finally:
        sh.close()
        shutil.rmtree(home, ignore_errors=True)


if __name__ == '__main__':
    zsh, bash, fish = shutil.which('zsh'), shutil.which('bash'), shutil.which('fish')
    if zsh:
        prompt = "PS1='DQ''PROMPT> '; unsetopt zle"
        scenario('zsh', [zsh, '-f', '-i'], prompt, 'eval "$(dafuq alias)"')
        if shutil.which('git'):
            instant_scenario('zsh', [zsh, '-f', '-i'], prompt)
    if bash:
        prompt = "PS1='DQ''PROMPT> '; PROMPT_COMMAND="
        scenario('bash', [bash, '--norc', '--noprofile', '-i'], prompt, 'eval "$(dafuq alias)"')
        if shutil.which('git'):
            instant_scenario('bash', [bash, '--norc', '--noprofile', '-i'], prompt)
    if fish:
        prompt = "function fish_prompt; echo -n 'DQ''PROMPT> '; end"
        scenario('fish', [fish, '--no-config', '-i'], prompt, 'dafuq alias | source')
    else:
        print('skip fish (not installed)')
    if FAILURES:
        print('%d failure(s)' % len(FAILURES))
        sys.exit(1)
