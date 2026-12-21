"""Private, allowlisted 3GPP reader gateway. Python 3.11+ with PyGObject."""
import argparse
import csv
import fcntl
import hashlib
import http.client
import json
import os
from pathlib import Path
import re
import sys
import time
from datetime import datetime
from urllib.parse import urlsplit

MM = 'org.freedesktop.ModemManager1'
MESSAGING = MM + '.Modem.Messaging'
SMS = MM + '.Sms'
PROPERTIES = 'org.freedesktop.DBus.Properties'
NUMBER = re.compile(r'\+[1-9][0-9]{7,14}')
FIELDS = 'id sender timestamp body phase attempts due reply reference submitted report'.split()


class Temporary(Exception):
    pass


class Rejected(Exception):
    pass


class Reader:
    def __init__(self, url, token):
        u = urlsplit(url)
        if (not u.hostname or u.username is not None or u.path != '/inbound'
                or u.query or u.fragment or not token.strip()
                or not (u.scheme == 'https' or
                        (u.scheme == 'http' and u.hostname in ('127.0.0.1', '::1')))):
            raise ValueError('require token and HTTPS /inbound or numeric loopback HTTP')
        self.url, self.token = u, token

    def __call__(self, job):
        payload = json.dumps({'id': job['id'], 'from': job['sender'],
                              'body': job['body']}, ensure_ascii=False).encode()
        if len(payload) > 4096:
            raise Rejected
        cls = http.client.HTTPSConnection if self.url.scheme == 'https' else http.client.HTTPConnection
        conn = cls(self.url.hostname, self.url.port, timeout=15)
        try:
            conn.request('POST', '/inbound', payload, {
                'Authorization': 'Bearer ' + self.token, 'Content-Type': 'application/json'})
            r = conn.getresponse()
            if r.status in (408, 429) or r.status >= 500:
                raise Temporary
            if r.status != 200:
                raise Rejected
            data = r.read(65537)
            if len(data) > 65536:
                raise Rejected
            out = json.loads(data)['outbound']
            if out is None or out == []:
                return ''
            if not isinstance(out, list) or len(out) != 1:
                raise Rejected
            body = out[0]['body']
            if (out[0]['to'] != job['sender'] or not isinstance(body, str)
                    or not body.strip() or '\0' in body or len(body.encode('utf-16-be')) > 3200):
                raise Rejected
            return body
        except (OSError, http.client.HTTPException, json.JSONDecodeError) as exc:
            raise Temporary from exc
        except (TypeError, KeyError, UnicodeError, ValueError) as exc:
            raise Rejected from exc
        finally:
            conn.close()


class Modem:
    """Pin the daemon's unique bus name so paths cannot be reused after restart."""
    def __init__(self, path, iccid):
        from gi.repository import Gio, GLib
        try:
            self.bus = Gio.bus_get_sync(Gio.BusType.SYSTEM, None)
        except GLib.Error as exc:
            raise Temporary from exc
        self.variant, self.error = GLib.Variant, GLib.Error
        self.owner = 'org.freedesktop.DBus'
        self.owner, = self.call('/org/freedesktop/DBus', self.owner, 'GetNameOwner',
                                '(s)', (MM,))
        self.path, self.iccid = path, iccid
        self.check()

    def call(self, path, interface, method, signature=None, values=()):
        args = self.variant(signature, values) if signature else None
        try:
            return self.bus.call_sync(self.owner, path, interface, method, args,
                                      None, 0, 120000, None).unpack()
        except self.error as exc:
            raise Temporary from exc

    def check(self):
        def get(path, interface, key):
            return self.call(path, PROPERTIES, 'Get', '(ss)', (interface, key))[0]
        sim = get(self.path, MM + '.Modem', 'Sim')
        if sim == '/' or get(sim, MM + '.Sim', 'SimIdentifier') != self.iccid:
            raise Rejected('wrong SIM')

    def props(self, path):
        return self.call(path, PROPERTIES, 'GetAll', '(s)', (SMS,))[0]

    def messages(self):
        paths, = self.call(self.path, MESSAGING, 'List')
        return [(path, self.props(path)) for path in paths]

    def prepare(self, number, text):
        self.check()
        props = {'number': self.variant('s', number), 'text': self.variant('s', text),
                 'delivery-report-request': self.variant('b', True)}
        return self.call(self.path, MESSAGING, 'Create', '(a{sv})', (props,))[0]

    def send(self, path):
        self.check()
        self.call(path, SMS, 'Send')
        p = self.props(path)
        if p['State'] != 5:
            raise Temporary
        return p.get('MessageReference', '')

    def delete(self, path):
        self.check()
        self.call(self.path, MESSAGING, 'Delete', '(o)', (path,))


def timestamp(value):
    d = datetime.fromisoformat(value)
    if d.tzinfo is None:
        raise ValueError
    return int(d.timestamp())


class Gateway:
    def __init__(self, folder, line, allowed, reader):
        self.folder, self.line, self.allowed, self.reader = Path(folder), line, allowed, reader
        self.folder.mkdir(mode=0o700, exist_ok=True)
        stat = self.folder.stat()
        if stat.st_uid != os.getuid() or stat.st_mode & 0o077:
            raise PermissionError('private directory required')
        self.lock = os.open(self.folder, os.O_RDONLY)
        try:
            fcntl.flock(self.lock, fcntl.LOCK_EX | fcntl.LOCK_NB)
        except Exception:
            os.close(self.lock)
            raise
        self.file = self.folder / 'turns.tsv'
        self.jobs = {}
        if self.file.exists():
            with self.file.open(newline='', encoding='utf8') as source:
                rows = csv.DictReader(source, delimiter='\t', strict=True)
                if rows.fieldnames != FIELDS:
                    raise ValueError('invalid journal')
                for j in rows:
                    if None in j or None in j.values() or j['id'] in self.jobs:
                        raise ValueError('invalid row')
                    self.jobs[j['id']] = j
        for j in self.jobs.values():
            if j['phase'] == 'sending':
                self.update(j, phase='uncertain')

    def close(self):
        os.close(self.lock)

    def update(self, j, **changes):
        j.update({k: str(v) for k, v in changes.items()})
        self.jobs[j['id']] = j
        tmp = self.folder / 'turns.tmp'
        with tmp.open('w', newline='', encoding='utf8') as target:
            writer = csv.DictWriter(target, FIELDS, delimiter='\t')
            writer.writeheader()
            writer.writerows(self.jobs.values())
            target.flush()
            os.fsync(target)
        os.replace(tmp, self.file)
        os.fsync(self.lock)

    def receipt(self, p):
        # MM exposes only the last PDU reference. Never infer whole-book delivery.
        matches = [j for j in self.jobs.values() if j['sender'] == p['Number']
                   and j['reference'] == str(p['MessageReference'])]
        if len(matches) != 1:
            return False
        j = matches[0]
        if j['phase'] == 'submitted':
            code = p['DeliveryState']
            phase = ('last-pdu-received' if code == 0 else
                     'report-failed' if 64 <= code < 128 else 'submitted')
            self.update(j, phase=phase, report=code)
        return True

    def poll(self, modem, now):
        messages = modem.messages()
        pending = []
        for path, p in messages:
            sender = p.get('Number')
            if p.get('State') != 3 or sender not in self.allowed:
                continue
            if p.get('PduType') == 3:
                if 'MessageReference' not in p or 'DeliveryState' not in p:
                    continue
                if self.receipt(p):
                    modem.delete(path)
                continue
            if p.get('PduType') != 1 or not p.get('Text') or p.get('Data'):
                continue
            try:
                when = timestamp(p['Timestamp'])
            except (KeyError, ValueError, TypeError):
                continue
            pending.append((when, int(path.split('/')[-1]), path, sender, p['Text']))
        for when, _, path, sender, body in sorted(pending):
            key = '\0'.join((self.line, sender, str(when), body))
            ident = hashlib.sha256(key.encode()).hexdigest()
            if ident not in self.jobs:
                j = dict.fromkeys(FIELDS, '')
                j.update(id=ident, sender=sender, timestamp=str(when), body=body,
                         attempts='0', due='0')
                self.update(j, phase='received')
            modem.delete(path)  # durable before freeing modem storage

        # Apply opt-outs before any pending submission, even during HTTP backoff.
        stopped = set()
        for j in self.jobs.values():
            word = j['body'].strip().upper()
            if word in ('STOP', 'STOPALL', 'END', 'QUIT', 'CANCEL', 'UNSUBSCRIBE', 'REVOKE', 'OPT OUT'):
                stopped.add(j['sender'])
        for j in self.jobs.values():
            if j['sender'] in stopped and j['phase'] in ('received', 'queued'):
                self.update(j, phase='suppressed')
        blocked = set()
        for j in self.jobs.values():
            sender = j['sender']
            if sender in blocked or sender not in self.allowed:
                continue
            if j['phase'] in ('uncertain', 'held'):
                blocked.add(sender)
                continue
            if j['phase'] not in ('received', 'queued'):
                continue
            blocked.add(sender)
            if int(j['due']) > now:
                continue
            try:
                if j['phase'] == 'received':
                    reply = self.reader(j)
                    self.update(j, phase='queued' if reply else 'silent', reply=reply,
                                attempts=0, due=0)
                    if not reply:
                        continue
                path = modem.prepare(sender, j['reply'])
            except Rejected:
                self.update(j, phase='held')
                continue
            except Temporary:
                n = int(j['attempts']) + 1
                self.update(j, attempts=n, due=now + min(300, 2**n),
                            phase='held' if n >= 8 else j['phase'])
                continue
            self.update(j, phase='sending', submitted=now)
            try:
                ref = modem.send(path)
            except (Temporary, Rejected):
                self.update(j, phase='uncertain')
                continue
            self.update(j, phase='submitted', reference=ref)
            modem.delete(path)
            break  # one successful submission per poll


def main():
    parser = argparse.ArgumentParser()
    parser.add_argument('--live', required=True, action='store_true')
    parser.add_argument('--state', required=True)
    parser.add_argument('--modem', required=True, type=int)
    parser.add_argument('--allow', action='append', required=True)
    parser.add_argument('--url', required=True)
    args = parser.parse_args()
    iccid = os.environ['SMS_GATEWAY_ICCID']
    if not re.fullmatch('[0-9]{18,22}', iccid) or not all(map(NUMBER.fullmatch, args.allow)):
        parser.error('expected SIM ICCID and international +numbers')
    os.umask(0o077)
    folder = Path(args.state) / hashlib.sha256(iccid.encode()).hexdigest()
    gateway = Gateway(folder, iccid, set(args.allow), Reader(args.url, os.environ['SMS_BOOK_HTTP_TOKEN']))
    while True:
        try:
            modem = Modem('/org/freedesktop/ModemManager1/Modem/' + str(args.modem), iccid)
            gateway.poll(modem, int(time.time()))
        except Temporary:
            print('Modem unavailable. Retrying.', file=sys.stderr)
            time.sleep(8)
        time.sleep(2)


if __name__ == '__main__':
    main()
