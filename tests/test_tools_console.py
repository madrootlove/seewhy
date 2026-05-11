import pytest
from unittest import mock
import start

def test_ts_srv_resolve_exception():
    with mock.patch('start.resolver.resolve') as mock_resolve:
        mock_resolve.side_effect = Exception("DNS Resolution failed")

        info = start.ToolsConsole.ts_srv("example.com")

        assert "_ts3._udp." in info
        assert info["_ts3._udp."] == "Not found"
        assert "_tsdns._tcp." in info
        assert info["_tsdns._tcp."] == "Not found"

def test_ts_srv_resolve_success():
    with mock.patch('start.resolver.resolve') as mock_resolve:
        mock_record = mock.Mock()
        mock_record.target = "target.example.com."
        mock_record.port = 1234

        mock_resolve.return_value = [mock_record]

        info = start.ToolsConsole.ts_srv("example.com")

        assert "_ts3._udp." in info
        assert info["_ts3._udp."] == "target.example.com:1234"
        assert "_tsdns._tcp." in info
        assert info["_tsdns._tcp."] == "target.example.com:1234"
