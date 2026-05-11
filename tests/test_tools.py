import pytest
import unittest.mock as mock

with mock.patch('builtins.open', mock.mock_open(read_data='{}')), \
     mock.patch('json.load', return_value={}):
    from start import Tools

class TestToolsHumanformat:
    def test_returns_number_when_less_than_1000(self):
        assert Tools.humanformat(100) == 100
        assert Tools.humanformat(999) == 999
        assert Tools.humanformat(0) == 0

    def test_formats_thousands(self):
        assert Tools.humanformat(1000) == '1.00k'
        assert Tools.humanformat(1500) == '1.50k'
        # 999999 / 1000.0 is 999.999. Format with .2f makes it 1000.00
        assert Tools.humanformat(999999) == '1000.00k'
        assert Tools.humanformat(1024) == '1.02k'

    def test_formats_millions(self):
        assert Tools.humanformat(1000000) == '1.00m'
        assert Tools.humanformat(1500000) == '1.50m'

    def test_formats_billions(self):
        assert Tools.humanformat(1000000000) == '1.00g'
        assert Tools.humanformat(1500000000) == '1.50g'

    def test_formats_trillions(self):
        assert Tools.humanformat(1000000000000) == '1.00t'

    def test_formats_quadrillions(self):
        assert Tools.humanformat(1000000000000000) == '1.00p'

    def test_custom_precision(self):
        assert Tools.humanformat(1500, precision=1) == '1.5k'
        assert Tools.humanformat(1500, precision=0) == '2k'
        assert Tools.humanformat(1555, precision=2) == '1.55k'
