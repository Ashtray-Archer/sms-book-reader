import json
import tempfile
import threading
import unittest
from http.server import HTTPServer, BaseHTTPRequestHandler
from unittest.mock import patch
from gi.repository import GLib

from gateway import Gateway, Modem, Reader, Temporary, Rejected, MM, SMS, MESSAGING, PROPERTIES

PHONE = '+12025550101'
OTHER = '+12025550102'
LINE = '1234567890123456789'
PASSAGE = '“İstanbul”\t雪\n' * 20


class StubBus:
    """Fake the GDBus boundary including typed properties, never the system bus."""
    def __init__(self):
        self.items = {}
        self.sent = []
        self.counter = 0
        self.iccid = LINE
        self.fail = ''
        self.ref = 17

    def add(self, **changes):
        self.counter += 1
        path = '/SMS/' + str(self.counter)
        props = dict(State=3, Number=PHONE, Text='0', PduType=1,
                     Timestamp='2026-12-19T00:00:01+00:00')
        props.update(changes)
        self.items[path] = props
        return path

    def call_sync(self, owner, path, interface, method, args, *rest):
        values = args.unpack() if args else ()
        v = GLib.Variant
        if method == 'GetNameOwner':
            assert values == (MM,)
            return v('(s)', (':1.10',))
        assert owner == ':1.10'
        if self.fail == method:
            self.fail = ''
            raise GLib.Error('simulated timeout')
        if interface == PROPERTIES:
            if method == 'Get':
                if values == (MM + '.Modem', 'Sim'):
                    return v('(v)', (v('o', '/SIM/1'),))
                assert path == '/SIM/1' and values == (MM + '.Sim', 'SimIdentifier')
                return v('(v)', (v('s', self.iccid),))
            assert method == 'GetAll' and values == (SMS,)
            return v('(a{sv})', ({k: v('s' if isinstance(x, str) else 'u', x)
                                  for k, x in self.items[path].items()},))
        if interface == MESSAGING:
            if method == 'List':
                return v('(ao)', (list(self.items),))
            if method == 'Delete':
                del self.items[values[0]]
                return v('()', ())
            assert method == 'Create' and args.get_type_string() == '(a{sv})'
            options, = values
            assert options['delivery-report-request'] is True
            return v('(o)', (self.add(State=0, PduType=2, Number=options['number'],
                                       Text=options['text']),))
        assert interface == SMS and method == 'Send'
        p = self.items[path]
        self.sent.append((p['Number'], p['Text']))
        p.update(State=5, MessageReference=self.ref)
        if self.fail == 'after':
            raise GLib.Error('lost after submission')
        if self.fail == 'crash':
            raise SystemExit
        return v('()', ())


class Tests(unittest.TestCase):
    @classmethod
    def setUpClass(cls):
        class Handler(BaseHTTPRequestHandler):
            def log_message(self, *args):
                pass

            def do_POST(self):
                if self.path != '/inbound' or self.headers['Authorization'] != 'Bearer secret':
                    self.send_error(403)
                    return
                turn = json.loads(self.rfile.read(int(self.headers['Content-Length'])))
                cls.calls.append(turn)
                reply = cls.cache.setdefault(turn['id'], {'outbound': [
                    {'to': turn['from'], 'body': PASSAGE}]})
                if cls.responses:
                    reply = cls.responses.pop(0)
                if isinstance(reply, int):
                    self.send_error(reply)
                    return
                self.send_response(200)
                self.end_headers()
                self.wfile.write(json.dumps(reply).encode())

        cls.server = HTTPServer(('127.0.0.1', 0), Handler)
        cls.url = 'http://127.0.0.1:%d/inbound' % cls.server.server_port
        threading.Thread(target=cls.server.serve_forever, daemon=True).start()

    @classmethod
    def tearDownClass(cls):
        cls.server.shutdown()
        cls.server.server_close()

    def setUp(self):
        Tests.calls, Tests.cache, Tests.responses = [], {}, []
        self.folder = tempfile.TemporaryDirectory()
        self.addCleanup(self.folder.cleanup)
        self.bus = StubBus()
        with patch('gi.repository.Gio.bus_get_sync', return_value=self.bus):
            self.modem = Modem('/Modem/0', LINE)
        self.g = self.open()
        self.addCleanup(lambda: self.g.close())

    def open(self):
        return Gateway(self.folder.name, LINE, {PHONE, OTHER}, Reader(self.url, 'secret'))

    def restart(self):
        self.g.close()
        self.g = self.open()

    def tick(self, seconds=0):
        self.g.poll(self.modem, 1800000000 + seconds)

    def job(self):
        return next(iter(self.g.jobs.values()))

    def test_duplicate_and_distinct_repeat(self):
        self.bus.add()
        self.tick()
        self.restart()
        self.bus.add(Timestamp='2026-12-18T19:00:01-05:00')
        self.bus.add(Timestamp='2026-12-19T00:00:02Z')
        self.tick()
        self.assertEqual(self.bus.sent, [(PHONE, PASSAGE)] * 2)
        self.assertEqual(len(self.cache), 2)
        self.assertEqual(len(self.calls), 2)

    def test_http_retry_in_order(self):
        self.responses.append(503)
        self.bus.add(Text='1')
        self.bus.add(Timestamp='2026-12-19T00:00:02Z')
        self.tick()
        self.restart()
        self.tick(1)
        self.assertEqual(len(self.calls), 1)
        self.tick(2)
        self.tick(4)
        self.assertEqual(self.calls[0], self.calls[1])
        self.assertEqual([c['body'] for c in self.calls], ['1', '1', '0'])
        self.assertEqual(len(self.cache), 2)

    def test_preparation_retry(self):
        self.bus.add()
        self.bus.fail = 'Create'
        self.tick()
        self.restart()
        self.tick(3)
        self.assertEqual(len(self.calls), 1)
        self.assertEqual(self.bus.sent, [(PHONE, PASSAGE)])

    def test_delete_fails_after_save(self):
        self.bus.add()
        self.bus.fail = 'Delete'
        with self.assertRaises(Temporary):
            self.tick()
        self.restart()
        self.tick()
        self.assertEqual(len(self.calls), 1)
        self.assertEqual(len(self.bus.sent), 1)

    def test_uncertain(self):
        self.bus.add()
        self.bus.fail = 'after'
        self.tick()
        self.restart()
        self.tick(400)
        self.assertEqual(self.job()['phase'], 'uncertain')
        self.assertEqual(len(self.bus.sent), 1)

    def test_crash_after_send(self):
        self.bus.add()
        self.bus.fail = 'crash'
        with self.assertRaises(SystemExit):
            self.tick()
        self.restart()
        self.bus.fail = ''
        self.bus.add(Text='1')
        self.bus.add(Number=OTHER)
        self.tick(400)
        self.assertEqual(self.job()['phase'], 'uncertain')
        self.assertEqual([n for n, _ in self.bus.sent], [PHONE, OTHER])

    def test_report(self):
        self.bus.add()
        self.tick()
        self.restart()
        for code, expected in [(32, 'submitted'), (0, 'last-pdu-received')]:
            self.bus.add(PduType=3, MessageReference=17, DeliveryState=code)
            self.tick()
            self.assertEqual(self.job()['phase'], expected)
        self.assertEqual(len(self.calls), 1)

    def test_failed_report(self):
        self.bus.add()
        self.tick()
        self.bus.add(PduType=3, MessageReference=17, DeliveryState=64)
        self.tick()
        self.assertEqual(self.job()['phase'], 'report-failed')
        self.assertEqual(len(self.bus.sent), 1)

    def test_wrapped_reference(self):
        self.bus.add()
        self.tick()
        self.bus.add(Text='1')
        self.tick()
        path = self.bus.add(PduType=3, MessageReference=17, DeliveryState=0)
        self.tick()
        self.assertIn(path, self.bus.items)
        self.assertEqual({j['phase'] for j in self.g.jobs.values()}, {'submitted'})

    def test_filters(self):
        for prop in [dict(Number='+12025550199'), dict(Timestamp=''), dict(PduType=2),
                     dict(State=2), dict(Data='binary')]:
            self.bus.add(**prop)
        self.tick()
        self.assertEqual(len(self.bus.items), 5)
        self.assertFalse(self.calls)

    def test_misdirection(self):
        self.responses.append({'outbound': [{'to': OTHER, 'body': 'x'}]})
        self.bus.add()
        self.tick()
        self.assertEqual(self.job()['phase'], 'held')
        self.assertFalse(self.bus.sent)

    def test_safe_setup(self):
        with self.assertRaises(BlockingIOError):
            self.open()
        with self.assertRaises(ValueError):
            Reader('http://remote.invalid/inbound', 'secret')
        self.bus.iccid = '0'
        with self.assertRaises(Rejected):
            self.modem.check()

    def test_stop_cancels_pending_and_survives_restart(self):
        self.bus.fail = 'Create'
        self.bus.add()
        self.tick()
        self.bus.add(Text=' stop ')
        self.tick(3)
        self.restart()
        self.bus.add(Text='1')
        self.tick(10)
        self.assertEqual(len(self.calls), 1)
        self.assertFalse(self.bus.sent)
        self.assertEqual({j['phase'] for j in self.g.jobs.values()}, {'suppressed'})

    def test_exhaustion(self):
        self.responses.extend([429] * 9)
        self.bus.add()
        for i in range(10):
            self.tick(i * 301)
        self.assertEqual(len(self.calls), 8)
        self.assertEqual(self.job()['phase'], 'held')
        self.assertFalse(self.bus.sent)

    def test_empty_and_excess(self):
        self.responses.extend([{'outbound': None}, {'outbound': [{}, {}]}])
        self.bus.add()
        self.bus.add(Text='1')
        self.tick()
        self.tick(3)
        self.assertEqual([j['phase'] for j in self.g.jobs.values()], ['silent', 'held'])
        self.assertFalse(self.bus.sent)

    def test_more_than_reader_history(self):
        for i in range(34):
            self.bus.add(Text=str(i))
            self.tick(2*i)
        self.restart()
        self.bus.add(Text='0')
        self.tick(90)
        self.assertEqual(len(self.calls), 34)

    def test_part_boundaries(self):
        from parts import estimate
        for text, count in [('a'*160, 1), ('a'*161, 2), ('^'*80, 1),
                            ('a'*152 + '^' + 'b'*152, 3), ('雪'*70, 1),
                            ('雪'*71, 2), ('😀'*36, 2), ('a'*159+'”', 3)]:
            self.assertEqual(estimate(text)[2], count)
