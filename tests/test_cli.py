import unittest
from aivideochat_webrtc_check.cli import evaluate_trial_buffer


class TestTrialBuffer(unittest.TestCase):
    def test_40s_trial_passes_with_13s_connect(self):
        res = evaluate_trial_buffer(ttfb_ms=400.0, trial_seconds=40, estimated_ice_s=13.0)
        self.assertTrue(res["passes_buffer"])
        self.assertAlmostEqual(res["estimated_usable_seconds"], 26.6, places=1)

    def test_short_trial_fails_buffer(self):
        res = evaluate_trial_buffer(ttfb_ms=500.0, trial_seconds=15, estimated_ice_s=13.0)
        self.assertFalse(res["passes_buffer"])


if __name__ == "__main__":
    unittest.main()
