#!/usr/bin/env python3
"""One-off extractor: turns thefuck's own rule tests into dafuq parity data.

It runs thefuck's ``tests/rules`` suite with a small pytest plugin that wraps
every rule module's ``match`` / ``get_new_command`` / ``side_effect`` and
records each call (script, output, result) together with the mocks the test
installed. The recorded results are what thefuck actually returned while its
own assertions passed, so they are the ground truth dafuq is compared against.

Usage (run inside an isolated virtualenv with an empty PATH and HOME so that
`which`/subprocess results are deterministic; the Go harness fakes exactly
that environment):

    mkdir -p /tmp/empty-bin /tmp/empty-home
    env -i HOME=/tmp/empty-home PATH=/tmp/empty-bin LANG=C.UTF-8 \
        venv/bin/python -I tools/parity/extract.py /path/to/thefuck testdata/parity

Requirements in the venv: pytest pytest-mock mock six decorator psutil pyte
colorama setuptools.
"""
import io
import json
import os
import re
import sys
import types
from collections import defaultdict

THEFUCK_DIR = os.path.abspath(sys.argv[1])
OUT_DIR = os.path.abspath(sys.argv[2])
sys.path.insert(0, THEFUCK_DIR)

import pytest  # noqa: E402
from unittest import mock as umock  # noqa: E402

_current = {'nodeid': None, 'item': None}
_records = defaultdict(list)       # rule -> [case]
_test_mocks = defaultdict(list)    # nodeid -> [mock records]
_live_patches = []


def ser(obj, depth=0):
    """Best-effort JSON-able serialisation of mock values."""
    if depth > 4:
        return {'__repr__': repr(obj)[:500]}
    if obj is None or isinstance(obj, (bool, int, float, str)):
        return obj
    if isinstance(obj, bytes):
        return {'__bytes__': obj.decode('utf-8', 'replace')}
    if isinstance(obj, (list, tuple, set)):
        return [ser(o, depth + 1) for o in obj]
    if isinstance(obj, dict):
        return {str(k): ser(v, depth + 1) for k, v in obj.items()}
    if isinstance(obj, (io.BytesIO,)):
        return {'__bytes__': obj.getvalue().decode('utf-8', 'replace')}
    if isinstance(obj, io.StringIO):
        return {'__bytes__': obj.getvalue()}
    if isinstance(obj, umock.NonCallableMock):
        out = {'__mock__': True}
        rv = obj._mock_return_value
        if rv is not umock.DEFAULT:
            out['return_value'] = ser(rv, depth + 1)
        elif obj._mock_children.get('()') is None and obj._mock_return_value is umock.DEFAULT:
            pass
        se = obj._mock_side_effect
        if se is not None:
            if isinstance(se, BaseException) or (isinstance(se, type) and issubclass(se, BaseException)):
                out['side_effect'] = {'__exception__': repr(se)}
            elif callable(se):
                out['side_effect'] = {'__callable__': getattr(se, '__name__', repr(se))}
            else:
                try:
                    out['side_effect'] = ser(list(se), depth + 1)
                except TypeError:
                    out['side_effect'] = {'__repr__': repr(se)}
        children = {}
        for name, child in obj._mock_children.items():
            if name in ('__enter__', '__exit__'):
                continue
            if isinstance(child, umock.NonCallableMock):
                children[name] = ser(child, depth + 1)
        for name, val in vars(obj).items():
            if name.startswith('_') or name in ('method_calls',):
                continue
            children[name] = ser(val, depth + 1)
        try:
            rvc = obj.__dict__.get('_mock_return_value')
        except Exception:
            rvc = None
        if children:
            out['children'] = children
        if 'return_value' not in out and isinstance(obj.__dict__.get('_mock_return_value'), umock.NonCallableMock):
            out['return_value'] = ser(rvc, depth + 1)
        return out
    if isinstance(obj, types.FunctionType):
        return {'__callable__': obj.__name__}
    return {'__repr__': repr(obj)[:500]}


# --- record unittest.mock patches (covers mocker.patch as well) -------------
_orig_enter = umock._patch.__enter__


def _patched_enter(self):
    result = _orig_enter(self)
    if _current['nodeid']:
        try:
            target = self.getter()
            tname = getattr(target, '__name__', None) or repr(target)
        except Exception:
            tname = '?'
        _live_patches.append((_current['nodeid'], tname, self.attribute, self, result))
    return result


umock._patch.__enter__ = _patched_enter

# monkeypatch.setattr / setenv / chdir
from _pytest import monkeypatch as _mp  # noqa: E402

_IGNORED_SETATTR = {'thefuck.utils.memoize.disabled', 'thefuck.utils.cache.disabled',
                    'os.environ'}
_orig_setattr = _mp.MonkeyPatch.setattr
_NOTSET = getattr(_mp, 'notset', None) or getattr(_mp, 'NOTSET')


def _rec_setattr(self, target, name=_NOTSET, value=_NOTSET, raising=True):
    if _current['nodeid']:
        if isinstance(target, str):
            key, val = target, name
        else:
            key = '{}.{}'.format(getattr(target, '__name__', repr(target)), name)
            val = value
        if key not in _IGNORED_SETATTR:
            _test_mocks[_current['nodeid']].append(
                {'kind': 'setattr', 'target': key, 'value': ser(val)})
    return _orig_setattr(self, target, name, value, raising)


_mp.MonkeyPatch.setattr = _rec_setattr


def _result(value):
    if isinstance(value, str):
        return {'type': 'str', 'value': value}
    if isinstance(value, list):
        return {'type': 'list', 'value': [str(v) for v in value]}
    if isinstance(value, (types.GeneratorType, tuple)):
        return {'type': 'list', 'value': [str(v) for v in value]}
    if value is None:
        return {'type': 'none'}
    return {'type': 'other', 'repr': repr(value)}


def _wrap(rule, fname, fn):
    def wrapper(*args, **kwargs):
        cmd = args[0] if args else kwargs.get('command')
        rec = {'test': _current['nodeid'], 'fn': fname,
               'script': getattr(cmd, 'script', None),
               'output': getattr(cmd, 'output', None)}
        if fname == 'side_effect':
            rec['new_script'] = args[1] if len(args) > 1 else kwargs.get('script')
        try:
            res = fn(*args, **kwargs)
        except Exception as e:  # noqa: BLE001
            rec['exception'] = repr(e)
            if _current['nodeid']:
                _records[rule].append(rec)
            raise
        if isinstance(res, types.GeneratorType):
            res = list(res)
        if fname == 'match':
            rec['expected'] = bool(res)
        elif fname == 'get_new_command':
            rec['expected'] = _result(res)
        if _current['nodeid']:
            _records[rule].append(rec)
        return res
    wrapper.__wrapped__ = fn
    wrapper.__name__ = getattr(fn, '__name__', fname)
    return wrapper


class Recorder:
    def pytest_sessionstart(self, session):
        import importlib
        import pkgutil
        import thefuck.rules
        rules_dir = os.path.dirname(thefuck.rules.__file__)
        for m in pkgutil.iter_modules([rules_dir]):
            mod = importlib.import_module('thefuck.rules.' + m.name)
            for fname in ('match', 'get_new_command', 'side_effect'):
                fn = getattr(mod, fname, None)
                if fn is not None:
                    setattr(mod, fname, _wrap(m.name, fname, fn))

    @pytest.hookimpl(hookwrapper=True)
    def pytest_runtest_protocol(self, item, nextitem):
        _current['nodeid'] = item.nodeid
        _current['item'] = item
        yield
        _current['nodeid'] = None

    @pytest.hookimpl(hookwrapper=True)
    def pytest_runtest_teardown(self, item, nextitem):
        # serialise mocks before they are torn down
        for nodeid, tname, attr, patch, mockobj in list(_live_patches):
            if nodeid != item.nodeid:
                continue
            new = patch.new
            value = ser(mockobj if new is umock.DEFAULT else new)
            _test_mocks[nodeid].append({'kind': 'patch', 'target': '{}.{}'.format(tname, attr),
                                        'value': value})
        _live_patches[:] = [p for p in _live_patches if p[0] != item.nodeid]
        _test_mocks.setdefault(item.nodeid, [])
        _fixtures[item.nodeid] = sorted(
            f for f in item.fixturenames
            if f not in ('request', 'settings', 'no_cache', 'functional', 'os_environ'))
        yield

    def pytest_runtest_logreport(self, report):
        if report.when == 'call':
            _outcomes[report.nodeid] = report.outcome


_fixtures = {}
_outcomes = {}


def main():
    rc = pytest.main(['-q', '-p', 'no:cacheprovider', os.path.join(THEFUCK_DIR, 'tests', 'rules')],
                     plugins=[Recorder()])
    os.makedirs(OUT_DIR, exist_ok=True)
    total = 0
    for rule, cases in sorted(_records.items()):
        out = []
        for c in cases:
            nodeid = c['test']
            if _outcomes.get(nodeid) != 'passed':
                continue  # only keep calls from tests that passed in thefuck
            c = dict(c)
            c['test'] = nodeid.split('::', 1)[1]
            c['mocks'] = _test_mocks.get(nodeid, [])
            c['fixtures'] = _fixtures.get(nodeid, [])
            out.append(c)
        total += len(out)
        text = json.dumps({'rule': rule, 'source': 'thefuck tests/rules (MIT, (c) Vladimir Iakovlev)',
                           'cases': out}, indent=1, sort_keys=True, ensure_ascii=False)
        # don't leak the recording machine's username via pytest's tmpdir
        text = re.sub(r'pytest-of-[^/\\"]+', 'pytest-of-user', text)
        text = re.sub(r' at 0x[0-9a-f]+>', ' at 0x0>', text)  # keep reruns diff-free
        with open(os.path.join(OUT_DIR, rule + '.json'), 'w') as f:
            f.write(text)
    print('pytest exit code', rc, '| rules', len(_records), '| cases', total, file=sys.stderr)


if __name__ == '__main__':
    main()
