import sys
import pytest
from unittest.mock import patch, MagicMock

import socket
import ssl
import builtins
import json

@pytest.fixture(autouse=True)
def mock_globals():
    """Mock global side effects safely using pytest fixtures."""
    with patch('socket.socket', return_value=MagicMock()), \
         patch('ssl.create_default_context', return_value=MagicMock()), \
         patch('builtins.open', MagicMock()), \
         patch('json.load', return_value={"MINECRAFT_DEFAULT_PROTOCOL": 47}):
        yield

import start

def test_counter():
    """Test Counter class which uses multiprocessing.RawValue."""
    counter = start.Counter()
    assert int(counter) == 0
    counter += 5
    assert int(counter) == 5
    counter.set(10)
    assert int(counter) == 10

def test_humanbytes():
    """Test Tools.humanbytes formatting."""
    assert start.Tools.humanbytes(1000) == "1.00 kB"
    assert start.Tools.humanbytes(1024, binary=True) == "1.00 kiB"
    assert start.Tools.humanbytes(0) == "-- B"
    assert start.Tools.humanbytes(1048576, binary=True) == "1.00 MiB"

def test_humanformat():
    """Test Tools.humanformat metric formatting."""
    assert start.Tools.humanformat(1000) == "1.00k"
    assert start.Tools.humanformat(1000000) == "1.00m"
    assert start.Tools.humanformat(1000000000) == "1.00g"
    assert start.Tools.humanformat(0) == 0

def test_minecraft_varint():
    """Test Minecraft varint encoding."""
    assert start.Minecraft.varint(0) == b'\x00'
    assert start.Minecraft.varint(1) == b'\x01'
    assert start.Minecraft.varint(127) == b'\x7f'
    assert start.Minecraft.varint(128) == b'\x80\x01'
    assert start.Minecraft.varint(255) == b'\xff\x01'
