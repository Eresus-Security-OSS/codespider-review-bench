import unittest

from pagination import page


class PaginationTest(unittest.TestCase):
    def test_boundary_at_shared_timestamp_preserves_every_event(self):
        events = [(7, 'c'), (6, 'z'), (7, 'a'), (8, 'a'), (7, 'b')]
        cursor = None
        actual = []
        while batch := page(events, cursor, 2):
            actual.extend(batch)
            self.assertLessEqual(len(actual), len(events), 'cursor repeated a page')
            cursor = batch[-1]
        self.assertEqual(actual, sorted(events))


if __name__ == '__main__':
    unittest.main()
