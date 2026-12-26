import datetime
import unittest


class TestNear(unittest.TestCase):
    def test_sample_certificate(self):
        now = datetime.datetime.now(datetime.timezone.utc)
        self.assertLess(now.date(), datetime.date(2028, 3, 14), "the sample certificate has expired")
