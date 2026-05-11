import pytest
from unittest.mock import patch, MagicMock
from start import ProxyManager
from PyRoxy import ProxyType

@patch('start.get')
@patch('start.ProxyUtiles.parseAllIPPort')
@patch('start.logger.error')
def test_proxy_manager_download_parse_error(mock_logger_error, mock_parse_all, mock_get):
    provider = {"url": "http://example.com/proxies", "timeout": 5}
    proxy_type = ProxyType.HTTP

    mock_response = MagicMock()
    mock_response.text = "invalid_data"
    mock_get.return_value = mock_response

    mock_parse_all.side_effect = ValueError("Parsing failed")

    proxies = ProxyManager.download(provider, proxy_type)

    assert len(proxies) == 0
    mock_logger_error.assert_called_once()
    assert "Download Proxy Error: Parsing failed" in mock_logger_error.call_args[0][0]
